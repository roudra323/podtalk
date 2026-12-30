package op_test

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/roudra323/podtalk/internal/op"
)

// These tests are written from BEHAVIOR.md, rules H1 to H16. No test holds an
// expected hash, because a hash may change in another version of Podtalk.
// For H4 (SHA-256) a test can check only the length, which H3 does.

// partTexts holds one text for each part of an operation, in the order of
// partNames. An array is copied when it is assigned, so tests can change one.
type partTexts [10]string

// partNames names the parts in partTexts. "Options" is the name of the only
// option, and "OptionValue" is its value.
func partNames() partTexts {
	return partTexts{
		"Backend", "Verb", "Group", "Version", "Resource",
		"Namespace", "Name", "Options", "OptionValue", "Body",
	}
}

func buildOperation(texts partTexts) op.Operation {
	operation := op.Operation{
		Backend:   op.Backend(texts[0]),
		Verb:      texts[1],
		Group:     texts[2],
		Version:   texts[3],
		Resource:  texts[4],
		Namespace: texts[5],
		Name:      texts[6],
		Body:      []byte(texts[9]),
	}
	if texts[7] != "" || texts[8] != "" {
		operation.Options = map[string]string{texts[7]: texts[8]}
	}
	return operation
}

// fullOperationWith returns an operation with every part filled in, and the
// given text in one of them.
func fullOperationWith(part int, text string) op.Operation {
	texts := partTexts{
		"kubernetes", "patch", "apps", "v1", "deployments",
		"demo", "web", "force", "true", `{"replicas":1}`,
	}
	texts[part] = text
	return buildOperation(texts)
}

func fullOperation() op.Operation { return fullOperationWith(6, "web") }

// manyOptions returns an operation with 20 options, added one by one. It
// begins with the option that has the number first.
func manyOptions(first int) op.Operation {
	const count = 20
	operation := fullOperation()
	operation.Options = map[string]string{}
	for i := range count {
		number := (first + i) % count
		operation.Options[fmt.Sprintf("option%d", number)] = fmt.Sprintf("value%d", number)
	}
	return operation
}

// sampleOperations returns very different operations, because a rule must hold
// for all of them and not only for a normal Kubernetes change.
func sampleOperations() map[string]op.Operation {
	return map[string]op.Operation{
		"full":    fullOperation(),
		"docker":  {Backend: op.Docker, Verb: "container.stop", Resource: "containers", Name: "web"},
		"unknown": {Backend: "podman", Verb: "explode", Resource: "unicorns"},
		"empty":   {},
	}
}

// In messages, %+.60q shows special characters as escapes and only the first
// 60 characters of each part, because some tests use very long texts.

func mustDiffer(t *testing.T, one, other op.Operation) {
	t.Helper()
	if reflect.DeepEqual(one, other) {
		t.Fatalf("mistake in this test: both operations are %+.60q", one)
	}
	if got := one.Hash(); got == other.Hash() {
		t.Fatalf("Hash() = %q for both operations, want two different hashes\n  one: %+.60q\nother: %+.60q",
			got, one, other)
	}
}

func mustMatch(t *testing.T, one, other op.Operation) {
	t.Helper()
	if got, want := other.Hash(), one.Hash(); got != want {
		t.Fatalf("Hash() = %q, want %q, the hash of the same operation\n  one: %+.60q\nother: %+.60q",
			got, want, one, other)
	}
}

func TestH1SameOperationSameHash(t *testing.T) {
	operation := manyOptions(0)
	// Go visits a map in a random order, so one comparison could pass by luck.
	for i := range 200 {
		mustMatch(t, operation, operation)
		mustMatch(t, operation, manyOptions(i))
	}
}

