package op_test

import (
	"bytes"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/roudra323/podtalk/internal/op"
)

// example is an operation and the command it must give. Every test name starts with the
// rule it checks, such as K9. The rules are in BEHAVIOR.md.
type example struct {
	name      string
	operation op.Operation
	command   string
}

// The cases that must show nothing start from one of these examples and change something.
// No test changes the examples themselves: with and without return a changed copy.
var (
	listPods = example{"K1 lists pods in one namespace",
		op.Operation{Backend: op.Kubernetes, Verb: "list", Version: "v1", Resource: "pods", Namespace: "demo"}, "kubectl get pods -n demo"}
	getPod = example{"K2 gets one pod", with(listPods.operation, "Verb", "get", "Name", "web"), "kubectl get pods web -n demo"}
	podLog = example{"K3 reads the log of one container",
		with(getPod.operation, "subresource", "log", "container", "app"), "kubectl logs web -n demo --container=app"}
	previousLog = example{"K4 reads the last lines of the previous run",
		with(podLog.operation, "previous", "true", "tailLines", "50"), "kubectl logs web -n demo --container=app --previous=true --tail=50"}
	failedPods = example{"K5 lists pods with a label that have failed",
		with(listPods.operation, "labelSelector", "app=web", "fieldSelector", "status.phase=Failed"), "kubectl get pods -n demo --field-selector=status.phase=Failed --selector=app=web"}
	listDeployments = example{"K6 lists a common resource by its short name",
		with(listPods.operation, "Group", "apps", "Resource", "deployments"), "kubectl get deployments -n demo"}
	listCertificates = example{"K7 lists another resource by its full name",
		with(listPods.operation, "Group", "cert-manager.io", "Resource", "certificates"), "kubectl get certificates.v1.cert-manager.io -n demo"}
	getCertificate = example{"K14 gets one custom resource",
		with(listCertificates.operation, "Verb", "get", "Name", "web"), "kubectl get certificates.v1.cert-manager.io web -n demo"}
	listNodes = example{"K10 lists something for the whole cluster",
		op.Operation{Backend: op.Kubernetes, Verb: "list", Version: "v1", Resource: "nodes"}, "kubectl get nodes"}
	getNode = example{"K13 gets one thing for the whole cluster",
		with(listNodes.operation, "Verb", "get", "Name", "worker-1"), "kubectl get nodes worker-1"}

	listImages = example{"D2 lists all images",
		op.Operation{Backend: op.Docker, Verb: "image.list", Resource: "images", Options: map[string]string{"all": "true"}}, "docker images --all=true"}
	inspectContainer = example{"D3 inspects a container",
		op.Operation{Backend: op.Docker, Verb: "container.inspect", Resource: "containers", Name: "postgres-dev"}, "docker container inspect postgres-dev"}
	listContainers = example{"D1 lists containers, including stopped ones",
		with(inspectContainer.operation, "Verb", "container.list", "Name", "", "all", "true"), "docker ps --all=true"}
	containerLogs = example{"D4 reads the last log lines of a container",
		with(inspectContainer.operation, "Verb", "container.logs", "tail", "50"), "docker logs postgres-dev --tail=50"}
	containerStats = example{"D5 reads the resource use of a container once",
		with(inspectContainer.operation, "Verb", "container.stats"), "docker stats --no-stream postgres-dev"}

	kubernetesExamples = []example{listPods, getPod, podLog, previousLog, failedPods, listDeployments,
		listCertificates, getCertificate, listNodes, getNode}
	dockerExamples = []example{listContainers, listImages, inspectContainer, containerLogs, containerStats}
	allExamples    = slices.Concat(kubernetesExamples, dockerExamples)
)

// with returns a copy with some values changed, given in pairs such as "Name", "web".
// A name that is not a field of the struct is an option.
func with(operation op.Operation, pairs ...string) op.Operation {
	options := map[string]string{}
	maps.Copy(options, operation.Options)
	for pair := range slices.Chunk(pairs, 2) {
		name, value := pair[0], pair[1]
		field := reflect.ValueOf(&operation).Elem().FieldByName(name)
		switch {
		case name == "Body":
			operation.Body = []byte(value)
		case field.IsValid():
			field.SetString(value)
		default:
			options[name] = value
		}
	}
	operation.Options = options
	return operation
}

