# Coding standards

These are the rules for all code in Podtalk, written by people or by coding agents. The compiler, `golangci-lint`, ESLint and the tests enforce many of them; reviewers enforce the rest. When a rule and a real need conflict, open an issue or a decision record instead of quietly breaking the rule.

Most of Podtalk is Go. The web UI in `web/` is React and TypeScript, and has its own short section.

**Contents:** [Principles](#1-principles) · [Tooling](#2-languages-and-tooling) · [Structure](#3-project-structure-and-boundaries) · [Naming](#4-naming) · [Types and interfaces](#5-types-and-interfaces) · [Errors](#6-errors) · [Concurrency and context](#7-concurrency-and-context) · [Safety rules](#8-safety-rules) · [Logging](#9-logging-and-the-audit-log) · [Testing](#10-testing) · [CLI and TUI](#11-cli-and-tui) · [Server](#12-local-server) · [Web UI](#13-web-ui) · [Dependencies](#14-dependencies) · [Docs](#15-documentation-and-comments) · [Git](#16-git-and-pull-requests) · [Performance](#17-performance)

## 1. Principles

1. **Safety beats convenience.** If a change makes Podtalk easier to use but weakens the [safety model](safety-model.md), it does not go in.
2. **Code decides, the model suggests.** The model chooses tools and explains results; code decides what may run.
3. **Clear is better than clever.** Write plain Go that a new contributor can read top to bottom. Follow the [Google Go Style Guide](https://google.github.io/styleguide/go/guide), and its [Decisions](https://google.github.io/styleguide/go/decisions) for details. Where this page says something different, this page wins. New to Go? Read [Effective Go](https://go.dev/doc/effective_go) first for the basics; it does not cover newer features such as generics.
4. **Small units.** A function does one thing; a file holds one idea. Split files that pass about 400 lines.
5. **Tests ship with the code.** No behavior change without a test that would have caught it.
6. **Leave it better.** Fix a small nearby problem if it is safe; open an issue for a big one.

## 2. Languages and tooling

| Area | Standard |
| --- | --- |
| Go | Go 1.27 is the reference version. `go.mod` says `go 1.26.0`, so both supported Go releases (1.26 and 1.27) build Podtalk |
| Formatting | `gofmt` and `goimports` (run by `golangci-lint fmt`); no hand formatting debates |
| Lint | `golangci-lint` v2 with the repository's `.golangci.yml` |
| Vulnerabilities | `govulncheck ./...` in CI |
| Tests | the standard `testing` package with `-race`; `go-cmp` for comparing values |
| Build and tasks | `make` targets (`make build`, `make test`, `make lint`, `make dev`); GoReleaser for releases |
| Web UI | Node.js 24 or later (26 LTS in `.nvmrc`), pnpm, TypeScript 6.0 strict, Vite, React, ESLint, Prettier, Vitest. Node is needed only to build the UI; the Podtalk binary does not need it |
| Editor | `.editorconfig`: UTF-8, LF, tabs for Go and Makefiles, 2 spaces elsewhere, final newline |

Linters that must stay on in `.golangci.yml`: `govet`, `staticcheck`, `errcheck`, `ineffassign`, `unused`, `gosec`, `errorlint`, `bodyclose`, `contextcheck`, `noctx`, `revive`, `misspell`, `nolintlint`, `forbidigo`, and `depguard` with these rules:

- `os/exec` and `syscall.Exec` are denied everywhere except `cmd/podtalk-evals` and `internal/evals`.
- `internal/kube` and `internal/docker` may be imported only by `internal/runner` and their own tests. Analyzers get objects from `runner` read operations, never from the clients directly.
- `internal/cli`, `internal/tui`, `internal/server`, `internal/mcp` and `internal/render` are never imported by core packages.

`forbidigo` bans `fmt.Print*` outside `internal/cli`, `internal/tui` and `internal/render`, and bans `panic` outside `main` and tests.

Do not disable a linter inline without a reason: `//nolint:gosec // G304: path comes from our own config dir`. `nolintlint` enforces the reason.

## 3. Project structure and boundaries

```
cmd/podtalk           main: parse flags, build dependencies, run
internal/cli, tui, server, mcp, render     front ends: depend on the core, never the other way
internal/agent, tools, op, safety, approval, anonymize, analyzers, runner, audit, config, perr, provider
internal/kube, docker                 API clients: reached only through runner
web/                                  React UI; talks to the server over HTTP only
```

- **Everything is `internal/`.** Podtalk is an application, not a library. Nothing is public API in v1.
- **Dependencies point inward.** Front ends depend on the core; the core never imports a front end, Bubble Tea, Cobra or `net/http` server code.
- **Package by feature, not by kind.** `internal/analyzers/oomkilled.go`, not `internal/utils/pods.go`. No `util`, `common`, `helpers` or `misc` packages.
- **Small packages with clear names.** A package name is short, lower case, one word, and says what it provides (`audit`, `anonymize`). Avoid stutter: `audit.Entry`, not `audit.AuditEntry`.
- **Tests sit next to the code** in `_test.go` files. Use the external test package (`package safety_test`) for black-box tests of exported behavior, and the same package only when a test needs unexported details.
- **Side effects at the edges.** Pure logic (classification, content checks, analyzers, anonymization, redaction) takes values and returns values. Only `runner` performs operations; only `provider` calls model APIs; only `audit` and `config` touch Podtalk's files.
- **No global mutable state** and no `init()` with side effects. Build dependencies in `main` and pass them in.

## 4. Naming

| Kind | Style | Example |
| --- | --- | --- |
| Packages | short, lower case, one word | `anonymize`, `runner` |
| Files | lower case, underscores only when needed | `rollout_status.go`, `classify_test.go` |
| Exported identifiers | MixedCaps | `Classify`, `PlanStep` |
| Unexported identifiers | mixedCaps | `podName`, `defaultTimeout` |
| Initialisms | all one case | `ID`, `URL`, `HTTPServer`, `apiURL` |
| Interfaces with one method | method name + `er` | `Approver`, `Clock` |
| Errors | `Err` prefix for sentinels, `Error` suffix for types | `ErrApprovalDenied`, `ValidationError` |
| Booleans | `is`, `has`, `can`, `should` when it reads better | `isReadOnly`, `hasEndpoints` |
| Constants | MixedCaps, not UPPER_SNAKE | `DefaultTimeout` |

- Use full words for anything that lives longer than a few lines: `namespace`, not `ns`; `deployment`, not `dep`. Short names are fine for small scopes (`i`, `p` for a pod in a loop, `ctx`).
- Name functions with a verb: `ClassifyOperation`, `BuildScanReport`. Getters have no `Get` prefix: `op.Equivalent()`, not `op.GetEquivalent()`.
- Use `time.Duration` for durations, never plain integers with a unit in the name. Sizes in bytes end in `Bytes`: `MaxOutputBytes`.

## 5. Types and interfaces

- **Accept interfaces, return structs.** Define an interface in the package that uses it, with only the methods it needs. Do not create an interface for a single implementation "just in case"; tests may supply fakes for interfaces that exist for a real reason.
- **Keep interfaces small.** One to three methods. `Provider` and `Approver` are examples.
- **Validate at the boundary.** Model tool input, HTTP bodies, config files, environment variables and Docker or Kubernetes data are decoded into structs and validated before use. Decode JSON with unknown fields disallowed for tool input and HTTP bodies. Inside the boundary, trust the types.
- **Make the zero value useful, or make it impossible.** If a type needs setup, give it a constructor (`NewRunner(...)`) and unexported fields.
- **Use typed string constants for closed sets**, with a `switch` that handles every case and a `default` that returns an error:

  ```go
  type Class string

  const (
      ClassRead    Class = "read"
      ClassChange  Class = "change"
      ClassBlocked Class = "blocked"
  )
  ```

- **No `any` in signatures** of core packages except where an API truly is untyped (raw JSON is `json.RawMessage`). Use generics only when they remove real duplication.
- Prefer value receivers for small immutable types and pointer receivers for types with state; do not mix them on one type.
- Copy slices and maps you receive if you keep them, and do not return internal ones that callers could change.

## 6. Errors

- **Errors are values.** Return `error` as the last result. Check every error; `errcheck` enforces it.
- **Add context to errors** with `%w`, so that callers can check the original error: `fmt.Errorf("scale deployment %s: %w", name, err)`.
- **Use `%v` only to hide the original error on purpose**, for example when callers must not depend on a library's error type. `errorlint` rejects it without a reason: `//nolint:errorlint // callers must not depend on the Docker client's errors`.
- **Error messages** are lower case, have no trailing punctuation, and say what was being done.
- **Use `errors.Is` and `errors.As`**, never string matching, to inspect errors.
- **Podtalk errors carry a code.** `internal/perr` defines `type Error struct { Code Code; Msg string; Hint string; Err error }` with these codes: `INVALID_INPUT`, `INVALID_CONFIG`, `OPERATION_BLOCKED`, `APPROVAL_DENIED`, `APPROVAL_UNAVAILABLE` (no one can approve, for example no TTY), `OPERATION_FAILED`, `CLUSTER_UNREACHABLE`, `DOCKER_UNREACHABLE`, `PROVIDER_ERROR`, `TIMEOUT` and `AUDIT_WRITE_FAILED`. `Hint` tells the user what to try next.
- **Do not panic** for expected failures. Panic only for programmer errors that make continuing unsafe, and never across a package boundary in production code.
- **Never swallow an error.** If you deliberately ignore one, assign it to `_` with a comment saying why.
- Never put secrets, tokens or full API responses in an error message.
- Map error codes to exit codes and HTTP status codes in one place each (see [CLI](#11-cli-and-tui) and [server](#12-local-server)).

## 7. Concurrency and context

- **Every function that does I/O takes `context.Context` as its first parameter**, named `ctx`, and passes it on. Never store a context in a struct.
- **Every external call has a deadline** from the context: Kubernetes and Docker calls use the configured `operationTimeout`, model calls their own timeout. The user can cancel with Ctrl+C or by closing the browser tab.
- **Start a goroutine only when you know how it stops.** Use `errgroup.WithContext` for parallel work that must all succeed, and stop goroutines through the context.
- **Share memory by communicating**, or protect it with a `sync.Mutex` kept next to the fields it guards. Document which fields a mutex protects.
- **Tests run with `-race`.** A data race is a bug even if the test passes.
- Do not use `time.Sleep` to wait for something; wait for a signal, a channel or a condition with a timeout.

## 8. Safety rules

These are not style preferences. A pull request that breaks one is not merged.

1. **No shell and no command strings.** Podtalk performs operations through `client-go` and the Docker Engine client only, inside `internal/runner`. `os/exec` is denied by `depguard` everywhere except the eval runner, which runs `verify.sh` without a shell.
2. **Classification is code.** Every operation a tool can produce is listed in `internal/safety/classify.go` by backend, verb, group, resource and allowed options. Anything not listed is `blocked`. Every entry has table tests, including at least one dangerous variant. Manifests also pass the content checks in the [safety model](safety-model.md#manifests).
3. **No approval bypass.** There is no flag, environment variable or config key that performs change operations without approval. Approvals are bound to a hash of the exact operations, and an edited step is approved again. In the terminal, when stdin is not a TTY, change operations are refused with exit code 3; in the web UI, approval comes only from the approval card. Never approve on the user's behalf, and never fake a TTY to get past the terminal rule.
4. **Untrusted text stays data.** Logs, events, resource fields, container output and model text never become instructions. Put them in tool results, never in the system prompt, and never let them choose an operation without the safety gate. Render them safely: no raw HTML or remote images in the web UI, and no terminal control characters in the terminal.
5. **Redact before anything leaves the core.** Secret values, tokens, passwords and API keys are removed before output reaches the model, the screen, the audit log or an error message. `internal/kube` drops Secret `data` before returning objects.
6. **Anonymize before the model** when anonymization is on: replace known names in all text sent to the model, and map tokens in tool inputs back to real names before validation.
7. **Context guard.** Change operations run only on contexts in `writableContexts`. Do not add a context to the default list.
8. **Pin the target.** `internal/kube` builds its client for one context and never reads the kubeconfig's current context again during a session. Tools set the namespace for namespaced resources. Docker changes run only on a local endpoint.
9. **Least privilege.** Read-only mode blocks every change in code; the `podtalk-readonly` ServiceAccount is an optional second layer. Never widen its roles in a feature pull request.
10. **Local only.** The server listens on `127.0.0.1` only, requires the session token, and checks `Host` and `Origin`.
11. **Project files only tighten.** `./podtalk.config.json` can make Podtalk stricter, never looser, and cannot choose the provider or the model. A project's `.env` is never read. Values from `~/.podtalk/.env` are never copied into the process environment.

## 9. Logging and the audit log

- Application logs use `log/slog` with a JSON handler on **stderr**, never stdout.
- Levels: `Error` (needs attention), `Warn` (degraded but working), `Info` (lifecycle), `Debug` (details, off by default; on with `--verbose`).
- Log with attributes, not sentences: `logger.Info("tool finished", "tool", "k8s_scale", "duration", d)`.
- Pass a `*slog.Logger` in; do not use the global logger in core packages.
- Never log Secret values, tokens, API keys, full prompts or full API responses at `Info` or above.
- The **audit log** is separate: a file for each month in `~/.podtalk`, such as `audit-2027-01.jsonl`, gets a start line before each operation (time, context, the parts of the operation, equivalent command, class, approval, approver) and a result line after it (result, duration, output size). If the start line cannot be written, the operation does not run. The file is opened with `0600` permissions and only appended to.

## 10. Testing

| Kind | Where | Rules |
| --- | --- | --- |
| Unit | `_test.go` next to the code | Pure functions, fast, no network, no cluster |
| Classifier and content checks | `internal/safety` | Table-driven; every allowed operation plus dangerous variants; 100% statement coverage |
| Kubernetes access | `internal/kube`, `internal/tools` | `k8s.io/client-go/kubernetes/fake` and the dynamic fake client; check the exact operations sent |
| Docker access | `internal/docker`, `internal/tools` | a fake that implements the small client interface Podtalk uses |
| Agent | `internal/agent` | a fake `Provider` that returns scripted tool calls; no real API keys |
| Server | `internal/server` | `net/http/httptest`; token, Host, Origin and approval-by-ID rules each have tests |
| Web UI | `web/` | Vitest and Testing Library; check roles and labels, not CSS classes |
| End to end | CI on a kind cluster | demo workloads, the real binary with a fake provider and a scripted approver |
| Evals | `cmd/podtalk-evals` | real models; run on demand, not in every CI run ([evals](evals.md)) |

- **Coverage:** at least 85% statements across `internal/`; `internal/safety`, `internal/approval`, `internal/runner`, `internal/anonymize` and `internal/agent/plan.go` at 100%. Coverage may not drop in a pull request.
- **Table-driven tests** with `t.Run(tc.name, ...)` and names written as sentences: `"blocks exec in any namespace"`.
- **Deterministic tests.** Inject the clock, random sources and ID generators. Use `testing/synctest` for code with timers instead of sleeping.
- Use `t.Helper()` in helpers, `t.TempDir()` for files, `t.Setenv()` for environment variables, and `t.Context()` for contexts.
- **Failure messages** say what was called, then what we got, then what we wanted: `t.Errorf("Classify(%v) = %q, want %q", op, got, want)`.
- Compare structs with `cmp.Diff(want, got)` and say which way the diff reads: `t.Errorf("Scan() mismatch (-want +got):\n%s", diff)`.
- **Golden files** (`testdata/*.golden`, updated with `go test ./... -update`) only for stable, reviewed output such as terminal rendering.
- A bug fix starts with a failing test that reproduces the bug.

### Decide the behavior first

Tests written after the code tend to repeat what the code does, mistakes included. So first decide what must happen, in words that a reviewer can check without reading Go.

For every step marked 🔒 in the [build plan](build-plan.md):

1. **Write a behavior sheet.** `BEHAVIOR.md` sits next to the code and says in plain English what the code is for, what must happen, what must never happen, what is not its job, and which questions are open. Give every rule a short ID, such as `N4`. Keep it to a page or two. [The sheet for `op`](../internal/op/BEHAVIOR.md) is a good example.
2. **Have it reviewed.** The maintainer approves the sheet and answers its open questions before any code is written.
3. **Write the tests from the sheet.** Someone who has not seen the code writes them. For coding agents, that is a separate agent in a folder with only the sheet, the types it needs and a stand-in for the function. Each test name starts with the ID of its rule.
4. **Run the tests before the code exists.** They must fail. A test that passes without the code proves nothing, unless "nothing happens" is the right answer.
5. **Write the code.** Never change a test to make it pass. If a test looks wrong, go back to the sheet and settle it there.
6. **Break a copy of the code on purpose**, one small mistake at a time. If the tests miss one, a test or a rule is missing.

Ask these questions for every sheet. What if a value is:

- empty, or missing?
- unknown?
- very large, or very long?
- written in an odd way?
- repeated, or in another order?
- combined with another special case?
- used by something that fails halfway?
- chosen by someone who wants to trick us?

**Do not invent rules.** When the sheet does not decide a case, add it to the sheet as an open question with a suggested answer, and ask. When a behavior changes later, change the sheet first, then the test, then the code, all in the same pull request.

Other code needs no sheet. Write a few lines in the pull request about what must happen and what must not, go through the same questions, and write the tests before the code.

## 11. CLI and TUI

The CLI follows the [Command Line Interface Guidelines](https://clig.dev/):

- **stdout is for data, stderr for everything else** (progress, spinners, logs, prompts).
- `--json` prints one JSON document to stdout and nothing else there. The JSON shape is versioned and documented.
- Colours only on a TTY, and never when `NO_COLOR` is set ([no-color.org](https://www.no-color.org)) or `--no-color` is passed.
- Lines fit in 100 columns.
- Interactive prompts only on a TTY. Without one, read operations still run and change operations are refused.
- Every Cobra command has a `Short`, a `Long` and an `Example`. Error messages say what went wrong and what to try next (the error's `Hint`).
- Strip ANSI, OSC and other control characters from untrusted text before printing it (`render.Safe`).
- The interactive mode is a Bubble Tea v2 program with Lip Gloss styles and Bubbles components. One-shot commands print with `internal/render`. The look follows the [UI guidelines](ui-guidelines.md).

| Exit code | Meaning | Error codes |
| --- | --- | --- |
| 0 | success | none |
| 1 | `podtalk scan` found a critical problem, or an operation failed | `OPERATION_FAILED` |
| 2 | invalid usage or configuration | `INVALID_INPUT`, `INVALID_CONFIG` |
| 3 | an operation was blocked, or approval was denied or not possible | `OPERATION_BLOCKED`, `APPROVAL_DENIED`, `APPROVAL_UNAVAILABLE` |
| 4 | the cluster or Docker engine was unreachable | `CLUSTER_UNREACHABLE`, `DOCKER_UNREACHABLE` |
| 5 | the model provider failed (bad key, rate limit, network) | `PROVIDER_ERROR` |
| 6 | an operation or model call timed out | `TIMEOUT` |
| 7 | the audit log could not be written | `AUDIT_WRITE_FAILED` |
| 130 | stopped with Ctrl+C | none |

## 12. Local server

- Use the standard library: `net/http` with the Go 1.22+ routing patterns (`mux.HandleFunc("POST /api/chat", ...)`). No web framework.
- Listen on `127.0.0.1` only. Set `ReadHeaderTimeout`, `ReadTimeout`, `IdleTimeout` and a maximum request body size on every server and handler.
- Middleware, in order: Host check, Origin check, session token check (API routes only), security headers (CSP, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`).
- Decode request bodies with `DisallowUnknownFields` and validate them before use.
- Keep pending approvals in `internal/approval`, keyed by a random ID and a hash of the operations. Accept only the ID and a decision from the client.
- Stream chat with server-sent events and flush after each event. Stop work when the request context is cancelled.
- Map error codes to HTTP status: `INVALID_INPUT` 400, missing or wrong token 401, `OPERATION_BLOCKED`, `APPROVAL_DENIED` and `APPROVAL_UNAVAILABLE` 403, `CLUSTER_UNREACHABLE` and `DOCKER_UNREACHABLE` 503, `PROVIDER_ERROR` 502, `TIMEOUT` 504, `INVALID_CONFIG` and `AUDIT_WRITE_FAILED` 500. A failed operation (`OPERATION_FAILED`) is reported inside the chat stream, not as an HTTP error.

## 13. Web UI

- React with TypeScript in strict mode (`strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `verbatimModuleSyntax`), built with Vite into `web/dist`, which `web/embed.go` embeds into the binary.
- Stay on TypeScript 6.0 until `typescript-eslint` supports TypeScript 7, then upgrade in one pull request.
- ESLint flat config with `typescript-eslint` `strictTypeChecked`; Prettier with `printWidth` 100 and single quotes; Vitest and Testing Library for tests.
- No `any`. Validate every JSON response from the server before use (small hand-written type guards or Zod).
- The session token comes from the URL fragment once, is removed from the address bar with `history.replaceState`, kept in memory, and sent in the `Authorization` header. Never store it in `localStorage` or cookies.
- Chat streaming reads server-sent events with `fetch` and a stream reader (EventSource cannot send headers).
- Render model text with `react-markdown` without raw HTML, and replace images with their alt text. Show logs and outputs as plain text.
- Accessibility is required: real `<button>`, `<a>`, `<label>` and table markup; every icon button has `aria-label`; text contrast at least 4.5:1; status shown with a word, not only a colour; everything works with the keyboard; touch targets at least 44 px. The layout works at phone width.

## 14. Dependencies

- Add a dependency only when writing the code yourself would be clearly worse. Say why in the pull request. The standard library comes first.
- Licenses must be compatible with MIT: MIT, BSD, Apache-2.0, ISC or similar permissive licenses. No GPL or AGPL dependencies.
- `go.mod`, `go.sum` and `web/pnpm-lock.yaml` are committed. Run `go mod tidy` before committing. Dependabot opens weekly update pull requests for Go modules, the web UI and GitHub Actions.
- CI runs `govulncheck ./...` and `pnpm audit --prod` in `web/`, and fails on known vulnerabilities in code we call or high and critical advisories.
- Pin tool versions in one place each: Go in `go.mod`, Node in `.nvmrc`, pnpm in `web/package.json` (`packageManager`), `golangci-lint` and GoReleaser in the CI workflow.

## 15. Documentation and comments

- Comments explain **why**, not what. Delete commented-out code.
- Every exported identifier has a doc comment that starts with its name: `// Classify returns the class of op.` Every package has a package comment in `doc.go`.
- Update the docs in the same pull request as the behavior change.
- Write docs in plain English: short sentences, active voice, examples over theory.
- Record significant design decisions in `docs/decisions/` using the [template](decisions/0000-template.md).
- `TODO` comments include an issue link: `// TODO(#42): support StatefulSets`.

## 16. Git and pull requests

- Branch from `main`; name branches `type/short-description`.
- [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) for every commit; squash-merge so `main` reads as one commit per change.
- Keep pull requests focused and, as a guide, under about 400 changed lines.
- `main` is protected: required checks (lint, tests with `-race`, `govulncheck`, web lint and tests, build) must pass and force-push is off. Once the project has two or more maintainers, every pull request also needs an approving review from a maintainer other than its author, and `.github/CODEOWNERS` requires a code owner's review for the safety paths. While there is one maintainer, that maintainer completes the pull request's safety checklist before merging.
- Never commit `.env`, keys, kubeconfig files, real cluster names or real logs.

## 17. Performance

- Stream model replies and long logs; do not wait for everything before showing anything.
- Ask Kubernetes for only what you need: label and field selectors, `TailLines` and `LimitBytes` for logs, `Limit` and `Continue` for large lists.
- Reuse clients for the whole session; do not build a new `client-go` or Docker client per call.
- Cap output (`maxOutputBytes`) before it reaches the model, and say in the reply when output was cut.
- Measure before optimizing (`go test -bench`, `pprof`) and include numbers in the pull request.
