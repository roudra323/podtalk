---
name: pending-unschedulable
description: A pod stays Pending because no node can run it (FailedScheduling).
severity: warning
---

## Symptoms

The pod stays `Pending` with no node assigned, and Events show `FailedScheduling`.

## Likely causes

1. It requests more CPU or memory than any node has free.
2. A `nodeSelector`, affinity rule or taint excludes every node.
3. A PersistentVolumeClaim it needs is not bound.

## Checks

```sh
kubectl describe pod <pod> -n <namespace>          # Events: the scheduler's reason
kubectl get nodes
kubectl describe nodes                             # Allocatable and Allocated resources, Taints
kubectl get pvc -n <namespace>
```

The `FailedScheduling` message names the reason, for example `Insufficient cpu` or `node(s) had untolerated taint`.

## Fixes

| Cause | Fix | Class |
| --- | --- | --- |
| requests too large | lower `resources.requests` in the manifest to what the app needs, then `kubectl apply` | Change |
| selector, affinity or taint | correct the rule or add a toleration in the manifest, then `kubectl apply` | Change |
| unbound volume claim | fix the StorageClass or claim; see the claim's Events | Change |
| the cluster is simply full | add nodes; outside Podtalk | none |

## Verify

```sh
kubectl get pods -n <namespace> -l <selector> -o wide   # a node is assigned, status Running
```
