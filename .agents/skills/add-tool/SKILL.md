---
name: add-tool
description: Add a new Kubernetes or Docker tool to Podtalk with its Go input struct, operations, classifier entry, tests, eval case and docs. Use when asked to support a new kubectl or docker capability.
---

# Add a Podtalk tool

Follow `docs/adding-a-tool.md`. These steps are mandatory; do not skip any.

1. Confirm there is an issue describing the tool, and that no existing tool in `internal/tools/` already covers it.
2. Create `internal/tools/<k8s|docker>/<tool_name>.go` with `tools.Define`:
   - `Name` is snake_case with a `k8s_` or `docker_` prefix.
   - The input is a Go struct with `json` and `jsonschema` tags. `Validate` checks every field; names use `tools.ValidateName` or another validator from `internal/tools/validate.go`. No free-form strings reach a path, selector or patch.
   - `Build` returns `[]op.Operation`. It never calls an API. Do not set a context; the `kube` client is already pinned. For namespaced Kubernetes resources, set `Namespace` from the validated input; `runner` refuses a namespaced operation without one.
   - Read tools return typed results, parsed from objects the `kube` or `docker` packages return.
3. Make sure `op.Operation.Equivalent()` prints the right `kubectl` or `docker` command for the new operation: add a rule to `internal/op/BEHAVIOR.md` first, then a test that names the rule.
4. Register the tool in `internal/tools/registry/registry.go`.
5. Add every operation the tool can produce to the allow-list in `internal/safety/classify.go`. If the tool applies a manifest, its content must pass the checks in `docs/safety-model.md` (Manifests).
6. Add table tests to `internal/safety/classify_test.go`, including at least one dangerous variant that must be `blocked`.
7. Add tool tests next to the tool: valid input to operations, invalid input rejected (a name with `/` or `..`, out-of-range numbers, an unknown kind), and result parsing with fixtures in `testdata/`. Use the `client-go` fake clientset or the Docker fake to check the exact request.
8. Add at least one prompt case to `internal/evals/prompts/`. For a change tool, set `approval: required`.
9. Update `docs/architecture.md` (tools table), `docs/safety-model.md` (class tables, if an operation is new) and `CHANGELOG.md` (Unreleased).
10. Run `make lint test`. Coverage of `internal/safety` must stay at 100%.

Never add a way to skip approval, never import `os/exec`, and never classify an unknown operation as `read` to make a test pass. If the capability cannot be made safe, stop and explain why in the issue.