func TestH2EveryPartCounts(t *testing.T) {
	changes := map[string]func(*op.Operation){
		"Backend":   func(o *op.Operation) { o.Backend += "x" },
		"Verb":      func(o *op.Operation) { o.Verb += "x" },
		"Group":     func(o *op.Operation) { o.Group += "x" },
		"Version":   func(o *op.Operation) { o.Version += "x" },
		"Resource":  func(o *op.Operation) { o.Resource += "x" },
		"Namespace": func(o *op.Operation) { o.Namespace += "x" },
		"Name":      func(o *op.Operation) { o.Name += "x" },
		"Options":   func(o *op.Operation) { o.Options = map[string]string{"changed": "yes"} },
		"Body":      func(o *op.Operation) { o.Body = []byte("changed") },
	}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[op.Operation]()) {
		change, found := changes[field.Name]
		if !found {
			t.Errorf("Operation has a part %q that these tests do not know. Add a change for it here, "+
				"and add it to partNames, buildOperation and fullOperationWith", field.Name)
			continue
		}
		for name, before := range sampleOperations() {
			t.Run("H2 "+field.Name+" of the "+name+" operation", func(t *testing.T) {
				after := before
				change(&after)
				mustDiffer(t, before, after)
			})
		}
	}
}

func TestH2EveryOptionCounts(t *testing.T) {
	before := manyOptions(0)
	for name := range before.Options {
		changed, removed := manyOptions(0), manyOptions(0)
		changed.Options[name] = "changed"
		mustDiffer(t, before, changed)
		delete(removed.Options, name)
		mustDiffer(t, before, removed)
	}
}

func TestH3H7AlwaysAHash(t *testing.T) {
	format := regexp.MustCompile(`^[0-9a-f]{64}$`)
	cases := []struct {
		name      string
		operation op.Operation
	}{
		{"H3 empty operation", op.Operation{}},
		{"H3 every part filled in", fullOperation()},
		{"H3 very long content", fullOperationWith(9, strings.Repeat("a", 1<<20))},
		{"H7 unknown system and action", op.Operation{Backend: "podman", Verb: "explode"}},
		{"H7 only content", op.Operation{Body: []byte("not JSON {")}},
		{"H7 option without a name", op.Operation{Options: map[string]string{"": "true"}}},
		{"H7 broken bytes", op.Operation{Backend: "\xff", Name: "\x00\xfe", Body: []byte("\xc3")}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.operation.Hash(); !format.MatchString(got) {
				t.Errorf("Hash() of %+.60q = %q, want 64 characters from 0-9 and a-f", tc.operation, got)
			}
		})
	}
}

func TestH5LongOperations(t *testing.T) {
	const length = 1 << 20
	long := strings.Repeat("a", length)
	changes := map[string]string{
		"first character":    "b" + long[1:],
		"middle character":   long[:length/2] + "b" + long[length/2+1:],
		"last character":     long[:length-1] + "b",
		"one character more": long + "a",
	}
	for part, partName := range partNames() {
		for changeName, changed := range changes {
			t.Run("H5 long "+partName+" "+changeName, func(t *testing.T) {
				mustDiffer(t, fullOperationWith(part, long), fullOperationWith(part, changed))
			})
		}
	}
}

func TestH6OnlyReads(t *testing.T) {
	// The content is the start of a longer text. Adding to the content in place
	// would overwrite the rest of that text.
	const content, longer = `{ "b": 1, "a": 2 } `, `{ "b": 1, "a": 2 } the rest`
	build := func() op.Operation {
		operation := manyOptions(0)
		operation.Name = " Web\xff"
		operation.Options[" Empty "] = ""
		operation.Body = []byte(longer)[:len(content)]
		return operation
	}
	got, want := build(), build()
	got.Hash()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("after Hash() the operation is %+q, want it unchanged: %+q", got, want)
	}
	if gotLonger := string(got.Body[:len(longer)]); gotLonger != longer {
		t.Errorf("after Hash() the memory behind the content is %q, want %q", gotLonger, longer)
	}
}

