# How `docker` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

Rules for step 1.10 of the [build plan](../../docs/build-plan.md).

## What it is for

`docker` talks to one Docker engine. It finds the engine the same way your `docker` command does, and it knows whether that engine is on this computer.

- **It gets:** your Docker settings and operations that already passed the safety gate.
- **It returns:** containers, images, logs or usage figures, or an error with a clear reason.

## The main rule

**Podtalk talks to the same engine as your `docker` command, and it only reads. When it cannot tell which engine that is, it stops.**

## Finding the engine

Strongest first:

| Rule | Where | Detail |
| --- | --- | --- |
| E1 | `DOCKER_HOST` in your shell | wins over everything else, also over `DOCKER_CONTEXT` |
| E2 | `DOCKER_CONTEXT` in your shell | the name of a Docker context |
| E3 | the current context in Docker's `config.json` | in `~/.docker`, or in the folder that `DOCKER_CONFIG` names |
| E4 | Docker's default | `/var/run/docker.sock`, or the named pipe on Windows |

| Rule | What must be true |
| --- | --- |
| E5 | A variable that is set but empty counts as not set. |
| E6 | A context that does not exist is a mistake. Podtalk does not try the default engine instead: it could be another computer. |
| E7 | The engine is chosen once for each run. |
| E8 | It uses the certificates that Docker would use for this engine. |

## Local or remote

| Rule | The address | Local? |
| --- | --- | --- |
| E9 | starts with `unix://` or `npipe://` | yes |
| E10 | starts with `tcp://`, `http://` or `https://`, also when it points to this computer | no, so it stays read-only in M2 |
| E11 | starts with `ssh://` | Podtalk refuses it: it would have to start the `ssh` program, and Podtalk starts no programs. The message says so |
| E12 | anything else | it is a mistake |

## Reading

| Rule | What must be true |
| --- | --- |
| E13 | It can list containers (stopped ones too), inspect one, read its log, read its usage once, and list all images. |
| E14 | Every request that leaves only asks for something (`GET` or `HEAD`). Any other kind is stopped here, until a later step adds a rule for it. |
| E15 | A log contains normal output and errors in the order they were written, without the marks Docker puts between them. |
| E16 | A log is read once, with a limit on lines and size. It never waits for new lines. |
| E17 | Every request stops when the time limit is reached or when you press Ctrl+C. |
| E24 | An engine on another computer may be read without encryption, as your `docker` command does. Every run then warns that everything crosses the network openly, also the passwords in container variables. An address on this computer gives no warning. |

## When something goes wrong

| Rule | What happened | What it returns |
| --- | --- | --- |
| E18 | the engine does not run, or the file for the connection does not exist | `DOCKER_UNREACHABLE`, with the address it tried and the hint "is Docker running?" |
| E19 | you may not use the connection | `DOCKER_UNREACHABLE`, "not allowed" |
| E20 | the engine is too old for Podtalk | the message names both versions |
| E21 | the container does not exist | "does not exist" |
| E22 | the time limit | `TIMEOUT` |
| E23 | any error | the message never contains a password from an address |

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | E4, E5, E21. No containers is a normal answer |
| Is something unknown? | E6, E12 |
| Is something very long? | E16 |
| Is something oddly written? | E10, E12 |
| Does order or repetition matter? | E1 to E4, E15 |
| Do two things combine? | E1 |
| Can it fail halfway? | E17 |
| Is someone trying to trick us? | E6, E10, E14, E24. A project's files cannot choose the engine (rule P12 of `config`) |

## Not its job

- **Deciding whether an operation may run.** The safety gate does that, and only `runner` may use `docker`.
- **Hiding passwords in variables and logs.** `Redact()` does that next.
- **Noticing a tunnel.** A `unix://` file can be connected to another computer by a tool such as `ssh -L`. Podtalk cannot see that.
- **Promising that other engines work.** OrbStack, Colima and Podman are tried in step 1.10, and `docs/configuration.md` says which ones work.
