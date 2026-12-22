---
name: service-no-endpoints
description: A Service has no endpoints because its selector matches no ready pods.
severity: warning
---

## Symptoms

Requests to the Service fail or time out, and the Service has no endpoints.

## Likely causes

1. The Service `selector` does not match the pods' labels (a typo or a renamed label).
2. Matching pods exist but none is Ready (failing readiness probe, crashing).
3. The Service is in a different namespace from the pods.

## Checks

```sh
kubectl get service <service> -n <namespace> -o json      # spec.selector
kubectl get endpointslices -n <namespace> -l kubernetes.io/service-name=<service>
kubectl get pods -n <namespace> --show-labels
kubectl get pods -n <namespace> -l <service-selector>     # does the selector match anything?
```

## Fixes

| Cause | Fix | Class |
| --- | --- | --- |
| selector does not match | correct the Service selector (or the pod labels) in the manifest, then `kubectl apply` | Change |
| pods not Ready | follow the runbook for the pods' problem (`crashloop-backoff`, `image-pull-errors`) | depends |
| wrong namespace | create the Service in the pods' namespace | Change |

Prefer fixing the manifest over `kubectl label` on running pods, which is lost on the next rollout.

## Verify

```sh
kubectl get endpointslices -n <namespace> -l kubernetes.io/service-name=<service>   # endpoints listed
```