func TestH8ToH11MustDiffer(t *testing.T) {
	type options = map[string]string
	with := func(namespace, name string, opts options) op.Operation {
		return op.Operation{Namespace: namespace, Name: name, Options: opts}
	}
	a255, a65534 := strings.Repeat("a", 255), strings.Repeat("a", 65534)
	cases := []struct {
		name       string
		one, other op.Operation
	}{
		{"H8 text moved from the name to the namespace", with("demo", "checkout", nil), with("democheck", "out", nil)},
		{"H8 namespace and name trade places", with("demo", "web", nil), with("web", "demo", nil)},
		{"H8 text moved from a value to the next option", with("", "", options{"a": "1b", "c": "2"}), with("", "", options{"a": "1", "bc": "2"})},
		{"H8 text moved between two values", with("", "", options{"a": "12", "b": "3"}), with("", "", options{"a": "1", "b": "23"})},
		{"H8 text moved between two option names", with("", "", options{"ab": "1", "c": "2"}), with("", "", options{"a": "1", "bc": "2"})},
		{"H9 name imitates an option", with("", "web", options{"force": "true"}), with("", "web,force=true", nil)},
		// With each length written in front, both are "1" "1" "10" "xxxxxxxxx0".
		{"H9 digits imitate a length", with("1", "xxxxxxxxx0", nil), with("10xxxxxxxxx", "", nil)},
		// A length kept in one byte starts again at 0 after 255, and one kept in
		// two bytes after 65535. A long text can then imitate the next length.
		{"H9 length in one byte", with("\x01"+a255, "c", nil), with("", a255+"\x01c", nil)},
		{"H9 length in two bytes", with("\x00\x01"+a65534, "c", nil), with("", a65534+"\x00\x01c", nil)},
		// Without a mark between a length and its text, both are "11,2ab,5force,4true,".
		{
			"H9 text imitates a length without a mark after it",
			op.Operation{Name: "1", Body: []byte("ab"), Options: options{"force": "true"}},
			op.Operation{Name: ",2ab,5force", Body: []byte("true")},
		},
		{"H10 two options trade values", with("", "", options{"replicas": "1", "limit": "2"}), with("", "", options{"replicas": "2", "limit": "1"})},
		{"H10 option name and value trade places", with("", "", options{"a": "b"}), with("", "", options{"b": "a"})},
		{"H11 empty value and no options", with("", "web", options{"force": ""}), with("", "web", nil)},
		{"H11 empty value next to another option", with("", "", options{"force": "", "limit": "2"}), with("", "", options{"limit": "2"})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { mustDiffer(t, tc.one, tc.other) })
	}
}

// plainGlues lists what a hash could put between two parts: nothing, or a text.
func plainGlues() []string {
	return []string{
		"", ",", ", ", "=", ":", ": ", ";", "/", "|", "&", "-", ".", "_", "+", "#", " ", "\t", "\n", "\r\n",
		"\x00", "\x01", "\x1e", "\x1f", "\xff", `\`, `"`, `" "`, `","`, `":"`, "][", "1:", ",1:",
	}
}

// labelGlues lists texts that name the next part, such as "\nName=".
func labelGlues(partName string) []string {
	var glues []string
	for _, label := range []string{partName, strings.ToLower(partName)} {
		glues = append(glues,
			","+label+"=", "\n"+label+"=", "\n"+label+": ", " "+label+"=", " "+label+":", "&"+label+"=",
			" "+label+":map[", "\x00"+label+"\x00", `","`+label+`":"`, `","`+label+`":{"`)
	}
	return glues
}

// checkMovedText compares operations that look the same to a hash that joins
// the parts with this glue. All other parts are empty, so any two parts can
// become neighbours.
func checkMovedText(t *testing.T, first, second int, glue string) {
	t.Helper()
	build := func(firstText, secondText string) op.Operation {
		var texts partTexts
		texts[first], texts[second] = firstText, secondText
		return buildOperation(texts)
	}
	mustDiffer(t, build("a"+glue+"b", "c"), build("a", "b"+glue+"c"))
	mustDiffer(t, build("a"+glue+"b", ""), build("a", "b"))
	mustDiffer(t, build("", "a"+glue+"b"), build("a", "b"))
	mustDiffer(t, build("a"+glue+"b", ""), build("", "a"+glue+"b"))
}

func TestH8H9EveryTwoParts(t *testing.T) {
	for first, firstName := range partNames() {
		for second, secondName := range partNames() {
			if first == second {
				continue
			}
			t.Run("H8 text moved between "+firstName+" and "+secondName, func(t *testing.T) {
				checkMovedText(t, first, second, "")
			})
			t.Run("H9 "+firstName+" and "+secondName+" imitate each other", func(t *testing.T) {
				for _, glue := range append(plainGlues(), labelGlues(secondName)...) {
					checkMovedText(t, first, second, glue)
				}
			})
		}
	}
}

