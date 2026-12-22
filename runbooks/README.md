# Runbooks

A runbook is the checklist Podtalk follows for a known problem. Each analyzer has one runbook with the same name. When the user turns on AI insight, or asks to explain or fix a finding, the matching runbook is added to the model's context so the diagnosis and fix follow the same steps every time.

| Runbook | Analyzer severity |
| --- | --- |
| [image-pull-errors](image-pull-errors.md) | critical |
| [crashloop-backoff](crashloop-backoff.md) | critical |
| [oom-killed](oom-killed.md) | critical |
| [pending-unschedulable](pending-unschedulable.md) | warning |
| [service-no-endpoints](service-no-endpoints.md) | warning |
| [container-unhealthy](container-unhealthy.md) | warning |
| [prompt-like-log-text](prompt-like-log-text.md) | note |

## Format

```markdown
---
name: oom-killed                 # same as the analyzer and the file name
description: One sentence saying when this runbook applies.
severity: critical | warning | note
---

## Symptoms      what the user sees
## Likely causes most common first
## Checks        read-only commands, in order
## Fixes         each fix with its class (Change needs approval)
## Verify        how to confirm the fix worked
```

Commands in runbooks are written as `kubectl` and `docker` commands so people can read and run them too. Podtalk performs the same steps through the Kubernetes and Docker APIs. When a fix says "in the manifest, then `kubectl apply`", Podtalk builds the changed object, shows it in a plan with a server-side dry-run diff, and applies it with `k8s_apply` after approval. Podtalk does not edit files in your repository, so also make the same change in your source manifests, or the next deploy will undo the fix.

Rules: every cause in the catalog has an entry here; only read-only commands in **Checks**; every fix names its class; never suggest a blocked operation (`exec`, reading Secret values, `--force --grace-period=0`); write for someone new to Kubernetes.
