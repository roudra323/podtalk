package op_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The tests in this file read a command back as a shell would. The examples and the
// helpers that change them are in equivalent_test.go.

var (
	// Text in single quotes is plain. A single quote itself is written \' or "'".
	quoted     = `'([^']*)'|\\(')|"(')"`
	quotedText = regexp.MustCompile(quoted)
	// Outside quotes, a shell acts on these characters, and on ~ = # at the start of a word.
	special = `\s'"\\|&;<>()$*?\[\]{}!` + "`"
	// A word is made of quoted text and of characters that no shell acts on.
	shellWord = regexp.MustCompile(`(?:` + quoted + `|[^~=#` + special + `])(?:` + quoted + `|[^` + special + `])*`)
)

// shellWords splits a command into words as a shell does. The test fails when a shell
// would act on a part of the command.
func shellWords(t *testing.T, command string) []string {
	t.Helper()
	words := shellWord.FindAllString(command, -1)
	if strings.Join(words, " ") != command {
		t.Fatalf("Equivalent() = %q, want words that a shell does not act on", command)
	}
	for i, word := range words {
		words[i] = quotedText.ReplaceAllString(word, "$1$2$3")
	}
	return words
}

func TestEquivalentKeepsValuesPlain(t *testing.T) {
	values := []string{
		"web api", "web;reboot", "web&reboot", "web|reboot", "web>file", "web<file", "$(reboot)", "`reboot`", "$HOME", "it's", "'", "''",
		"';reboot;'", `'\''`, `"web"`, `web\`, `\'web`, "*", "web?", "[a-z]", "{a,b}", "(web)", "~root", "=ls", "#web", "!!", "system:web",
	}
	// The value goes where VALUE is, and must come back as part of that one word.
	tests := []struct {
		start        example
		field, words string
	}{
		{getPod, "Name", "kubectl get pods VALUE -n demo"},
		{getPod, "Namespace", "kubectl get pods web -n VALUE"},
		{getNode, "Name", "kubectl get nodes VALUE"},
		{getCertificate, "Name", "kubectl get certificates.v1.cert-manager.io VALUE -n demo"},
		{listPods, "Namespace", "kubectl get pods -n VALUE"},
		{listPods, "labelSelector", "kubectl get pods -n demo --selector=VALUE"},
		{listPods, "fieldSelector", "kubectl get pods -n demo --field-selector=VALUE"},
		{podLog, "Name", "kubectl logs VALUE -n demo --container=app"},
		{podLog, "Namespace", "kubectl logs web -n VALUE --container=app"},
		{podLog, "container", "kubectl logs web -n demo --container=VALUE"},
		{inspectContainer, "Name", "docker container inspect VALUE"},
		{containerLogs, "Name", "docker logs VALUE --tail=50"},
		{containerStats, "Name", "docker stats --no-stream VALUE"},
	}
	for _, test := range tests {
		for _, value := range values {
			t.Run(fmt.Sprintf("A4 %s is %q in %s", test.field, value, test.words), func(t *testing.T) {
				want := strings.Split(test.words, " ")
				for i := range want {
					want[i] = strings.ReplaceAll(want[i], "VALUE", value)
				}
				command := with(test.start.operation, test.field, value).Equivalent()
				if got := shellWords(t, command); !slices.Equal(got, want) {
					t.Errorf("Equivalent() = %q, a shell reads %q, want %q", command, got, want)
				}
			})
		}
	}
}

func TestEquivalentOddInput(t *testing.T) {
	fields := []string{"Backend", "Verb", "Group", "Version", "Resource", "Namespace", "Name", "Body",
		"subresource", "container", "previous", "tailLines", "labelSelector", "fieldSelector", "all", "tail", "unknown"}
	values := []string{"", " ", "-", ".", "'", `\`, "$(reboot)", "\n", "\x00", "\xff", "\u0430", strings.Repeat("9", 10_000)}
	// Nothing, or one line of ordinary visible characters.
	allowed := regexp.MustCompile(`^((kubectl|docker) [ -~]+)?$`)
	for _, start := range allExamples {
		for _, field := range fields {
			t.Run("A3 and A7 "+start.command+" with any "+field, func(t *testing.T) {
				for _, value := range values {
					got := with(start.operation, field, value).Equivalent()
					if !allowed.MatchString(got) {
						t.Errorf("Equivalent() = %q, want nothing or one plain line", got)
					}
					shellWords(t, got)
				}
			})
		}
	}
}
