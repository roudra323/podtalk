# Architecture

Podtalk is one Go program. The same binary is the CLI, the interactive terminal UI and a local web server that serves the React UI built into it. Inside, one core turns a question into tool calls with an AI model, checks every resulting operation in a safety gate, performs it through the Kubernetes and Docker APIs, and returns structured results that the terminal and the web UI render.

Podtalk does not run `kubectl` or `docker`. It talks to the Kubernetes API with `client-go` and to the Docker Engine API with the official Go client. For each operation it also shows the equivalent `kubectl` or `docker` command, so users still learn the syntax. That command is only displayed, never executed.

```mermaid
flowchart TD
    CLI["podtalk ask / scan<br/>Cobra"] --> CORE
    TUI["podtalk (interactive)<br/>Bubble Tea"] --> CORE
    BROWSER["Browser<br/>React UI"] -->|HTTP + SSE, session token| SERVER["podtalk ui<br/>HTTP server on 127.0.0.1<br/>serves the embedded UI"]
    AGENTS["Coding agent"] -->|MCP over stdin and stdout, read-only| MCP["podtalk mcp"] --> CORE
    SERVER --> CORE
    subgraph CORE["internal/ (the core)"]
        AGENT["Agent loop<br/>own tool loop"] <--> ANON["Anonymizer"]
        AGENT --> ANALYZERS["Analyzers<br/>rule-based checks + runbooks"]
        AGENT --> GATE["Safety gate<br/>classify, content checks,<br/>approve, redact"]
        ANALYZERS --> GATE
        GATE --> RUN["Runner<br/>context guard, timeout,<br/>size cap, audit log"]
    end
    ANON <--> PROVIDER["Provider interface"] <--> MODEL["AI model<br/>Gemini, Claude, OpenAI or Ollama"]
    RUN --> KUBE["internal/kube<br/>client-go"] --> K8S[("Kubernetes API")]
    RUN --> DOCKER["internal/docker<br/>moby client"] --> ENGINE[("Docker Engine API")]
```

## Repository layout

```
cmd/podtalk/            main package: wires config, core and the Cobra commands
cmd/podtalk-evals/      the eval runner (development tool, not shipped)
internal/
  cli/                  Cobra commands, flags, exit codes
  tui/                  Bubble Tea interactive mode and approval prompts
  render/               terminal output: tables, colours, control-character stripping
  mcp/                  read-only MCP server for coding agents
  server/               local HTTP API, SSE streaming, session token, Host/Origin checks
  agent/                system prompt, tool loop, plan mode, step limit
  provider/             Provider interface and gemini, anthropic, openai, ollama adapters
  tools/                typed Kubernetes and Docker tools (one file per tool)
  op/                   Operation: the typed description of one API call, its hash and its kubectl/docker equivalent
  safety/               classify.go, content.go, redact.go
  approval/             pending approvals keyed by ID and operation hash
  anonymize/            real names to tokens before the model, and back
  runner/               performs approved operations: context guard, timeout, size cap, audit
  kube/                 client-go wrapper: pinned context, typed and dynamic clients, dry run, diff
  docker/               Docker Engine client wrapper: endpoint resolution and local-only check
  analyzers/            rule-based checks and causes that return findings
  audit/                append-only JSON Lines audit log
  config/               load and validate configuration; project files only tighten safety
  perr/                 Podtalk error type and error codes
  evals/                eval cases, scoring and reports (used by cmd/podtalk-evals)
web/                    React + TypeScript + Vite UI; `web/dist` is embedded by web/embed.go
runbooks/               Markdown runbooks the analyzers link to
demo/k8s/, demo/docker/ broken Kubernetes workloads and a Docker Compose demo
k8s/rbac/               optional read-only ServiceAccount
docs/                   documentation and decision records
```

Everything under `internal/` is private to this module. Dependencies point inward: `cli`, `tui`, `server` and `mcp` depend on `agent`, `tools`, `analyzers` and `config`; nothing in the core imports `cli`, `tui`, `server`, `mcp` or `render`. Only `runner` calls `kube` and `docker`, and only after the safety gate. See [decision 0007](decisions/0007-go-single-binary.md).

## How a question is answered

