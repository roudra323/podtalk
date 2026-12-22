## What and why

<!-- What does this change, and why? Link the issue: Closes #123 -->

## How it was tested

<!-- Commands you ran, new tests, and for UI changes a screenshot or terminal capture. -->

## Checklist

- [ ] `make lint test` passes
- [ ] Tests cover the new or changed behavior
- [ ] Docs updated (or not needed)
- [ ] `CHANGELOG.md` updated under Unreleased (or docs/test-only change)
- [ ] No secrets, kubeconfig files, real cluster names or real logs in the diff
- [ ] New dependencies are explained below (or none)

## Safety checklist

Answer every line; write "n/a" where it does not apply.

- [ ] Every new operation is in `internal/safety/classify.go` with tests, including a dangerous variant
- [ ] No new way to perform a change without approval, approvals stay bound to the exact operations, and only `internal/runner` performs operations
- [ ] No `os/exec`, shell or command string outside the eval runner
- [ ] New manifest handling passes the content checks in `internal/safety/content.go`
- [ ] Untrusted text (logs, events, model output) never becomes instructions, and is rendered safely in the web UI and the terminal
- [ ] Output still passes redaction before it reaches the model, the screen or the audit log
- [ ] Project files (`.env`, `podtalk.config.json`) still cannot loosen safety
- [ ] The server still listens on `127.0.0.1` only and checks the token, `Host` and `Origin`
- [ ] If the safety model changed: a decision record is added and `docs/safety-model.md` is updated
