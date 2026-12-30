# 0014. What counts as a safe read

- **Status:** Accepted
- **Date:** 2026-12-31

## Context

Read operations run at once, without approval. So the line between a read and everything else decides what Podtalk may do without asking. Four cases are not obvious: kinds of objects that only one cluster has, a dry run, a Docker engine without encryption, and a Docker engine reached through `ssh`.

## Decision

- **Every kind of Kubernetes object may be read**, also kinds that only your cluster has. The values of Secrets are removed in `kube`, and redaction hides everything else that looks secret. The list of names that sound secret also holds `passphrase`, `pwd` and `accesskey`.
- **A dry run is not a read.** It sends a changed object to the cluster and can call other programs there. Podtalk uses it only to prepare the preview of a change that passed the safety gate and the content checks.
- **A remote Docker engine without encryption may be read, with a warning on every run.** The `docker` command sends the same data the same way.
- **A Docker engine at an `ssh://` address is refused.** Podtalk would have to start the `ssh` program, and Podtalk starts no programs.

The exact rules are in the behavior sheets for [`safety`](../../internal/safety/BEHAVIOR.md) and [`docker`](../../internal/docker/BEHAVIOR.md).

## Alternatives considered

- Read only the common kinds: an unusual kind could hold a password under a harmless name, and this would avoid it. But Podtalk could not answer questions about certificates, ingress routes and many other things people run.
- Treat a dry run as a read: the model could send any changed object to the cluster without a person noticing.
- Refuse a Docker engine without encryption: safer, but it stops people who already use one on a private network.

## Consequences

Redaction carries more weight, so it needs tests with objects of unknown kinds. A password under a harmless name in an unusual object can still be shown. To reach an engine over `ssh`, you need a tunnel to a local socket.
