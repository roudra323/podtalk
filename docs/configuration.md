# Configuration

Podtalk needs no settings to scan, and only a model to answer questions. For each setting, the first place that has it wins:

1. a flag, such as `--read-only`
2. a variable in your shell
3. `~/.podtalk/.env`, for API keys and other variables
4. `~/.podtalk/config.json`
5. the built-in default

**A file in a project can only make Podtalk stricter.** The current folder is often someone else's repository, so Podtalk reads one file there, `podtalk.config.json`, and accepts only stricter values from it. It never reads a project's `.env`. See [the project file](#the-project-file).

**A wrong setting stops Podtalk** with exit code 2 and a message that names every wrong setting. This includes a name Podtalk does not know, so a typing mistake cannot leave you less protected than you think. The exact rules are in [the behavior sheet for `config`](../internal/config/BEHAVIOR.md).

## Choosing a model

| Provider | `PODTALK_PROVIDER` | Key | Notes |
| --- | --- | --- | --- |
| Google Gemini | `gemini` (default) | `GEMINI_API_KEY` | Free tier available. Free-tier prompts may be used by Google to improve its products, so keep anonymization on |
| Anthropic Claude | `anthropic` | `ANTHROPIC_API_KEY` | Paid API key |
| OpenAI | `openai` | `OPENAI_API_KEY` | Paid API key |
| Ollama (local) | `ollama` | none; `OLLAMA_HOST` if not `http://127.0.0.1:11434` | Free and offline; slower. `qwen3:8b` is the default model and the one we test with |

Each provider has a default model, set in `internal/provider/defaults.go`. Override it with `PODTALK_MODEL` or `--model`. Run the [evals](evals.md) before you rely on a model we have not tested.

Podtalk reads each key from its own configuration and passes it to the SDK explicitly, so SDK defaults (such as other environment variable names) are never used. Ollama is reached through its OpenAI-compatible API at `OLLAMA_HOST/v1`.

## Your API key

Put your key in `~/.podtalk/.env`. In the folder of the Podtalk repository:

```sh
mkdir -p ~/.podtalk
cp -n .env.example ~/.podtalk/.env      # keeps the file if you already have one
chmod 600 ~/.podtalk/.env               # readable only by you
```

Then open the file and fill in the key for your provider. Podtalk stops when other users of the computer can read the file. This is not checked on Windows.

Each line is `NAME=value`. Empty lines and lines that start with `#` are skipped, and one pair of quotes around a value is removed. Nothing else is special. Podtalk reads the file into its own settings and never copies it into the process environment.

## Environment variables

| Variable | Default | Purpose | Allowed in `~/.podtalk/.env` |
| --- | --- | --- | --- |
| `PODTALK_PROVIDER` | `gemini` | which provider to use | yes |
| `PODTALK_MODEL` | provider default | model ID to use | yes |
| `GEMINI_API_KEY` | none | Gemini key | yes |
| `ANTHROPIC_API_KEY` | none | Claude key | yes |
| `OPENAI_API_KEY` | none | OpenAI key | yes |
| `OLLAMA_HOST` | `http://127.0.0.1:11434` | Ollama server address | yes |
| `PODTALK_PORT` | `4100` | port for `podtalk ui` (always on `127.0.0.1`) | yes |
| `PODTALK_HOME` | `~/.podtalk` | where the audit log and your settings live; a full path | no |
| `NO_COLOR` | unset | when set to any non-empty value, no colours in the terminal | no |
| `KUBECONFIG` | `~/.kube/config` | kubeconfig files, read the same way `kubectl` reads them | no |
| `DOCKER_HOST`, `DOCKER_CONTEXT` | Docker's default | Docker endpoint, resolved the way the Docker CLI does; remote engines are read-only | no |

A variable that is set but empty counts as not set. Variables marked "no" come from your shell only; in `~/.podtalk/.env` they stop Podtalk, and so does any other name. In your shell, an unknown variable that starts with `PODTALK_` stops Podtalk too, and variables of other programs are left alone.

## Config file

`~/.podtalk/config.json` holds your own settings. The web UI's Settings page writes it; changes that loosen safety ask for confirmation first and are recorded in the audit log.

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
| `writableContexts` | string array | `["kind-*", "docker-desktop"]` | kube contexts where change operations are allowed; `*` matches any characters, and an empty list allows none. `*` alone allows every cluster, and every run warns about it |
| `operationTimeout` | duration with a unit, `"1s"` to `"10m"` | `"30s"` | timeout for one API operation. `k8s_rollout_status` waits up to its own `timeout` input (default 2 minutes) instead |
| `maxOutputBytes` | whole number, 1024 to 10485760 | `65536` | text kept per operation, such as a log; the rest is cut and the answer says so. The objects that the rules of `podtalk scan` read are not cut |

API keys are never stored in this file.

## The project file

A team can put a `podtalk.config.json` in its repository to make Podtalk stricter there. It has the same form as your own config file. Podtalk reads only the one in the folder where it starts.

| Key | Accepted | Ignored with a warning |
| --- | --- | --- |
| `readOnly` | `true` | `false`, when yours is `true` |
| `anonymize` | `true` | `false`, when yours is `true` |
| `insight` | `false` | `true`, when yours is `false` |
| `writableContexts` | changes are allowed only where both lists match | a pattern that your list does not cover |
| `operationTimeout`, `maxOutputBytes` | a lower value | a higher value |
| `provider`, `model` | never | always |

A project file that is broken or holds an unknown name stops Podtalk, because its author wanted to be stricter and Podtalk cannot tell how. When the file made something stricter, Podtalk says so.

A flag you type wins over the project file for that one run: `--read-only=false`, `--no-anonymize` or `--insight`. See [decision 0013](decisions/0013-project-files-cannot-choose-the-model.md).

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
| `--namespace <name>` | `-n` | namespace to use for this run. Without it, `podtalk scan` checks all namespaces your account may read |
| `--provider <name>` | | model provider for this run |
| `--model <id>` | | model ID for this run |
| `--read-only` | | block every change operation; `--read-only=false` allows them for this run, also when a project file says read-only |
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
