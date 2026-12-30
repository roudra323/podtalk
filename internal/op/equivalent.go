package op

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Equivalent returns the kubectl or docker command a person would type for the
// operation. It is only shown, never executed.
//
// It returns "" when there is no command that tells the whole story, for example
// when an option has no matching flag. Showing nothing is safer than hiding a detail.
func (o Operation) Equivalent() string {
	// Reads have no body, so an operation with one is more than its command would say.
	if misleading(o.Name) || misleading(o.Namespace) || len(o.Body) > 0 {
		return ""
	}
	switch o.Backend {
	case Kubernetes:
		return o.kubectl()
	case Docker:
		return o.docker()
	default:
		return ""
	}
}

// misleading reports whether a name would mean something else in a command. A
// leading dash reads as a flag, a slash separates a kind from a name, and dots
// alone or a percent sign can point to a different API path.
func misleading(name string) bool {
	return strings.HasPrefix(name, "-") || strings.ContainsAny(name, "/%") || name == "." || name == ".."
}

// kubectl returns the kubectl command for a Kubernetes read.
func (o Operation) kubectl() string {
	resource := o.kubectlResource()
	builtIn := builtIns[o.Resource]
	clusterWide := builtIn.clusterWide && builtIn.group == o.Group
	if resource == "" || (clusterWide && o.Namespace != "") {
		return ""
	}

	var words []string
	var flags map[string]optionFlag // by option name
	options := maps.Clone(o.Options)

	switch {
	case o.Verb == "get" && o.Name != "" && resource == "pods" && options["subresource"] == "log":
		if options["container"] == "" {
			return "" // with several containers, Kubernetes refuses but kubectl picks one
		}
		delete(options, "subresource") // the word "logs" already says it
		words = []string{"kubectl", "logs", o.Name}
		flags = map[string]optionFlag{
			"container": {"--container", anyText},
			"previous":  {"--previous", yesOrNo},
			"tailLines": {"--tail", wholeNumber},
		}
	case o.Verb == "get" && o.Name != "":
		words = []string{"kubectl", "get", resource, o.Name}
	case o.Verb == "list" && o.Name == "":
		words = []string{"kubectl", "get", resource}
		flags = map[string]optionFlag{
			"fieldSelector": {"--field-selector", noOuterSpaces},
			"labelSelector": {"--selector", anyText},
		}
	default:
		return ""
	}

	// Without a namespace, kubectl uses the current one, but the API does not.
	switch {
	case o.Namespace != "":
		words = append(words, "-n", o.Namespace)
	case clusterWide:
		// There is no namespace to show.
	case o.Verb == "list":
		words = append(words, "--all-namespaces")
	default:
		return ""
	}
	return joinCommand(words, options, flags)
}

// builtIns holds common Kubernetes resources at version v1. Their name alone is
// enough for kubectl.
var builtIns = map[string]struct {
	group       string // empty for the core group
	clusterWide bool   // true when the resource lives outside namespaces
}{
	"configmaps":             {},
	"endpoints":              {},
	"events":                 {},
	"limitranges":            {},
	"namespaces":             {clusterWide: true},
	"nodes":                  {clusterWide: true},
	"persistentvolumeclaims": {},
	"persistentvolumes":      {clusterWide: true},
	"pods":                   {},
	"resourcequotas":         {},
	"secrets":                {},
	"serviceaccounts":        {},
	"services":               {},

	"daemonsets":   {group: "apps"},
	"deployments":  {group: "apps"},
	"replicasets":  {group: "apps"},
	"statefulsets": {group: "apps"},
	"cronjobs":     {group: "batch"},
	"jobs":         {group: "batch"},

	"endpointslices":      {group: "discovery.k8s.io"},
	"ingresses":           {group: "networking.k8s.io"},
	"networkpolicies":     {group: "networking.k8s.io"},
	"clusterrolebindings": {group: "rbac.authorization.k8s.io", clusterWide: true},
	"clusterroles":        {group: "rbac.authorization.k8s.io", clusterWide: true},
	"storageclasses":      {group: "storage.k8s.io", clusterWide: true},
}