// without returns a copy that lacks one option.
func without(operation op.Operation, option string) op.Operation {
	operation = with(operation)
	delete(operation.Options, option)
	return operation
}

func checkCommand(t *testing.T, operation op.Operation, want string) {
	t.Helper()
	if got := operation.Equivalent(); got != want {
		t.Errorf("Equivalent() = %q, want %q", got, want)
	}
}

// checkShowsNothing also checks the start, because a case that starts from an operation
// without a command proves nothing.
func checkShowsNothing(t *testing.T, start example, changed op.Operation) {
	t.Helper()
	checkCommand(t, start.operation, start.command)
	checkCommand(t, changed, "")
}

func TestEquivalentCommands(t *testing.T) {
	long := strings.Repeat("a", 10_000)
	tests := slices.Concat(allExamples, []example{
		{"K1 empty options and an empty body are the same as none", with(listPods.operation, "Body", ""), "kubectl get pods -n demo"},
		{"K4 only the previous run", with(podLog.operation, "previous", "true"), "kubectl logs web -n demo --container=app --previous=true"},
		{"K4 not the previous run", with(podLog.operation, "previous", "false"), "kubectl logs web -n demo --container=app --previous=false"},
		{"K4 no lines at all", with(podLog.operation, "tailLines", "0"), "kubectl logs web -n demo --container=app --tail=0"},
		{"K5 a label with a slash", with(listPods.operation, "labelSelector", "app.kubernetes.io/name=web"), "kubectl get pods -n demo --selector=app.kubernetes.io/name=web"},
		{"K7 another version of a common resource", with(listDeployments.operation, "Version", "v1beta1"), "kubectl get deployments.v1beta1.apps -n demo"},
		{"K7 events in their newer group", with(listPods.operation, "Resource", "events", "Group", "events.k8s.io"), "kubectl get events.v1.events.k8s.io -n demo"},
		{"K8 nodes of another group", with(listNodes.operation, "Group", "example.com", "Namespace", "demo"), "kubectl get nodes.v1.example.com -n demo"},
		{"K8 one pod of another group", with(getPod.operation, "Group", "example.com"), "kubectl get pods.v1.example.com web -n demo"},
		{"K9 lists pods in every namespace", with(listPods.operation, "Namespace", ""), "kubectl get pods --all-namespaces"},
		{"K9 lists failed pods in every namespace", with(failedPods.operation, "Namespace", ""), "kubectl get pods --all-namespaces --field-selector=status.phase=Failed --selector=app=web"},
		{"K10 lists nodes with a label", with(listNodes.operation, "labelSelector", "disk=ssd"), "kubectl get nodes --selector=disk=ssd"},
		{"K11 lists certificates in every namespace", with(listCertificates.operation, "Namespace", ""), "kubectl get certificates.v1.cert-manager.io --all-namespaces"},
		{"K11 lists nodes of another group in every namespace", with(listNodes.operation, "Group", "example.com"), "kubectl get nodes.v1.example.com --all-namespaces"},
		{"K12 gets one deployment", with(listDeployments.operation, "Verb", "get", "Name", "web"), "kubectl get deployments web -n demo"},
		{"K13 gets one namespace", with(getNode.operation, "Resource", "namespaces", "Name", "demo"), "kubectl get namespaces demo"},
		{"D1 lists only running containers", without(listContainers.operation, "all"), "docker ps"},
		{"D1 all is false", with(listContainers.operation, "all", "false"), "docker ps --all=false"},
		{"D4 reads the whole log", without(containerLogs.operation, "tail"), "docker logs postgres-dev"},
		{"D4 reads no lines at all", with(containerLogs.operation, "tail", "0"), "docker logs postgres-dev --tail=0"},
		{"A2 flags inside a container", with(podLog.operation, "container", "app --previous=true --tail=50"), "kubectl logs web -n demo '--container=app --previous=true --tail=50'"},
		{"A2 a flag inside a selector", with(listPods.operation, "fieldSelector", "status.phase=Failed --selector=app=web"), "kubectl get pods -n demo '--field-selector=status.phase=Failed --selector=app=web'"},
		{"A2 a flag inside a Docker name", with(inspectContainer.operation, "Verb", "container.logs", "Name", "postgres-dev --tail=50"), "docker logs 'postgres-dev --tail=50'"},
		{"A4 quotes an option as a whole", with(listPods.operation, "labelSelector", "app in (web, api)"), "kubectl get pods -n demo '--selector=app in (web, api)'"},
		{"A4 quotes a pod name", with(getPod.operation, "Name", "$(reboot)"), "kubectl get pods '$(reboot)' -n demo"},
		{"A4 quotes a pod name that ends with a space", with(getPod.operation, "Name", "web "), "kubectl get pods 'web ' -n demo"},
		{"A4 quotes a namespace", with(getPod.operation, "Namespace", "~root"), "kubectl get pods web -n '~root'"},
		{"A5 shows a long pod name in full", with(getPod.operation, "Name", long), "kubectl get pods " + long + " -n demo"},
		{"A5 shows a long namespace in full", with(getPod.operation, "Namespace", long), "kubectl get pods web -n " + long},
		{"A5 shows a long label in full", with(listPods.operation, "labelSelector", "app="+long), "kubectl get pods -n demo --selector=app=" + long},
		{"A5 shows a long container name in full", with(inspectContainer.operation, "Name", long), "docker container inspect " + long},
		{"A7 an empty operation", op.Operation{}, ""},
	})
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkCommand(t, test.operation, test.command)
		})
	}
}

