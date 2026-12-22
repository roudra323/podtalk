# Configuration

Podtalk works with no configuration beyond a model. Settings are read from, highest priority first:

1. command-line flags
2. environment variables from your shell
3. a `.env` file in the current directory
4. `./podtalk.config.json` in the current directory
5. `~/.podtalk/config.json`
6. built-in defaults

**Project files can only tighten safety.** A `.env` or `podtalk.config.json` in the current directory is often part of someone else's repository, so for the safety settings (`readOnly`, `anonymize`, `insight`, `writableContexts`) Podtalk takes the stricter value: these files can turn read-only mode on, keep anonymization on, turn AI insight off, or narrow `writableContexts`, but a looser value is ignored with a warning. To loosen safety, use a flag, your shell or `~/.podtalk/config.json`. See [decision 0006](decisions/0006-project-files-can-only-tighten-safety.md).

Everything is validated at start-up; an invalid value stops Podtalk with exit code 2 and a message naming the setting.

## Choosing a model

| Provider | `PODTALK_PROVIDER` | Key | Notes |
| --- | --- | --- | --- |
| Google Gemini | `gemini` (default) | `GEMINI_API_KEY` | Free tier available. Free-tier prompts may be used by Google to improve its products, so keep anonymization on |
| Anthropic Claude | `anthropic` | `ANTHROPIC_API_KEY` | Paid API key |
| OpenAI | `openai` | `OPENAI_API_KEY` | Paid API key |
| Ollama (local) | `ollama` | none; `OLLAMA_HOST` if not `http://127.0.0.1:11434` | Free and offline; slower. `qwen3:8b` is the default model and the one we test with |

Each provider has a default model, set in `internal/provider/defaults.go`. Override it with `PODTALK_MODEL` or `--model`. Run the [evals](evals.md) before you rely on a model we have not tested.

Podtalk reads each key from its own configuration and passes it to the SDK explicitly, so SDK defaults (such as other environment variable names) are never used. Ollama is reached through its OpenAI-compatible API at `OLLAMA_HOST/v1`.

## Environment variables

| Variable | Default | Purpose | Allowed in a project `.env` |
| --- | --- | --- | --- |
| `PODTALK_PROVIDER` | `gemini` | which provider to use | yes |
| `PODTALK_MODEL` | provider default | model ID to use | yes |
| `GEMINI_API_KEY` | none | Gemini key | yes |
| `ANTHROPIC_API_KEY` | none | Claude key | yes |
| `OPENAI_API_KEY` | none | OpenAI key | yes |
| `OLLAMA_HOST` | `http://127.0.0.1:11434` | Ollama server address | loopback addresses only |
| `PODTALK_HOME` | `~/.podtalk` | where the audit log and user config live | no |
| `PODTALK_PORT` | `4100` | port for `podtalk ui` (always on `127.0.0.1`) | yes |
| `NO_COLOR` | unset | when set to any non-empty value, no colours in the terminal | yes |
| `KUBECONFIG` | `~/.kube/config` | kubeconfig files, read the same way `kubectl` reads them | no |
| `DOCKER_HOST`, `DOCKER_CONTEXT` | Docker's default | Docker endpoint, resolved the way the Docker CLI does; remote engines are read-only | no |

A `.env` file can set only the variables marked "yes"; anything else in it is ignored with a warning. Podtalk reads `.env` into its configuration only and never copies it into the process environment (see the [safety model](safety-model.md#project-files-and-the-environment)).

Never commit `.env`. Start from `.env.example`.

## Config file

`~/.podtalk/config.json` holds your own settings. A `podtalk.config.json` in the current directory is read too, with the tighten-only rule above. The web UI's Settings page writes `~/.podtalk/config.json`; changes that loosen safety ask for confirmation first and are recorded in the audit log.

```json
{
  "provider": "gemini",
  "model": null,
  "anonymize": true,
  "readOnly": false,
  "insight": false,
  "writableContexts": ["kind-*", "docker-desktop"],
  "operationTimeout": "30s",
  "maxOutputBytes": 65536
}
```

| Key | Type | Default | Meaning |
| --- | --- | --- | --- |
| `provider` | `gemini` \| `anthropic` \| `openai` \| `ollama` | `gemini` | model provider |
| `model` | string or `null` | `null` | model ID; `null` uses the provider default |
| `anonymize` | boolean | `true` | replace real names with tokens before the model |
| `readOnly` | boolean | `false` | block every change operation |
| `insight` | boolean | `false` | let the model investigate critical findings in every `podtalk scan`. This makes model calls and sends findings to your provider |
| `writableContexts` | string array | `["kind-*", "docker-desktop"]` | kube contexts where change operations are allowed; `*` matches any characters |
| `operationTimeout` | Go duration string | `"30s"` | timeout for one API operation. `k8s_rollout_status` waits up to its own `timeout` input (default 2 minutes) instead |
| `maxOutputBytes` | number | `65536` | output kept per operation; the rest is cut and the answer says so |

API keys are never stored in the config file.

## Command-line flags

| Command | What it does |
| --- | --- |
| `podtalk` | interactive mode |
| `podtalk "<question>"` or `podtalk ask` | answer a question or prepare a fix |
| `podtalk scan` | find problems and their causes |
| `podtalk logs <workload>` | recent logs of all pods of a workload, for example `deployment/checkout`, or of a `pod/` or `container/` |
| `podtalk changes <workload>` | what changed since the previous version |
| `podtalk ui` | the web UI |
| `podtalk mcp` | the read-only MCP server for coding agents |
| `podtalk version` | print the version |

Flags:

| Flag | Short | Meaning |
| --- | --- | --- |
| `--context <name>` | | kube context to use for this run |
| `--namespace <name>` | `-n` | namespace to use for this run |
| `--provider <name>` | | model provider for this run |
| `--model <id>` | | model ID for this run |
| `--read-only` | | block every change operation |
| `--no-anonymize` | | send real names to the model for this run |
| `--json` | | print machine-readable JSON to stdout |
| `--no-color` | | no colours |
| `--verbose` | `-v` | debug logs on stderr |
| `--version` | | print the version |
| `--help` | `-h` | help with examples |
| `--port <n>` | | port for `podtalk ui` |
| `--insight` | | `podtalk scan` lets the model investigate critical findings; `--insight=false` turns it off for this run |
| `--contains <text>` | | `podtalk logs` shows only lines with this text |
| `--since <duration>` | | `podtalk logs` reads only this far back, for example `10m` |
| `--tail <n>` | | `podtalk logs` reads this many lines from each container |

There is no flag to skip approval. See the [safety model](safety-model.md).
