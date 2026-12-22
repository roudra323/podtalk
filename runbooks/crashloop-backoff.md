---
name: crashloop-backoff
description: A container starts and then exits again and again (CrashLoopBackOff).
severity: critical
---

## Symptoms

The pod status is `CrashLoopBackOff`, the restart count keeps rising, and Ready is `0/1`.

## Likely causes

1. The application exits with an error at start-up: missing config file, missing environment variable, bad command or arguments.
2. It cannot reach a dependency (database, API) and exits instead of retrying.
3. A liveness probe kills it before it is ready.
4. It was killed for memory; check the `oom-killed` runbook if the last state says `OOMKilled`.

## Checks

```sh
kubectl describe pod <pod> -n <namespace>          # Last State: reason and exit code
kubectl logs <pod> -n <namespace> --previous --tail=100    # output of the crashed run
kubectl get events -n <namespace> --field-selector involvedObject.name=<pod>
kubectl get deployment <deployment> -n <namespace> -o json # command, args, env, probes
```

Exit code 1 usually means an application error; 127 means the command was not found; 137 means it was killed (memory or a failed liveness probe).

## Fixes

| Cause | Fix | Class |
| --- | --- | --- |
| missing config or environment variable | add the ConfigMap, Secret reference or env var in the manifest, then `kubectl apply` | Change |
| wrong command or arguments | correct them in the manifest, then `kubectl apply` | Change |
| liveness probe too strict | raise `initialDelaySeconds` or `failureThreshold` in the manifest, then `kubectl apply` | Change |
| a recent rollout broke it | `kubectl rollout undo deployment/<deployment> -n <namespace>` | Change |

Explain the last log lines to the user in plain words before proposing a fix.

## Verify

```sh
kubectl rollout status deployment/<deployment> -n <namespace> --timeout=60s
kubectl get pods -n <namespace> -l <selector>      # Running, restarts not increasing
```