func TestEquivalentCommonResources(t *testing.T) {
	tests := []struct{ rule, group, resource, inDemo, everywhere string }{
		{"K9", "", "pods", "kubectl get pods -n demo", "kubectl get pods --all-namespaces"},
		{"K9", "", "services", "kubectl get services -n demo", "kubectl get services --all-namespaces"},
		{"K9", "", "endpoints", "kubectl get endpoints -n demo", "kubectl get endpoints --all-namespaces"},
		{"K9", "", "configmaps", "kubectl get configmaps -n demo", "kubectl get configmaps --all-namespaces"},
		{"K9", "", "secrets", "kubectl get secrets -n demo", "kubectl get secrets --all-namespaces"},
		{"K9", "", "events", "kubectl get events -n demo", "kubectl get events --all-namespaces"},
		{"K9", "", "serviceaccounts", "kubectl get serviceaccounts -n demo", "kubectl get serviceaccounts --all-namespaces"},
		{"K9", "", "persistentvolumeclaims", "kubectl get persistentvolumeclaims -n demo", "kubectl get persistentvolumeclaims --all-namespaces"},
		{"K9", "", "limitranges", "kubectl get limitranges -n demo", "kubectl get limitranges --all-namespaces"},
		{"K9", "", "resourcequotas", "kubectl get resourcequotas -n demo", "kubectl get resourcequotas --all-namespaces"},
		{"K9", "apps", "deployments", "kubectl get deployments -n demo", "kubectl get deployments --all-namespaces"},
		{"K9", "apps", "replicasets", "kubectl get replicasets -n demo", "kubectl get replicasets --all-namespaces"},
		{"K9", "apps", "statefulsets", "kubectl get statefulsets -n demo", "kubectl get statefulsets --all-namespaces"},
		{"K9", "apps", "daemonsets", "kubectl get daemonsets -n demo", "kubectl get daemonsets --all-namespaces"},
		{"K9", "batch", "jobs", "kubectl get jobs -n demo", "kubectl get jobs --all-namespaces"},
		{"K9", "batch", "cronjobs", "kubectl get cronjobs -n demo", "kubectl get cronjobs --all-namespaces"},
		{"K9", "networking.k8s.io", "ingresses", "kubectl get ingresses -n demo", "kubectl get ingresses --all-namespaces"},
		{"K9", "networking.k8s.io", "networkpolicies", "kubectl get networkpolicies -n demo", "kubectl get networkpolicies --all-namespaces"},
		{"K9", "discovery.k8s.io", "endpointslices", "kubectl get endpointslices -n demo", "kubectl get endpointslices --all-namespaces"},
		{"K10", "", "nodes", "", "kubectl get nodes"},
		{"K10", "", "namespaces", "", "kubectl get namespaces"},
		{"K10", "", "persistentvolumes", "", "kubectl get persistentvolumes"},
		{"K10", "storage.k8s.io", "storageclasses", "", "kubectl get storageclasses"},
		{"K10", "rbac.authorization.k8s.io", "clusterroles", "", "kubectl get clusterroles"},
		{"K10", "rbac.authorization.k8s.io", "clusterrolebindings", "", "kubectl get clusterrolebindings"},
	}
	for _, test := range tests {
		everywhere := with(listNodes.operation, "Group", test.group, "Resource", test.resource)
		t.Run("K6 and "+test.rule+" "+test.resource, func(t *testing.T) {
			checkCommand(t, everywhere, test.everywhere)
			checkCommand(t, with(everywhere, "Namespace", "demo"), test.inDemo)
		})
		t.Run("K7 and K8 another version or group of "+test.resource, func(t *testing.T) {
			checkCommand(t, everywhere, test.everywhere)
			otherVersion := with(everywhere, "Version", "v2").Equivalent()
			otherGroup := with(everywhere, "Group", "example.com").Equivalent()
			if otherVersion == test.everywhere || otherGroup == test.everywhere || otherGroup == "" {
				t.Errorf("Equivalent() = %q and %q, want the full name", otherVersion, otherGroup)
			}
		})
	}
}

