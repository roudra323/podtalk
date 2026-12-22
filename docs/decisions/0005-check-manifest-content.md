# 0005. Check manifest content before approval

- **Status:** Accepted (default chosen during the documentation review; revisit before M2)
- **Date:** 2026-12-18

## Context

`k8s_apply` takes its effect from the content of a manifest, not from the operation alone. Without a content check, an applied manifest could create a privileged pod, mount the host's file system or grant cluster-admin, which is exactly what blocking `exec` and `docker run` is meant to prevent.

## Decision

Before asking for approval, Podtalk decodes every object in the manifest and **blocks** content that grants host or cluster-wide power: privileged containers, privilege escalation, host namespaces, `hostPath` volumes, added capabilities, RBAC objects, ServiceAccounts, Secrets, Namespaces, CRDs and admission webhooks. The full list is in the [safety model](../safety-model.md#manifests). The approval shows the whole manifest and the dry-run diff.

## Alternatives considered

- Warn but allow after approval: friendlier, but a single click could undo every other control.
- No content check: leaves the largest hole in the model.

## Consequences

Some legitimate manifests (a team's RBAC, a DaemonSet that needs `hostPath`) cannot be applied through Podtalk in v1; users apply them with their usual tools. The block list needs tests for every entry, and new Kubernetes fields are reviewed when we upgrade. Docker Compose support, if it is added later, needs the same kind of checks.