// These match one resource, version and group, as Kubernetes allows them. They leave
// out characters such as the comma, which kubectl reads as the start of another resource.
var (
	resourcePattern = regexp.MustCompile(`^[a-z]([a-z0-9-]*[a-z0-9])?$`)
	versionPattern  = regexp.MustCompile(`^v[0-9]+((alpha|beta)[0-9]+)?$`)
	groupPattern    = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$`)
)

// kubectlResource returns the resource as kubectl expects it, or "" when it
// cannot be written. Resources that are not built in name their version and
// group, such as "certificates.v1.cert-manager.io".
func (o Operation) kubectlResource() string {
	builtIn, ok := builtIns[o.Resource]
	if ok && builtIn.group == o.Group && o.Version == "v1" {
		return o.Resource
	}
	if resourcePattern.MatchString(o.Resource) && versionPattern.MatchString(o.Version) && groupPattern.MatchString(o.Group) {
		return o.Resource + "." + o.Version + "." + o.Group
	}
	return ""
}

// dockerRead describes the docker command for one read.
type dockerRead struct {
	resource  string
	words     []string
	needsName bool
	flags     map[string]optionFlag // by option name
}

// dockerReads holds the Docker reads that have a command, by verb.
var dockerReads = map[string]dockerRead{
	"container.list":    {resource: "containers", words: []string{"docker", "ps"}, flags: map[string]optionFlag{"all": {"--all", yesOrNo}}},
	"container.inspect": {resource: "containers", words: []string{"docker", "container", "inspect"}, needsName: true},
	"container.logs":    {resource: "containers", words: []string{"docker", "logs"}, needsName: true, flags: map[string]optionFlag{"tail": {"--tail", wholeNumber}}},
	"container.stats":   {resource: "containers", words: []string{"docker", "stats", "--no-stream"}, needsName: true},
	"image.list":        {resource: "images", words: []string{"docker", "images"}, flags: map[string]optionFlag{"all": {"--all", yesOrNo}}},
}

// docker returns the docker command for a Docker read.
func (o Operation) docker() string {
	read, ok := dockerReads[o.Verb]
	if !ok || o.Resource != read.resource || read.needsName != (o.Name != "") {
		return ""
	}
	// Docker has none of these, so a value here is a mistake worth noticing.
	if o.Group != "" || o.Version != "" || o.Namespace != "" {
		return ""
	}
	// Since Docker 29, "docker images" hides untagged images unless it asks for all.
	if o.Verb == "image.list" && o.Options["all"] != "true" {
		return ""
	}
	words := slices.Clone(read.words)
	if read.needsName {
		words = append(words, o.Name)
	}
	return joinCommand(words, o.Options, read.flags)
}

// optionFlag is how a command writes an option. The pattern matches only the values that
// mean the same to the command as they do to the API.
type optionFlag struct {
	name    string
	pattern *regexp.Regexp
}

var (
	anyText = regexp.MustCompile(`^.+$`)
	// kubectl reads "f" as no, but Kubernetes reads it as yes.
	yesOrNo = regexp.MustCompile(`^(true|false)$`)
	// For -1, kubectl shows the whole log but Kubernetes refuses. kubectl reads 010 as 8.
	wholeNumber = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)
	// kubectl removes spaces around a field selector, but Kubernetes does not.
	noOuterSpaces = regexp.MustCompile(`^[^ ](.*[^ ])?$`)
)

// joinCommand adds one flag for each option and joins everything into a command.
// It returns "" when an option has no flag, when its value does not match the flag,
// or when a word has characters that a reader could misread.
func joinCommand(words []string, options map[string]string, flags map[string]optionFlag) string {
	for _, option := range slices.Sorted(maps.Keys(options)) {
		flag, ok := flags[option]
		if !ok || !flag.pattern.MatchString(options[option]) {
			return ""
		}
		words = append(words, flag.name+"="+options[option])
	}
	for i, word := range words {
		if !printable.MatchString(word) {
			return ""
		}
		words[i] = quote(word)
	}
	return strings.Join(words, " ")
}

// printable matches text made only of visible ASCII characters and spaces. Names
// in Kubernetes and Docker need no others. Control characters can redraw a
// terminal, and letters from other alphabets can look the same as ours.
var printable = regexp.MustCompile(`\A[ -~]*\z`)

// plainWord matches text that every common shell leaves alone.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./-][A-Za-z0-9_./:=@,+-]*$`)

// quote puts single quotes around a word that a shell could misread, so that the
// command is safe to copy and paste.
func quote(word string) string {
	if plainWord.MatchString(word) {
		return word
	}
	return "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
}
