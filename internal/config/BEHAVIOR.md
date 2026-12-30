# How `config` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

- [Your own settings](#your-own-settings) (step 1.4). Rules S1 to S20.
- [The project file](#the-project-file) (step 1.5). Rules P1 to P14.

## Your own settings

### What it is for

Podtalk reads its settings once, when it starts. `config` collects them from several places, checks each one, and gives the rest of Podtalk one complete set.

- **It gets:** the flags you typed, the variables of your shell, and two files in `~/.podtalk`.
- **It returns:** all settings with a few warnings, or one error.

### The main rule

**A wrong setting stops Podtalk. It is never ignored, guessed or repaired.**

If you write `readOnly` with a typing mistake and Podtalk carried on, you would believe you are protected when you are not.

### Where a setting comes from

Strongest first:

1. a flag, such as `--read-only`
2. a variable in your shell
3. `~/.podtalk/.env`, for API keys and other variables
4. `~/.podtalk/config.json`
5. the built-in default

| Setting | Flag | Variable | In `config.json` | Default | Allowed values |
| --- | --- | --- | --- | --- | --- |
| provider | `--provider` | `PODTALK_PROVIDER` | `provider` | `gemini` | `gemini`, `anthropic`, `openai`, `ollama` |
| model | `--model` | `PODTALK_MODEL` | `model` | chosen by the provider | text without spaces; `null` means the default |
| hide names | `--no-anonymize` | none | `anonymize` | `true` | `true`, `false` |
| read-only | `--read-only` | none | `readOnly` | `false` | `true`, `false` |
| AI insight | `--insight` | none | `insight` | `false` | `true`, `false` |
| contexts that may be changed | none | none | `writableContexts` | `kind-*`, `docker-desktop` | a list of patterns |
| time limit per operation | none | none | `operationTimeout` | `30s` | `1s` to `10m`, with a unit |
| output limit per operation | none | none | `maxOutputBytes` | `65536` | a whole number, 1024 to 10485760 |
| API keys | none | `GEMINI_API_KEY`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY` | never | none | text without spaces or line breaks |
| Ollama address | none | `OLLAMA_HOST` | none | `http://127.0.0.1:11434` | see S16 |
| web UI port | `--port` | `PODTALK_PORT` | none | `4100` | 1 to 65535 |
| Podtalk's folder | none | `PODTALK_HOME`, shell only | none | `~/.podtalk` | a full path |
| context, namespace | `--context`, `--namespace` | none | none | the current ones | checked by `kube` |
| no colours | `--no-color` | `NO_COLOR`, shell only | none | colours on | any text that is not empty |

A flag arrives together with the command that uses it.

### Always true

| Rule | What must be true |
| --- | --- |
| S1 | For each setting, the strongest place that sets it wins. The places are not mixed: a flag for the model does not change the provider. |
| S2 | With no files, no variables and no flags, Podtalk starts with the defaults. A missing file is not a mistake. |
| S3 | A variable that is set but empty counts as not set. An empty flag value, such as `--model ""`, is a mistake. |
| S4 | The settings are read once. Editing a file while Podtalk runs changes nothing until the next start. |
| S5 | API keys never appear in a message, a warning or a printed copy of the settings. They show as `[REDACTED]`. |
| S6 | One error lists every wrong setting, not only the first. For each it says where it was found and what is allowed. The exit code is 2. |

### What stops Podtalk

| Rule | The mistake | Example | Why |
| --- | --- | --- | --- |
| S7 | `config.json` is not exactly one JSON object | an empty file, a comment, text after the last `}` | we cannot tell what was meant |
| S8 | a name Podtalk does not know, or with other capitals | `read-only`, `readonly` | Go's JSON reader would accept `readonly` or skip `read-only` without a word |
| S9 | the same setting twice in one file | `readOnly` as `true` and again as `false` | Go would take the last one without a word |
| S10 | a value of the wrong kind or outside the allowed values | `"yes"` for `readOnly`, `null` for `readOnly`, `30` without a unit | `null` would silently mean "off" |
| S11 | an API key in `config.json` | `geminiApiKey` | keys belong in `~/.podtalk/.env`; the message says so without showing the key |
| S12 | an unknown name in `~/.podtalk/.env` | `GEMNI_API_KEY`, `KUBECONFIG`, `PODTALK_HOME` | a typing mistake, or something only your shell may decide |
| S13 | an unknown shell variable that starts with `PODTALK_` | `PODTALK_READ_ONLY=true` | you would believe that read-only is on. Variables of other programs are left alone |
| S14 | a settings file that exists but cannot be used | no permission to read it, a folder, more than 1 MiB | ignoring it could ignore a safety setting |

### Details

| Rule | What must be true |
| --- | --- |
| S15 | In `~/.podtalk/.env`, each line is `NAME=value`. Empty lines and lines that start with `#` are skipped. One pair of quotes around the value is removed. Nothing else is special: `$HOME` stays the text `$HOME`, and nothing is run. |
| S16 | `OLLAMA_HOST` may be written as `host`, `host:port`, or with `http://` or `https://`, as Ollama does. `0.0.0.0` means this computer. A path, a user name or a password in it is a mistake. It is checked only when the provider is `ollama`, because the Ollama server uses the same variable for itself. |
| S17 | In `writableContexts`, `*` stands for any text, also for none. The whole name must match, and capitals count. No other character is special. An empty list means that no context may be changed. An empty pattern is a mistake. |
| S18 | The pattern `*` alone allows changes on every cluster. It is accepted, because it is your own choice, and every run warns about it. |
| S19 | A missing API key is not a mistake here. `podtalk scan` needs no key, so the error comes only when a model is needed. |
| S20 | `~/.podtalk/.env` must be readable only by you, because it holds your keys. When other users of the computer can read it, Podtalk stops and shows the command that fixes it (`chmod 600`). This is not checked on Windows. |

## The project file

### What it is for

A team can put a `podtalk.config.json` in its repository to make Podtalk stricter there. But a repository can also come from a stranger, so its file is not trusted.

- **It gets:** your settings, and the `podtalk.config.json` in the folder where Podtalk starts.
- **It returns:** the same settings, the same or stricter, with a warning for everything it ignored.

### The main rule

**A file in the current folder can only make Podtalk stricter. It can never give Podtalk more power, another target or another model.**

### Setting by setting

| Rule | Setting | Accepted, because it is stricter | Ignored with a warning |
| --- | --- | --- | --- |
| P1 | `readOnly` | `true` | `false`, when yours is `true` |
| P2 | `anonymize` | `true` | `false`, when yours is `true` |
| P3 | `insight` | `false` | `true`, when yours is `false` |
| P4 | `writableContexts` | changes are allowed only where **both** lists match | a pattern that your list does not cover |
| P5 | `operationTimeout` | a shorter time | a longer time |
| P6 | `maxOutputBytes` | a smaller number | a larger number |
| P7 | `provider`, `model` | never | always: a stranger must not choose who receives your data |

Examples for P4, when your list is `kind-*`:

| The project says | Changes are allowed on | Warning |
| --- | --- | --- |
| `kind-podtalk` | `kind-podtalk` only | no |
| `*` | `kind-*`, your own list | yes |
| `production` | nothing | yes |
| an empty list | nothing | no |

### More rules

| Rule | What must be true |
| --- | --- |
| P8 | Only the file in the starting folder counts, not one in a folder above or below it. |
| P9 | A broken project file stops Podtalk, by rules S7 to S10 and S14. The team wanted to be stricter, and we cannot tell how. |
| P10 | A warning is one line on stderr. It names the file and the setting, and never shows anything else from the file. |
| P11 | When the project file made something stricter, Podtalk says so, for example `read-only because of ./podtalk.config.json`. Otherwise nobody understands why a change is refused. |
| P12 | A project file never changes where Podtalk keeps its files, which cluster or Docker engine it uses, or the variables of the process. |
| P13 | Podtalk never reads the `.env` file of a project, as if it were not there. That file usually belongs to the project's own app and is full of its secrets. |
| P14 | A flag that you type wins over the project file, for this one run: `--read-only=false`, `--no-anonymize` or `--insight`. A value in your own `config.json` does not: there the stricter one wins. |

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | S2, S3, S7, S17, S19 |
| Is something unknown? | S8, S12, S13, P7 |
| Is something very long? | S14 |
| Is something oddly written? | S8, S10, S15, S16, S17 |
| Does order or repetition matter? | S1, S9 |
| Do two things combine? | S1, P4, P14 |
| Can it fail halfway? | No. All settings are ready, or Podtalk stops (S6, P9) |
| Is someone trying to trick us? | P1 to P10, P12, P13 |

## Not its job

- **Checking that a context, a model or a key works.** That shows when it is first used.
- **Writing settings.** The Settings page of the web UI does that later.
- **Enforcing read-only.** `config` only reports the setting; the safety gate acts on it.