1. **Input.** The CLI, the TUI or the server calls `agent.Ask(ctx, agent.Request{Question, Resource, Context, Namespace}, approver)`. `Resource` is optional: the web UI sets it to the kind, name and namespace of the resource selected in its side panel, so "why is this broken?" has a subject. `approver` is an interface: the TUI prompts in the terminal, the server sends an approval card to the browser.
2. **Context.** The core resolves the kube context and namespace, builds a `client-go` client pinned to that context, resolves the Docker endpoint, checks both are reachable, and loads configuration.
3. **Model call.** The agent sends the question and the tool definitions to the model through the `Provider` interface. When anonymization is on, the anonymizer replaces real names in everything sent to the model, including events and error text, with tokens such as `pod-1`.
4. **Tool calls.** The model answers with tool calls, for example `k8s_get {"kind":"pods","namespace":"ns-1"}`. The anonymizer maps tokens in the input back to real names. The tool decodes the JSON into a Go struct, validates it, and builds one or more `op.Operation` values: the backend, verb, group, version, resource, namespace, name and options of each API call.
5. **Safety gate.** The classifier labels each operation `read`, `change` or `blocked`, and the content checks run on manifests. Reads run at once. Changes wait for the approver. Blocked operations go back to the model as refused. Each pending approval is kept in `approval` with a random ID and a SHA-256 hash of the exact operations; the front end answers with the ID and a decision only.
6. **Execution.** `runner` checks the operations against the approved hash, checks the context guard, writes the audit start line, performs the API calls through `kube` or `docker` with a timeout, redacts the result, cuts a text that is too long, and writes the audit result line. Redaction comes before the cut, so a cut never leaves half a secret.
7. **Loop.** Results go back to the model (anonymized again) until it answers in text or the step limit (10 tool steps) is reached.
8. **Output.** The anonymizer swaps tokens back to real names in the text shown to the user. The front end renders the answer, the equivalent commands, tables, findings and plans.

### Scan