func TestEquivalentShowsNothing(t *testing.T) {
	named := []example{getPod, podLog, getCertificate, getNode, inspectContainer, containerLogs, containerStats}
	unnamed := []example{listPods, listCertificates, listNodes, listContainers, listImages}
	inNamespace := []example{listPods, getPod, podLog, listCertificates, getCertificate}
	notNames := []string{"deployment/web", "/", "web%2Fapi", "%", ".", ".."}
	notNumbers := []string{"-1", "many", "all", "010", "+5", "5.0", "1e3", "0x10", "1_000", " 5", "5 ", "5;reboot"}
	notYesOrNo := []string{"f", "t", "1", "0", "yes", "no", "True", "FALSE", " true", "true ", "false;reboot"}

	// Each value replaces each field or option of each start, one at a time.
	tests := []struct {
		rule           string
		starts         []example
		fields, values []string
	}{
		{"K10", []example{listNodes}, []string{"Namespace"}, []string{"demo"}},
		{"K12", []example{getPod, podLog, previousLog}, []string{"Namespace"}, []string{""}},
		{"K13", []example{getNode}, []string{"Namespace"}, []string{"demo"}},
		{"K14", []example{getCertificate}, []string{"Namespace"}, []string{""}},
		{"N1", allExamples, []string{"force", "LabelSelector", ""}, []string{"1", ""}},
		{"N1", []example{listPods, listNodes, failedPods}, []string{"container", "previous", "tailLines", "tail", "all", "subresource"}, []string{"1", "log"}},
		{"N1", []example{getPod, getNode}, []string{"container", "previous", "tailLines", "labelSelector", "fieldSelector"}, []string{"1"}},
		{"N1", []example{getPod, podLog, getNode}, []string{"subresource"}, []string{"status", "Log", "log/"}},
		{"N1", []example{podLog, previousLog}, []string{"labelSelector", "fieldSelector", "tail", "all"}, []string{"1"}},
		{"N1", dockerExamples, []string{"tailLines", "previous", "container", "labelSelector"}, []string{"1"}},
		{"N1", []example{listContainers, listImages, inspectContainer, containerStats}, []string{"tail"}, []string{"1"}},
		{"N1", []example{inspectContainer, containerLogs, containerStats}, []string{"all"}, []string{"1"}},
		{"N2", []example{listPods, failedPods}, []string{"labelSelector", "fieldSelector"}, []string{""}},
		{"N2", []example{podLog, previousLog}, []string{"subresource", "container", "previous", "tailLines"}, []string{""}},
		{"N2", []example{listContainers, listImages}, []string{"all"}, []string{""}},
		{"N2", []example{containerLogs}, []string{"tail"}, []string{""}},
		{"N3", allExamples, []string{"Body"}, []string{`{"spec":{"replicas":3}}`, " "}},
		{"N4", named, []string{"Name"}, []string{"--all-namespaces", "-w", "-"}},
		{"N4", inNamespace, []string{"Namespace"}, []string{"--all-namespaces", "-A", "-"}},
		{"N5", named, []string{"Name"}, notNames},
		{"N5", inNamespace, []string{"Namespace"}, notNames},
		{"N7", []example{listPods}, []string{"Resource"}, []string{"pods,secrets"}},
		{"N7", []example{listCertificates}, []string{"Resource", "Version", "Group"}, []string{"certificates,secrets", "secrets,v1", "v1,secrets"}},
		{"N8", allExamples, []string{"Resource"}, []string{""}},
		{"N8", kubernetesExamples, []string{"Version"}, []string{""}},
		{"N8", []example{listPods}, []string{"Resource", "Version"}, []string{"v2", "certificates", "Pods", "pods/web"}},
		{"N8", []example{listDeployments, listCertificates, getCertificate}, []string{"Group"}, []string{""}},
		{"N8", []example{listCertificates}, []string{"Resource", "Version"}, []string{"v1.cert-manager"}},
		{"N8", []example{listCertificates}, []string{"Resource", "Version", "Group"}, []string{"Certificates", "web/api", "-web", "web-", "web api", "web;reboot", "web.", ".web", "web..api", "web.-api", "web.api-", "."}},
		{"N9", named, []string{"Name"}, []string{""}},
		{"N9", unnamed, []string{"Name"}, []string{"web"}},
		{"N10", dockerExamples, []string{"Namespace", "Group", "Version"}, []string{"v1"}},
		{"N10", dockerExamples, []string{"Resource"}, []string{"pods", "volumes"}},
		{"N10", []example{listContainers, inspectContainer, containerLogs, containerStats}, []string{"Resource"}, []string{"images"}},
		{"N10", []example{listImages}, []string{"Resource"}, []string{"containers"}},
		{"N11", allExamples, []string{"Verb", "Backend"}, []string{"", "explode", "GET", "delete", "patch", "describe", "container.stop", "Kubernetes", "podman"}},
		{"N11", kubernetesExamples, []string{"Verb", "Backend"}, []string{"container.list", "image.list", "docker"}},
		{"N11", dockerExamples, []string{"Verb", "Backend"}, []string{"get", "list", "kubernetes"}},
		{"N12", []example{podLog, previousLog}, []string{"Resource", "Group"}, []string{"services", "nodes", "apps"}},
		{"N14", []example{podLog, previousLog}, []string{"tailLines"}, notNumbers},
		{"N14", []example{containerLogs}, []string{"tail"}, notNumbers},
		{"N15", []example{podLog, previousLog}, []string{"previous"}, notYesOrNo},
		{"N15", []example{listContainers, listImages}, []string{"all"}, notYesOrNo},
		{"N16", []example{listPods, failedPods, listNodes}, []string{"fieldSelector"}, []string{" ", "  ", " status.phase=Failed", "status.phase=Failed "}},
		{"N17", []example{listImages}, []string{"all"}, []string{"false"}},
	}
	for _, test := range tests {
		for _, start := range test.starts {
			for _, field := range test.fields {
				for _, value := range test.values {
					t.Run(fmt.Sprintf("%s %s but %s is %q", test.rule, start.command, field, value), func(t *testing.T) {
						checkShowsNothing(t, start, with(start.operation, field, value))
					})
				}
			}
		}
	}
}

