# 0013. Project files cannot choose the model or hold the keys

- **Status:** Accepted. Supersedes [0006](0006-project-files-can-only-tighten-safety.md)
- **Date:** 2026-12-31

## Context

Podtalk starts in the folder you are in, which is often a repository someone else wrote. A file there must not be able to give Podtalk more power, another target or another place to send your data.

A project file that chooses the provider, the model or an API key does the last of these: a stranger would decide which company, and whose account, receives your logs. A project's `.env` has a second problem. It usually belongs to the project's own app, so it is full of names Podtalk does not know and secrets Podtalk does not need.

## Decision

- Podtalk reads one file from the current folder, `podtalk.config.json`. It can only make Podtalk stricter: turn read-only mode on, keep names hidden, turn AI insight off, narrow `writableContexts`, and lower `operationTimeout` or `maxOutputBytes`. A looser value is ignored with a warning, and so are `provider` and `model`.
- Podtalk never reads a project's `.env`.
- API keys and variables live in your shell or in `~/.podtalk/.env`, which must be readable only by you.
- A flag you type wins over the project file for that one run. Your own `config.json` does not.
- A settings file that is broken, or that holds an unknown name, stops Podtalk.
- The web Settings page writes `~/.podtalk/config.json`. Changes that loosen safety need a confirmation and are audited.

The exact rules are in [the behavior sheet for `config`](../../internal/config/BEHAVIOR.md).

## Alternatives considered

- Read only the port and the colours from a project's `.env`: little use, and a warning for every other line of the app's own settings.
- Let a project choose the model but not the key: the data would still go where a stranger wants.
- Let the project file win over a flag: you would have to leave the folder to do something you asked for yourself.
- Warn about a readable `~/.podtalk/.env` and carry on: warnings about keys are easy to miss, and one command fixes the problem.
- Ignore project files entirely: a team could not make Podtalk stricter in its repository.

## Consequences

You set your key once, not once per project. A team cannot share a model choice through its repository. Loading the settings needs a test for every setting and every place it can come from.