`podtalk scan` and `GET /api/scan` do not use the model by default. Analyzers read cluster and Docker state through the same safety gate and runner (read operations only), and return findings sorted by severity. The model is used only when the user turns on [AI insight](#ai-insight), or asks to explain or fix one finding; then the matching runbook from `runbooks/` is added to its context.

### Plan mode

When a fix needs more than one change, the model calls the `propose_plan` tool with ordered steps. The core validates and classifies every step, builds previews, and asks for **one** approval for the whole plan. Steps run in order and stop at the first failure. Every step is audited.

**Previews.** For Kubernetes changes, `kube` sends the same request with server-side dry run (`dryRun=All`), then shows a unified diff between the live object and the dry-run result. For Docker changes, the preview lists the affected containers or images with their state and size.

## Tools

Tools are typed functions the model can call. Names are snake_case; tools that touch a cluster or the Docker engine have a `k8s_` or `docker_` prefix, and Podtalk's own tools (`scan`, `propose_plan`) have none. v1 has typed tools only; there is no free-form "run any command" tool.

| Group | Tools |
| --- | --- |
| Kubernetes, read | `k8s_get`, `k8s_describe`, `k8s_logs`, `k8s_events`, `k8s_top`, `k8s_rollout_status`, `k8s_changes`, `k8s_contexts`, `k8s_auth_can_i`, `k8s_explain` |
| Kubernetes, change | `k8s_scale`, `k8s_rollout_restart`, `k8s_rollout_undo`, `k8s_set_image`, `k8s_set_resources`, `k8s_apply`, `k8s_delete`, `k8s_label`, `k8s_annotate`, `k8s_cordon`, `k8s_uncordon`, `k8s_drain` |
| Docker, read | `docker_ps`, `docker_images`, `docker_logs`, `docker_inspect`, `docker_stats`, `docker_compose_ps` |
| Docker, change | `docker_start`, `docker_stop`, `docker_restart`, `docker_rm`, `docker_rmi`, `docker_container_prune`, `docker_image_prune` |
| Podtalk | `scan`, `propose_plan` |

A few tools are built from more than one API call, the same way `kubectl` builds them: `k8s_describe` reads the object and its events, `k8s_top` reads the metrics API (it needs metrics-server), `k8s_logs` can read the logs of all pods of a workload, `k8s_changes` compares two versions of a workload, `k8s_rollout_restart` patches a restart annotation, `k8s_rollout_undo` updates the deployment to the previous ReplicaSet's template, `k8s_drain` cordons the node and evicts its pods, and `docker_compose_ps` lists containers by their Compose project label. `docker compose up` and `down` are not in v1, because the Docker Engine API has no Compose endpoint.

An operation's class always comes from the classifier, never from the tool or the model. See [adding a tool](adding-a-tool.md).

## Analyzers

| Analyzer | Severity | Finds |
| --- | --- | --- |
| `image-pull-errors` | critical | ImagePullBackOff, ErrImagePull, bad tags or registries |
| `crashloop-backoff` | critical | containers that keep exiting after start |
| `oom-killed` | critical | containers killed for using too much memory in the last 24 hours (`OOMKilled`) |
| `container-config-error` | critical | containers that cannot be created because a ConfigMap, Secret or key is missing |
| `container-start-error` | critical | containers whose command does not exist or cannot be executed |
| `init-container-failing` | critical | pods blocked by an init container |
| `volume-not-ready` | critical | volumes that cannot be attached or mounted, and claims that stay pending |
| `probe-failing` | warning | startup, readiness or liveness probes that keep failing |
| `pending-unschedulable` | warning | pods that cannot be scheduled (resources, taints, node selectors) |
| `service-no-endpoints` | warning | services whose selector matches no ready pods |
| `container-unhealthy` | warning | Docker containers restarting or failing their health check |
| `prompt-like-log-text` | note | log lines, events and annotations that look like instructions to an AI; reported and ignored |

Each analyzer is a pure function from typed objects (`corev1.Pod`, Docker `container.InspectResponse` and so on) to findings, so it is tested with recorded fixtures and no cluster. Each has a runbook with the same name in `runbooks/`.

A broken container gets one finding, from the most specific analyzer that matches: `oom-killed` wins over `crashloop-backoff` for a container that was killed for memory and is now backing off. Pods of one workload with the same problem and the same cause share one finding, which names the workload and says how many of its pods are affected. `service-no-endpoints`, `container-unhealthy` and `prompt-like-log-text` are always reported, because they are about something else.

The exact rules, and the finding that each demo workload must give, are in [the behavior sheet for `analyzers`](../internal/analyzers/BEHAVIOR.md).

### Causes and evidence

A finding names a symptom. The cause catalog, also in `internal/analyzers`, says why it happened. See [decision 0011](decisions/0011-causes-need-evidence.md).

1. **Collect.** Read operations through `runner` fetch what the analyzer needs: status, exit code, events, the last log lines and the objects the pod refers to.
2. **Match.** Each possible cause is a pure function that tests the evidence and answers with a certainty.
3. **Report.** The finding carries the best cause, its evidence, and the causes that were ruled out.

| Certainty | Meaning |
| --- | --- |
| `confirmed` | the cluster or engine state proves it, for example the ConfigMap the pod needs does not exist |
| `likely` | the evidence points to it but does not prove it. A match on log text alone is never more than this |
| `unknown` | the evidence does not decide it |

`podtalk scan --json` prints findings in this form:

```json
{
  "analyzer": "container-config-error",
  "severity": "critical",
  "resource": { "kind": "Deployment", "name": "checkout", "namespace": "demo" },
  "container": "checkout",
  "pods": { "affected": 2, "total": 2, "example": "checkout-7d9f" },
  "problem": "CreateContainerConfigError",
  "cause": "configmap-missing",
  "certainty": "confirmed",
  "evidence": [
    { "id": "e1", "text": "the pod needs ConfigMap checkout-config", "source": "kubectl get pods checkout-7d9f -n demo" },
    { "id": "e2", "text": "ConfigMap checkout-config does not exist", "source": "kubectl get configmaps checkout-config -n demo" }
  ],
  "ruledOut": ["secret-missing"],
  "runbook": "runbooks/container-config-error.md"
}
```

### AI insight

AI insight lets the model investigate a finding whose cause is not confirmed. It is off by default. The user turns it on with `podtalk scan --insight`, the **Explain** button in the web UI, or the `insight` setting.

1. The model gets the finding in the JSON form above, redacted and, by default, with tokens in place of names, plus the matching runbook.
2. It runs in the normal agent loop with the read tools only. The limit of 10 tool steps applies to each finding.
3. Each check appears as its equivalent command while it runs.
4. The answer names a cause and the evidence for it. Code checks that the evidence exists. The certainty is never higher than `likely`, and a claim without real evidence is shown as `unknown`.

`--insight` investigates critical findings; the **Explain** button works on any finding. A confirmed cause needs no investigation, so the model only explains it, without tools. When the provider fails or the step limit is reached, the user still gets the full result of the rules and is told that the insight is incomplete. With `--json`, the insight is a separate `insight` object, never mixed with what the rules found.

### What changed

`podtalk changes <workload>` and the `k8s_changes` tool compare the current version of a workload with the one before it, because a recent change is often the reason for a failure. The versions come from the cluster itself: ReplicaSets for a Deployment, ControllerRevisions for a StatefulSet or DaemonSet. Podtalk stores no history.

The result is a redacted diff of the pod template with the time of the change. It does not show edits to a ConfigMap or Secret, because Kubernetes keeps no earlier version of them, and it says so.

### Logs

`podtalk logs <workload>` prints the recent lines of all pods of a workload in time order, each with its pod name. JSON lines are shown as time, level and message, followed by the other fields; other lines are shown unchanged. `--contains` keeps lines with a plain text match, and `--since` and `--tail` limit how much is read. A container works too: `podtalk logs container/postgres-dev`.

## Data shapes

```go
// internal/op
type Backend string // "kubernetes" | "docker"

type Operation struct {
    Backend   Backend
    Verb      string            // "get", "list", "patch", "delete", "evict", "container.stop", ...
    Group     string            // "" for core, "apps", ...; empty for Docker
    Version   string            // "v1"; empty for Docker
    Resource  string            // "pods", "deployments", "containers", ...
    Namespace string            // empty for cluster-scoped and Docker
    Name      string
    Options   map[string]string // validated options such as "tailLines", "replicas"
    Body      []byte            // patch or manifest; nil for reads
}

// Hash returns the fingerprint that approvals are bound to.
func (o Operation) Hash() string

// Equivalent returns the kubectl or docker command shown to the user. It is never executed.
// It returns "" when no command tells the whole story, such as an option without a flag.
func (o Operation) Equivalent() string

// internal/safety
type Class string // "read" | "change" | "blocked"

// internal/analyzers
type Severity string // "critical" | "warning" | "note"

type Certainty string // "confirmed" | "likely" | "unknown"

type Evidence struct {
    ID     string // "e1", unique within a finding
    Text   string // "ConfigMap checkout-config does not exist"
    Source string // the equivalent command that shows it
}

type Finding struct {
    Analyzer  string
    Severity  Severity
    Resource  ResourceRef // Kind, Name, Namespace; the workload when there is one
    Container string      // the broken container; empty when the problem is not about one
    Pods      *PodCount   // Affected, Total, Example; nil when the problem is not about pods
    Problem   string      // "OOMKilled"
    Detail    string      // "Hits its 32Mi memory limit · 6 restarts"
    Since     time.Time
    Cause     string      // "memory-limit-too-low"; empty when unknown
    Certainty Certainty
    Evidence  []Evidence
    RuledOut  []string    // causes the evidence excludes
    Runbook   string      // "runbooks/oom-killed.md"
}

// internal/agent
type PlanStep struct {
    Index      int
    Tool       string
    Input      json.RawMessage // validated by the tool
    Operations []op.Operation
    Class      safety.Class
    Reason     string          // shown to the user
    Preview    string          // diff or summary
}

// internal/audit: one JSON object per line, in one file for each month
type Entry struct {
    ID         string            `json:"id"`    // shared by an operation's start and result lines
    Phase      string            `json:"phase"` // "start" | "result"
    Time       time.Time         `json:"ts"`
    SessionID  string            `json:"sessionId"`
    Backend    op.Backend        `json:"backend"`
    Context    string            `json:"context"` // kube context or Docker endpoint
    Namespace  string            `json:"namespace,omitempty"`
    Verb       string            `json:"verb"`
    Group      string            `json:"group,omitempty"`
    Version    string            `json:"version,omitempty"`
    Resource   string            `json:"resource"`
    Name       string            `json:"name,omitempty"`
    Options    map[string]string `json:"options,omitempty"` // redacted
    Equivalent string            `json:"equivalent"`        // redacted kubectl/docker form
    Class      safety.Class      `json:"class"`
    Approval   string            `json:"approval"`           // "not-needed" | "approved" | "denied" | "refused"
    Approver   string            `json:"approver,omitempty"` // "user" | "scripted"
    Result     string            `json:"result,omitempty"`   // "ok" | error code; result line only
    DurationMS int64             `json:"durationMs,omitempty"`
    Bytes      int               `json:"bytes,omitempty"`
    Truncated  bool              `json:"truncated,omitempty"`
}
```

## Local server and web UI

`podtalk ui` starts an HTTP server on `127.0.0.1` (port `PODTALK_PORT`, default 4100) that serves both the API and the React UI, which is built into the binary with `go:embed`. There is one origin and one process.

The server creates a random session token at start-up and requires `Authorization: Bearer <token>` on every API request. It prints the address once with the token in the URL fragment (`http://127.0.0.1:4100/#token=…`) for the user to open; Podtalk starts no browser. It accepts only requests whose `Host` is `127.0.0.1:<port>` or `localhost:<port>` and whose `Origin`, when present, is the server's own origin. Streaming uses server-sent events over `fetch`, so the token travels in a header, never in a URL.

| Method and path | Purpose |
| --- | --- |
| `POST /api/chat` | chat turn with an optional selected `resource`; streams events (text, tool calls, tool results, approval requests, done, error) over SSE |
| `POST /api/approvals/{id}` | answer a pending approval with `{"decision":"approve"}` or `{"decision":"deny"}`; never a command |
| `GET /api/scan` | run the analyzers and return findings |
| `POST /api/insight` | investigate one finding with the model; streams events over SSE, read tools only |
| `GET /api/logs` | recent log lines of a workload, pod or container |
| `GET /api/changes` | what changed in a workload since its previous version |
| `GET /api/context` | current kube context, namespace, whether changes are allowed, Docker engine status, model |
| `GET /api/audit?limit=50` | latest audit log entries |
| `GET /api/settings`, `PUT /api/settings` | read and update `~/.podtalk/config.json`; loosening safety needs a confirmation and is audited |
| `GET /api/health` | liveness |
| `GET /*` | the embedded UI |

**Development.** `make dev` runs the Go server with `--dev` and the Vite dev server on `127.0.0.1:5173`, which proxies `/api` to Go. With `--dev`, the server also accepts `http://127.0.0.1:5173` as an origin, and nothing else; the token, Host check and every other rule stay the same.

**`go install` builds.** The UI is embedded from `web/dist`, which is built by `make web` and is not committed. A binary built with `go install` therefore contains a placeholder page that says to use a release build for the web UI; the CLI and TUI work fully.

## MCP server

`podtalk mcp` lets a coding agent such as Claude Code or Cursor use Podtalk. It offers the read tools and `scan`, and never a change tool. It talks over stdin and stdout, so it opens no port. Every call goes through the same safety gate, runner, redaction, anonymization setting and audit log. See [decision 0012](decisions/0012-read-only-mcp-server.md).

## Configuration

Settings come from, highest priority first: command-line flags, environment variables, `~/.podtalk/.env`, `~/.podtalk/config.json`, then built-in defaults. A `podtalk.config.json` in the current folder can only make Podtalk stricter, and a project's `.env` is never read. Everything is checked at start-up. See [configuration](configuration.md) and [decision 0013](decisions/0013-project-files-cannot-choose-the-model.md).

## Extension points

| To add | Do this |
| --- | --- |
| a Kubernetes or Docker tool | [adding a tool](adding-a-tool.md) or the `add-tool` skill |
| an analyzer | a pure function in `internal/analyzers`, table tests with recorded fixtures, a broken demo workload, a runbook, a task eval case |
| a cause | a pure function in the cause catalog, a fixture that confirms it and one that rules it out, an entry in the runbook |
| a model provider | a type in `internal/provider` that implements `Provider`, and a prompt eval run |
| a runbook | a Markdown file in `runbooks/` with front matter; see [runbooks](../runbooks/README.md) |

At run time, Podtalk starts no programs of its own. The one exception is `client-go` running a credential plugin named in your kubeconfig (for example `gke-gcloud-auth-plugin` or `aws eks get-token`), which is how those clusters sign in. The eval runner in `cmd/podtalk-evals` also runs each task's `verify.sh` with `os/exec` and no shell; it is a development tool, never reachable from the CLI, the TUI, the server or the MCP server.

Significant changes to any of this need a decision record in [decisions](decisions/README.md).
