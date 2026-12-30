# Adding a tool

A tool is a typed function the model can call, such as `k8s_scale`. Adding one touches five places: the tool file, the classifier, tests, an eval case and the docs. Coding agents can follow the same steps with the `add-tool` skill.

## 1. Agree on the tool

Open an issue first. Say what the user wants to do, which Kubernetes or Docker API calls it makes, which `kubectl` or `docker` command it is equivalent to, and whether it reads or changes anything. Check that no existing tool already covers it with a different input.

## 2. Write the tool

One file per tool in `internal/tools/k8s/` or `internal/tools/docker/`. A tool declares its input as a Go struct, validates it, and turns it into operations. It never calls an API itself; `runner` does that after the safety gate.

```go
// internal/tools/k8s/scale.go
package k8s

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/roudra323/podtalk/internal/op"
	"github.com/roudra323/podtalk/internal/tools"
)

// ScaleInput is the model's input for k8s_scale.
type ScaleInput struct {
	Kind      string `json:"kind"      jsonschema:"enum=deployment,enum=statefulset,enum=replicaset"`
	Name      string `json:"name"      jsonschema:"description=Name of the workload"`
	Namespace string `json:"namespace"`
	Replicas  int    `json:"replicas"  jsonschema:"minimum=0,maximum=50"`
}

// Scale changes the number of replicas of a workload.
var Scale = tools.Define(tools.Spec[ScaleInput]{
	Name:        "k8s_scale",
	Description: "Change the number of replicas of a deployment, statefulset or replicaset.",
	Validate: func(in ScaleInput) error {
		if err := tools.ValidateName(in.Name); err != nil {
			return fmt.Errorf("name: %w", err)
		}
		if err := tools.ValidateName(in.Namespace); err != nil {
			return fmt.Errorf("namespace: %w", err)
		}
		if in.Replicas < 0 || in.Replicas > 50 {
			return errors.New("replicas must be between 0 and 50")
		}
		return tools.OneOf(in.Kind, "deployment", "statefulset", "replicaset")
	},
	Build: func(in ScaleInput) ([]op.Operation, error) {
		patch, err := json.Marshal(map[string]any{"spec": map[string]int{"replicas": in.Replicas}})
		if err != nil {
			return nil, err
		}
		return []op.Operation{{
			Backend:   op.Kubernetes,
			Verb:      "patch",
			Group:     "apps",
			Version:   "v1",
			Resource:  in.Kind + "s",
			Namespace: in.Namespace,
			Name:      in.Name,
			Options:   map[string]string{"subresource": "scale", "replicas": strconv.Itoa(in.Replicas)},
			Body:      patch,
		}}, nil
	},
	Preview: tools.PreviewServerDryRun,
})
```

Rules:

- **Validate every string.** Use `tools.ValidateName` (a DNS-1123 name or label) and the other validators in `internal/tools/validate.go`. Never pass a free-form string from the model into a path, a selector or a patch without validating it.
- **Produce operations, do not perform them.** Tools have no access to `kube` or `docker`; `depguard` enforces this.
- **Do not set the context.** The `kube` client is already pinned to the session's context. Set the namespace from validated input for namespaced resources.
- **Do not declare the class.** The classifier decides it from the operations.
- Keep `Description` short and concrete; the model reads it to choose tools. The JSON schema the model sees is generated from the struct and its `jsonschema` tags.
- Make sure `op.Operation.Equivalent()` prints the right `kubectl` or `docker` command for the new operation: add a rule to [its behavior sheet](../internal/op/BEHAVIOR.md) first, then a test that names the rule.

Register the tool in `internal/tools/registry/registry.go`. The registry is its own package, because it imports the tool packages and they import `internal/tools`.

## 3. Classify it

Add every operation the tool can produce to the allow-list in `internal/safety/classify.go`. Then add table tests in `internal/safety/classify_test.go`:

```go
func TestClassifyScale(t *testing.T) {
	tests := []struct {
		name string
		op   op.Operation
		want safety.Class
	}{
		{"scaling a deployment is a change", scaleOp("apps", "deployments", "demo"), safety.ClassChange},
		{"scaling with a label selector is blocked", withOption(scaleOp("apps", "deployments", "demo"), "labelSelector", "app"), safety.ClassBlocked},
		{"scaling a deployment with no namespace is blocked", scaleOp("apps", "deployments", ""), safety.ClassBlocked},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := safety.Classify(tc.op); got != tc.want {
				t.Errorf("Classify() = %q, want %q", got, tc.want)
			}
		})
	}
}
```

Include at least one dangerous variant for every tool. Coverage of `internal/safety` must stay at 100%.

## 4. Test the tool

In the tool's `_test.go` file, test that valid input builds the expected operations, that invalid input (a name with `/` or `..`, a negative number, an unknown kind) is rejected, and, for read tools, that the result is parsed correctly from fixtures recorded from the demo cluster in `testdata/`. Use the `client-go` fake clientset or the Docker fake to check the exact request `runner` sends.

## 5. Add an eval case

Add at least one prompt case in `internal/evals/prompts/` that should lead the model to call the tool, with the expected arguments, and for a change tool `approval: required`. See [evals](evals.md).

## 6. Update the docs

- Add the tool to the table in [architecture](architecture.md#tools).
- If you added an operation, update the class tables in the [safety model](safety-model.md).
- Add a line to `CHANGELOG.md` under Unreleased.

## Checklist

- [ ] Tool file with input struct, validation and `Build`
- [ ] Registered in `internal/tools/registry/registry.go`
- [ ] `Equivalent()` prints the right command, with a test
- [ ] Classifier entries with tests, including a dangerous variant
- [ ] Tool tests for valid and invalid input and result parsing
- [ ] Prompt eval case
- [ ] Docs and changelog updated
- [ ] `make lint test` passes