func TestEquivalentShowsNothingAfterOtherChanges(t *testing.T) {
	tests := []struct {
		name    string
		start   example
		changed op.Operation
	}{
		{"A2 a dot moved from the group to the version", listCertificates, with(listCertificates.operation, "Version", "v1.cert-manager", "Group", "io")},
		{"A2 a full name in the resource", listCertificates, with(listCertificates.operation, "Resource", "certificates.v1.cert-manager.io", "Group", "")},
		{"A2 a name inside the resource", getPod, with(listPods.operation, "Resource", "pods web")},
		{"A2 a namespace inside the name", getPod, with(getPod.operation, "Name", "web -n demo", "Namespace", "")},
		{"N1 a container but no log", podLog, without(podLog.operation, "subresource")},
		{"N12 the log of a deployment", podLog, with(podLog.operation, "Resource", "deployments", "Group", "apps")},
		{"N13 a log without a container", podLog, without(podLog.operation, "container")},
		{"N13 a log of the previous run without a container", previousLog, without(previousLog.operation, "container")},
		{"N17 an image list without the option all", listImages, without(listImages.operation, "all")},
		{"N1 and N4 together", getPod, with(getPod.operation, "force", "true", "Name", "--all-namespaces")},
		{"N3 and N9 together", getPod, with(getPod.operation, "Body", "{}", "Name", "")},
		{"N10 and N14 together", containerLogs, with(containerLogs.operation, "tail", "-1", "Namespace", "demo")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkShowsNothing(t, test.start, test.changed)
		})
	}
}

