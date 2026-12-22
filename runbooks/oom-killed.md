---
name: oom-killed
description: A container is killed for using more memory than its limit (OOMKilled, exit code 137).
severity: critical
---

## Symptoms

The container's last state is `OOMKilled` with exit code 137, restarts keep rising, and the pod may show `CrashLoopBackOff`.

## Likely causes

1. The memory limit is too low for the application's normal use.
2. The application has a memory leak or a spike (large request, cache growth).
3. The runtime does not respect the container limit (for example an old JVM setting).

## Checks

```sh
kubectl describe pod <pod> -n <namespace>          # Last State: OOMKilled, limits and requests
kubectl top pod <pod> -n <namespace>               # current usage, needs metrics-server
kubectl get deployment <deployment> -n <namespace> -o json # resources.limits.memory
kubectl logs <pod> -n <namespace> --previous --tail=100
```

## Fixes

| Cause | Fix | Class |
| --- | --- | --- |
| limit too low | `kubectl set resources deployment/<deployment> -n <namespace> --limits=memory=<new-limit>` | Change |
| leak or spike | fix the application; raise the limit only as a stopgap | Change (stopgap) |

Propose a new limit with a reason, for example "about twice the observed peak". Keep the request at or below the limit.

## Verify

```sh
kubectl rollout status deployment/<deployment> -n <namespace> --timeout=60s
kubectl get pods -n <namespace> -l <selector>      # Running, restarts stop increasing
```
