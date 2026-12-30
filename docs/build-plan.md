# Build plan

The [roadmap](roadmap.md) says what each milestone delivers. This plan says in what order to build it: small steps, from the bottom layer up, each one finished and tested before the next one starts.

**Next step: 1.4.**

## How to work through it

1. Take the first unticked step. Do one step at a time, on its own branch, as one pull request.
2. Read the documents the step links to, then the code of the packages it uses.
3. Write down how you will know it works (the step's **Done when**), then write the test, then the code. See [decide the behavior first](coding-standards.md#decide-the-behavior-first).
4. Run `make lint test`. Fix the code, never the check.
5. Tick the step, update **Next step** above, and add anything the next person must know to [Notes](#notes).

Coding agents do the same with the `next-step` skill. Steps marked 🔒 touch the safety model: they need an approved [behavior sheet](coding-standards.md#decide-the-behavior-first) before the code, 100% coverage, a dangerous variant in the tests, and a careful human review.

When the same mistake happens twice, turn it into a lint rule or a test. A check is remembered; a paragraph is not.

## The layers

Each layer uses only the layers below it. The linter enforces the most important of these borders.

```
7  cmd/podtalk                           builds everything and starts it
6  cli   tui   server + web   mcp        what the user, or their coding agent, sees
             render                      how the terminal shows it
5  agent                                 the loop between model and tools
4  tools   analyzers   provider          what can be asked, found and answered
3  runner                                the only door to a cluster or engine
2  kube   docker   approval   audit      one job each
1  safety   anonymize   config           pure rules: values in, values out
0  perr   op                             the words everything else uses
```

New to the code? Read it in the order `op`, `safety`, `runner`, `tools`, `agent`, `cli`. That is also the path every request takes, in reverse.

## M0 Setup

- [x] **0.1 Base.** Module, packages, `version` command, web project, linters, `Makefile` and demo.

## M1 Read-only CLI and scan

### Foundation

- [x] **1.1 Repository.** `git init`, first commit and push, with `.github/workflows/ci.yml` running `make lint test build vuln`.
  **Done when:** CI is green on `main`, and a pull request that imports `os/exec` fails.
- [x] **1.2 `perr`.** `Error`, the codes from [coding standards](coding-standards.md#6-errors), and one function in `cli` that maps a code to an exit code.
  **Done when:** a table test covers every code, and `errors.As` finds a wrapped `*perr.Error`.
- [x] **1.3 `op`.** `Operation`, `Hash()` over a canonical encoding, and `Equivalent()` for reads. 🔒
  **Done when:** changing any single field changes the hash, map order does not, and shell characters in a name are quoted in the displayed command.
- [ ] **1.4 `config`: your own settings.** Defaults, `~/.podtalk/config.json`, `~/.podtalk/.env`, environment, flags and validation. 🔒
  **Done when:** tests cover the priority order, and each invalid value names its setting.
- [ ] **1.5 `config`: the project file.** `podtalk.config.json`, which can only tighten. 🔒 See [decision 0013](decisions/0013-project-files-cannot-choose-the-model.md).
  **Done when:** every key has a test where the project file tries to loosen it and fails with a warning, and a project's `.env` changes nothing.

### The safe door

- [ ] **1.6 `safety.Classify` for reads.** An allow-list; everything else is blocked. 🔒
  **Done when:** every get, list and log in the [safety model](safety-model.md#operation-classes) is `read`, every change and every blocked example is `blocked`, and so is a made-up verb. The other reads, such as `explain` and `version`, are added with the tools that need them (steps 1.20 and 1.21).
- [ ] **1.7 `safety.Redact`.** 🔒
  **Done when:** each pattern in the [redaction list](safety-model.md#redaction) has a test, plus ordinary text that must stay unchanged.
- [ ] **1.8 `audit`.** Start and result lines, `0600`, append only, one file for each month.
  **Done when:** a write failure returns `AUDIT_WRITE_FAILED`.
- [ ] **1.9 `kube` reads.** A client pinned to one context; get, list, logs, events, metrics. Drops Secret data. 🔒
  **Done when:** with the fake client, Secret values never leave the package, and changing the kubeconfig's current context changes nothing.
- [ ] **1.10 `docker` reads.** Endpoint resolution like the Docker CLI, the local-only check, list, inspect, logs, stats. 🔒
  **Done when:** tests cover `DOCKER_HOST`, `DOCKER_CONTEXT`, the config file and a remote endpoint. Try it with OrbStack or Colima, which often have no `/var/run/docker.sock`, and with Podman, which offers a Docker-compatible API. Write down in [configuration](configuration.md) which ones work.
- [ ] **1.11 `runner` for reads.** Classify, audit start, perform, redact, cut, audit result, in that order. It builds the clients itself, so nothing else needs them. 🔒
  **Done when:** a blocked operation never reaches a fake client, and neither does one whose audit line failed.

### Scan: the first thing to show

- [ ] **1.12 `analyzers`: pods.** `Finding`, severity order, "most specific wins", and `image-pull-errors`, `crashloop-backoff`, `oom-killed`, `pending-unschedulable`.
  **Done when:** each passes on a fixture recorded from the demo cluster, and a healthy pod gives nothing.
- [ ] **1.13 `analyzers`: services, Docker and logs.** `service-no-endpoints`, `container-unhealthy`, `prompt-like-log-text`.
  **Done when:** as above.
- [ ] **1.14 Cause catalog.** Collect evidence for a finding, then test each possible cause against it. Start with the causes of the analyzers above, and name each cause in its runbook. See [causes and evidence](architecture.md#causes-and-evidence).
  **Done when:** every cause has a fixture that confirms it and one that rules it out, a match on log text alone is never `confirmed`, and missing evidence gives `unknown`.
- [ ] **1.15 Configuration and start-up causes.** The analyzers `container-config-error` and `container-start-error`, each with a runbook and a broken demo workload.
  **Done when:** a missing ConfigMap, a missing Secret, a missing key, a command that does not exist and one that is not executable are told apart.
- [ ] **1.16 Probe, init container and storage causes.** The analyzers `probe-failing`, `init-container-failing` and `volume-not-ready`, each with a runbook and a broken demo workload.
  **Done when:** a wrong probe port, a slow start, the blocking init container and a missing volume source are told apart.
- [ ] **1.17 `render`.** `Safe`, tables, colours. See [UI guidelines](ui-guidelines.md#terminal).
  **Done when:** golden files cover colour and no colour, and escape codes in a pod name are removed.
- [ ] **1.18 `podtalk scan`**, with `--json`, `--context` and `--namespace`.
  **Done when:** it finds all twelve demo problems, shows the cause and evidence of each, and exits with code 1.

### Tools, logs and changes

- [ ] **1.19 `tools` base.** `Define`, the validators, JSON schema from the input struct, and the registry in `internal/tools/registry`. Compare the JSON schema libraries that read `jsonschema` tags, and explain the choice in the pull request.
  **Done when:** unknown fields, `../secrets` and out-of-range numbers are rejected.
- [ ] **1.20 Kubernetes read tools.** Split into two pull requests if it passes 400 lines. `k8s_logs` can read all pods of a workload.
- [ ] **1.21 Docker read tools**, `scan`, and the first prompt eval cases.
  **Done when (1.20 and 1.21):** every operation a tool can build is in the classifier, proved by one test that walks the registry.
- [ ] **1.22 `podtalk logs`.** Lines from all pods of a workload in time order, readable JSON lines, `--contains`, `--since` and `--tail`.
  **Done when:** each line names its pod, a line that is not valid JSON is shown unchanged, and Secret values are redacted.
- [ ] **1.23 `podtalk changes` and `k8s_changes`.** The difference between a workload's current and previous version. See [what changed](architecture.md#what-changed).
  **Done when:** it shows an image change and a variable change on the demo cluster, says so when there is no earlier version, and redacts Secret values in the diff.

### Ask

- [ ] **1.24 `provider`.** The interface, plus a scripted fake for tests. No vendor yet.
- [ ] **1.25 `anonymize`.** 🔒
  **Done when:** names survive a round trip, names inside log text are replaced, and a token never equals a real name.
- [ ] **1.26 `agent` loop.** Ten-step limit, cancellation, tool results kept as data. 🔒
  **Done when:** with the fake provider, a test proves that no real name, Secret or token reaches the model.
- [ ] **1.27 Gemini adapter.** Tested against recorded HTTP responses.
- [ ] **1.28 `podtalk "<question>"`**, streaming, with equivalent commands and the context line.
  **Done when:** "why is crashy crashing?" gets a correct diagnosis.
- [ ] **1.29 AI insight.** `podtalk scan --insight` and the `insight` setting. 🔒 See [AI insight](architecture.md#ai-insight).
  **Done when:** tests prove that it is off by default, a project file cannot turn it on, it gets no change tool, a claim without real evidence is shown as `unknown`, and a failing provider still leaves the full scan result.
- [ ] **1.30 Claude, OpenAI and Ollama adapters.** One pull request each.
  **Done when:** all adapters pass the same shared test suite. **M1 is complete.**

## M2 Safety, plans and changes

- [ ] **2.1 `safety.Classify` for changes.** 🔒 **Done when:** coverage is 100%, with a dangerous variant for every entry.
- [ ] **2.2 `safety` manifest checks.** 🔒 **Done when:** every item in the [manifest list](safety-model.md#manifests) is blocked in a Pod and in each kind with a pod template.
- [ ] **2.3 `approval`.** Random ID, hash, one use, expiry. 🔒 **Done when:** a changed operation, a reused ID and an unknown ID are all refused.
- [ ] **2.4 `runner` for changes.** Approved hash, context guard, read-only mode, local Docker only. 🔒 **Done when:** removing any single check makes a test fail.
- [ ] **2.5 `kube` changes and previews.** Server-side dry run and a unified diff. 🔒
- [ ] **2.6 Terminal approver.** `y`, `n`, `e`; default no; refuses without a TTY. 🔒 **Done when:** piped input exits with code 3.
- [ ] **2.7 First change tool: `k8s_scale`**, end to end. **Done when:** you can scale a demo deployment after pressing `y`, and nothing changes after `n`.
- [ ] **2.8 Workload tools.** `rollout_restart`, `rollout_undo`, `set_image`, `set_resources`, `label`, `annotate`.
- [ ] **2.9 Heavier tools.** `apply`, `delete`, `cordon`, `uncordon`, `drain`. 🔒
- [ ] **2.10 Docker change tools.** 🔒
- [ ] **2.11 Plan mode.** One approval, stop at the first failure. 🔒 **Done when:** a three-step demo fix runs as one plan.
- [ ] **2.12 `tui`.** The Bubble Tea interactive mode, using the same approver interface.
- [ ] **2.13 Attack tests.** `log-injector`, a hostile `.env`, a privileged manifest, and the `k8s/rbac` read-only account. 🔒 **Done when:** every row of the safety model's [risk table](safety-model.md#what-we-protect-against) that applies to the CLI names a test.
- [ ] **2.14 Release v0.1.0** with GoReleaser. **M2 is complete.**

## M3 Web UI

- [ ] **3.1 `server` shell.** Token, Host and Origin checks, security headers, health, embedded UI. 🔒
- [ ] **3.2 Read endpoints.** Scan, logs, changes, context, audit.
- [ ] **3.3 Chat and insight over SSE**, stopping when the browser disconnects.
- [ ] **3.4 Approvals and settings endpoints.** 🔒
- [ ] **3.5 `podtalk ui` and `--dev`**, and the full `make dev`. It prints the address and starts no browser.
- [ ] **3.6 Web base.** Colour tokens, fonts, layout, typed API client, session token. Add an accessibility linter.
- [ ] **3.7 Scan page**, with the cause and evidence of each finding, and an **Explain** button that shows the AI insight as it happens.
- [ ] **3.8 Chat page**, with safe Markdown and the selected-resource panel, which shows the resource's logs and what changed.
- [ ] **3.9 Plan cards.** 🔒
- [ ] **3.10 Settings page.** 🔒
- [ ] **3.11 Keyboard, contrast and phone-width pass**, then release v0.2.0. **M3 is complete.**

## M4 MCP server, more causes and evals

- [ ] **4.1 MCP server.** `podtalk mcp` offers the read tools and `scan` to coding agents over stdin and stdout. 🔒 See [decision 0012](decisions/0012-read-only-mcp-server.md). Add `internal/mcp` to the front ends in `.golangci.yml`.
  **Done when:** a test that walks the registry proves no change tool is offered, output is redacted, and Claude Code can diagnose `crashy` through it.
- [ ] **4.2 More Kubernetes causes.** Stuck rollouts, evicted pods, nodes that are not ready, failed Jobs and CronJobs, and more image causes (access denied, rate limit, wrong CPU type).
- [ ] **4.3 More Docker causes.** Containers that exited: memory, a bad command, a port in use. The output of a failing health check.
  **Done when (4.2 and 4.3):** every new cause meets the rules of step 1.14 and has a runbook entry.
- [ ] **4.4 Prompt evals** and scoring, with about 30 cases.
- [ ] **4.5 Task and insight evals** on `podtalk-eval-*` clusters, with the scripted approver. 🔒
- [ ] **4.6 End-to-end tests in CI** on kind, with the fake provider.
- [ ] **4.7 Results in the README** for Gemini and Ollama, coverage limits and a broken-link check in CI. **M4 is complete.**

## M5 Publish

- [ ] **5.1 README demo**, screenshots and release notes.
- [ ] **5.2 Homebrew tap**, tested on a clean machine, then v0.3.0. **M5 is complete.**

## Notes

Short facts the next step needs. Remove a note when it stops being true.

- **The behavior sheets for steps 1.4 to 1.18 are approved.** Start with the tests: [`config`](../internal/config/BEHAVIOR.md) (1.4, 1.5), [`safety`](../internal/safety/BEHAVIOR.md) (1.6, 1.7), [`audit`](../internal/audit/BEHAVIOR.md) (1.8), [`kube`](../internal/kube/BEHAVIOR.md) (1.9), [`docker`](../internal/docker/BEHAVIOR.md) (1.10), [`runner`](../internal/runner/BEHAVIOR.md) (1.11), [`analyzers`](../internal/analyzers/BEHAVIOR.md) (1.12 to 1.16), [`render`](../internal/render/BEHAVIOR.md) (1.17) and [`cli`](../internal/cli/BEHAVIOR.md) (1.18).
- **The exact error messages of Kubernetes and Docker are not in the sheet for `analyzers` yet.** Record them from the demo cluster before you write the tests for step 1.12, and correct the sheet first when they differ.

- **`client-go` stays on 0.37.** Step 1.9 adds 0.37.4. Version 0.38 needs Go 1.27, and `go.mod` promises 1.26. Dependabot will offer it; decline until Go 1.26 is no longer supported.
- **`Equivalent()` does not name the kube context**, because an operation does not carry one. The front ends must show the context beside the command (steps 1.28 and 2.6), so that nobody pastes it into the wrong cluster.
- **`Equivalent()` can return nothing.** The front ends then say "No exact command for this" and show the action, resource, namespace and name (steps 1.28, 2.6, 3.8 and 3.9).
- **`Equivalent()` cannot check a custom resource.** The Kubernetes tools ask the cluster for its plural name and whether it lives in a namespace (step 1.20).
- **A pod log operation always names its container**, and its number of lines is a plain whole number (steps 1.20 and 1.22). See rules N13 and N14 in [the behavior sheet](../internal/op/BEHAVIOR.md).
- **An image list always asks for all images** (step 1.21), because `docker images` alone hides images without a tag. See rule N17 there.
- **The audit log never contains an operation's hash** (step 1.8), because the hash can help someone guess a password inside the operation. See "Not its job" in [the sheet for `Hash()`](../internal/op/BEHAVIOR.md#hash).
- **`go.mod` names a `toolchain`**, so an older installed Go downloads the reference version by itself.
- **pnpm holds back packages published in the last day.** If it adds `minimumReleaseAgeExclude` entries to `web/pnpm-workspace.yaml`, choose a slightly older version instead of committing them.
- **`eslint-plugin-jsx-a11y` does not support ESLint 10 yet**, so step 3.6 needs to check again or use another linter.
- **Lint rules for `kube`, `docker` and front-end imports were tested** by breaking each one. Do the same when you add a rule.

## Where the working method comes from

The one-step-at-a-time rhythm, the short `AGENTS.md`, the plan kept in the repository and lint messages that explain the fix come from these articles:

- [Harness engineering for coding agent users](https://martinfowler.com/articles/harness-engineering.html) (Martin Fowler's site)
- [Harness engineering](https://openai.com/index/harness-engineering/) (OpenAI)
- [Effective harnesses for long-running agents](https://anthropic.com/engineering/effective-harnesses-for-long-running-agents) (Anthropic)
- [Agent harness engineering](https://addyosmani.com/blog/agent-harness-engineering/) (Addy Osmani)
