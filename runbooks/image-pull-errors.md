---
name: image-pull-errors
description: A pod's container image cannot be pulled (ImagePullBackOff or ErrImagePull).
severity: critical
---

## Symptoms

The pod status is `ImagePullBackOff` or `ErrImagePull`, the container never starts, and Ready stays `0/1`.

## Likely causes

1. The image tag does not exist (a typo or a tag that was never pushed).
2. The image name or registry is wrong.
3. The image is private and the pod has no `imagePullSecrets`, or the secret is wrong.
4. The node cannot reach the registry, or the registry rate-limited the pull.

## Checks

```sh
kubectl describe pod <pod> -n <namespace>          # Events show the exact pull error
kubectl get events -n <namespace> --field-selector involvedObject.name=<pod>
kubectl get deployment <deployment> -n <namespace> -o json   # the image currently requested
kubectl rollout history deployment/<deployment> -n <namespace>
```

Read the pull error in Events: `not found` or `manifest unknown` means a bad tag or name; `unauthorized` or `denied` means credentials; `timeout` or `no such host` means the network or registry.

## Fixes

| Cause | Fix | Class |
| --- | --- | --- |
| bad tag or name | `kubectl set image deployment/<deployment> <container>=<image>:<tag-that-exists> -n <namespace>` | Change |
| a recent change broke it | `kubectl rollout undo deployment/<deployment> -n <namespace>` | Change |
| missing pull secret | add `imagePullSecrets` to the pod spec in the manifest, then `kubectl apply` | Change |
| network or rate limit | wait and retry, or use a mirror; nothing to change in the cluster | none |

Never guess a tag the user has not confirmed exists. Offer it as an editable value in the plan.

## Verify

```sh
kubectl rollout status deployment/<deployment> -n <namespace> --timeout=60s
kubectl get pods -n <namespace> -l <selector>      # Running, Ready 1/1
```