func TestH9OneOptionImitatesTwo(t *testing.T) {
	two := op.Operation{Options: map[string]string{"a": "1", "b": "2"}}
	for _, equals := range plainGlues() {
		t.Run(fmt.Sprintf("H9 with %+q between name and value", equals), func(t *testing.T) {
			for _, glue := range plainGlues() {
				longValue := map[string]string{"a": "1" + glue + "b" + equals + "2"}
				mustDiffer(t, two, op.Operation{Options: longValue})
				longName := map[string]string{"a" + equals + "1" + glue + "b": "2"}
				mustDiffer(t, two, op.Operation{Options: longName})
			}
		})
	}
}

func TestH9TextImitatesAnOption(t *testing.T) {
	zeros := strings.Repeat("\x00", 7) // the rest of a length kept in 8 bytes
	imitations := []string{
		"force=true", "force:true", "force,true", "force true", "force\ntrue", "force\x00true", "forcetrue",
		`"force":"true"`, `{"force":"true"}`, `"force"="true"`, "map[force:true]",
		"5:force,4:true", "5:force4:true", "5force4true", "\x05force\x04true",
		zeros + "\x05force" + zeros + "\x04true", "\x05" + zeros + "force\x04" + zeros + "true",
	}
	withOption := op.Operation{Name: "web", Options: map[string]string{"force": "true"}}
	for _, imitation := range imitations {
		t.Run(fmt.Sprintf("H9 %+q", imitation), func(t *testing.T) {
			for _, before := range plainGlues() {
				for _, after := range plainGlues() {
					text := before + imitation + after
					mustDiffer(t, withOption, op.Operation{Name: "web" + text})
					mustDiffer(t, withOption, op.Operation{Name: "web", Body: []byte(text)})
				}
			}
		})
	}
}

func TestH12H13H14TextIsKeptAsItIs(t *testing.T) {
	cases := []struct{ name, one, other string }{
		{"H12 capital letter", "web", "Web"},
		{"H12 space after", "web", "web "},
		{"H12 space before", "web", " web"},
		{"H12 two spaces inside", "my web", "my  web"},
		{"H12 line break after", "web", "web\n"},
		{"H12 other line break", "web\n", "web\r\n"},
		{"H12 zero byte after", "web", "web\x00"},
		{"H12 zero before a number", "1", "01"},

		{"H13 Cyrillic a", "a", "\u0430"},
		{"H13 wide a", "a", "\uff41"},
		{"H13 Kelvin sign", "K", "\u212a"},
		{"H13 accent as its own character", "\u00e9", "e\u0301"},
		{"H13 invisible character", "web", "web\u200b"},

		{"H14 two broken bytes", "web\xff", "web\xfe"},
		{"H14 broken byte and the replacement symbol", "web\xff", "web\ufffd"},
		{"H14 broken byte and nothing", "web\xff", "web"},
		{"H14 broken byte and its escape", "web\xff", `web\xff`},
	}
	for _, tc := range cases {
		for part, partName := range partNames() {
			t.Run(tc.name+" in "+partName, func(t *testing.T) {
				mustDiffer(t, fullOperationWith(part, tc.one), fullOperationWith(part, tc.other))
			})
		}
	}
}

func TestH15ContentIsNotInterpreted(t *testing.T) {
	const content = `{"a":1,"b":2}`
	sameMeaning := map[string]string{
		"a space":                   `{"a": 1,"b":2}`,
		"a line break at the end":   content + "\n",
		"another order":             `{"b":2,"a":1}`,
		"another way to write 1":    `{"a":1.0,"b":2}`,
		"another way to write an a": `{"\u0061":1,"b":2}`,
	}
	for name, other := range sameMeaning {
		t.Run("H15 "+name, func(t *testing.T) {
			mustDiffer(t, op.Operation{Body: []byte(content)}, op.Operation{Body: []byte(other)})
		})
	}
}

func TestH16EmptyIsTheSameAsMissing(t *testing.T) {
	for name, missing := range sampleOperations() {
		missing.Options, missing.Body = nil, nil
		t.Run("H16 empty options in the "+name+" operation", func(t *testing.T) {
			empty := missing
			empty.Options = map[string]string{}
			mustMatch(t, missing, empty)
		})
		t.Run("H16 empty content in the "+name+" operation", func(t *testing.T) {
			empty := missing
			empty.Body = []byte{}
			mustMatch(t, missing, empty)
		})
	}
}
