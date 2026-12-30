# 0006. Project files can only tighten safety

- **Status:** Superseded by [0013](0013-project-files-cannot-choose-the-model.md)
- **Date:** 2026-12-18

## Context

Podtalk reads `.env` and `podtalk.config.json` from the current directory, which is often a repository someone else wrote. Without limits, a cloned repository could allow changes on any context, turn anonymization off, send data to a remote model server, move the audit log, or point Podtalk at another kubeconfig or Docker engine.

## Decision

- Project files may only tighten safety: `readOnly: true`, `anonymize: true`, or a `writableContexts` list narrower than the user's. Loosening is ignored with a warning.
- `OLLAMA_HOST`, `PODTALK_HOME` and any loosening come only from the real environment, flags or `~/.podtalk/config.json`; a project `OLLAMA_HOST` must be a loopback address.
- `.env` may set only Podtalk's own variables and model API keys. Its values are read into configuration only and never copied into the process environment.
- The web Settings page writes `~/.podtalk/config.json`, and loosening changes need a confirmation and are audited.

## Alternatives considered

- Let the closest file win, as many tools do: convenient, but turns every cloned repository into a way around the safety model.
- Ignore project files entirely: loses a useful way for a team to make Podtalk stricter in a repository.

## Consequences

Users loosen safety in their own config, not per repository. Configuration loading needs tests for every key and source.