func TestEquivalentRefusesUnusualCharacters(t *testing.T) {
	// Control characters, a color code, invisible characters, text that runs right to left,
	// a Cyrillic letter, an accent, a digit of another alphabet and a broken byte.
	characters := []string{"\n", "\r", "\t", "\x00", "\x7f", "\x1b[2J", "\u00a0", "\u200b", "\u202e", "\u0430", "\u00e9", "\u0665", "\xff"}
	for _, start := range allExamples {
		values := map[string]string{
			"Backend": string(start.operation.Backend), "Verb": start.operation.Verb, "Group": start.operation.Group,
			"Version": start.operation.Version, "Resource": start.operation.Resource,
			"Namespace": start.operation.Namespace, "Name": start.operation.Name,
		}
		maps.Copy(values, start.operation.Options)
		maps.DeleteFunc(values, func(_, value string) bool { return value == "" })

		for field, value := range values {
			for _, character := range characters {
				t.Run(fmt.Sprintf("N6 %s but %s has %q", start.command, field, character), func(t *testing.T) {
					checkShowsNothing(t, start, with(start.operation, field, character+value))
					checkShowsNothing(t, start, with(start.operation, field, value[:1]+character+value[1:]))
					checkShowsNothing(t, start, with(start.operation, field, value+character))
				})
			}
		}
	}
}

// The test walks through the struct, so a field added later fails until it has a case.
func TestEquivalentDependsOnEveryField(t *testing.T) {
	changes := map[string][]string{
		"Backend": {"Backend", "docker"}, "Verb": {"Verb", "list"}, "Group": {"Group", "example.com"},
		"Version": {"Version", "v2"}, "Resource": {"Resource", "services"}, "Namespace": {"Namespace", "other"},
		"Name": {"Name", "api"}, "Options": {"subresource", "log", "container", "app"}, "Body": {"Body", "{}"},
	}
	for _, field := range reflect.VisibleFields(reflect.TypeFor[op.Operation]()) {
		t.Run("A2 another "+field.Name, func(t *testing.T) {
			change, found := changes[field.Name]
			if !found {
				t.Fatalf("no case changes the field %s: add one", field.Name)
			}
			checkCommand(t, getPod.operation, getPod.command)
			if got := with(getPod.operation, change...).Equivalent(); got == getPod.command {
				t.Errorf("Equivalent() = %q for two different operations", got)
			}
		})
	}
}

func TestEquivalentIgnoresOptionOrder(t *testing.T) {
	for _, start := range []example{previousLog, failedPods} {
		t.Run("A1 "+start.command, func(t *testing.T) {
			// Go walks through a map in a random order, so a few tries could pass by luck.
			// Each copy also gets its options in a random order.
			for range 500 {
				if got := with(start.operation).Equivalent(); got != start.command {
					t.Fatalf("Equivalent() = %q, want %q", got, start.command)
				}
			}
		})
	}
}

func TestEquivalentOnlyReads(t *testing.T) {
	for _, start := range allExamples {
		t.Run("A6 "+start.command, func(t *testing.T) {
			for _, test := range []example{start, {"", with(start.operation, "Body", "{}"), ""}} {
				options, body := maps.Clone(test.operation.Options), bytes.Clone(test.operation.Body)
				checkCommand(t, test.operation, test.command)
				if !maps.Equal(test.operation.Options, options) || !bytes.Equal(test.operation.Body, body) {
					t.Errorf("Equivalent() changed the operation to %+v", test.operation)
				}
			}
		})
	}
}
