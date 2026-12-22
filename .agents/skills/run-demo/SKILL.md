---
name: run-demo
description: Create the local kind-podtalk demo cluster with broken workloads and run Podtalk against it. Use to reproduce a bug, check a change end to end, or record a demo.
---

# Run the Podtalk demo

1. Check the tools are present: `go version`, `docker info`, `kind version`, `kubectl version --client`. Stop and report any that are missing.
2. Build Podtalk: `make build`. This builds the web UI and `./bin/podtalk`.
3. Create the cluster and workloads: `make demo-up`. This creates the kind cluster `podtalk` (context `kind-podtalk`), applies `demo/k8s/` into the `demo` namespace, and starts the `postgres-dev` compose project from `demo/docker/`. kind switches the current kube context when it creates a cluster; `make demo-up` switches it back to what it was before.
4. Wait for the workloads: `kubectl get pods -n demo --context kind-podtalk` and `docker compose -p postgres-dev ps`. Expect one workload for each file in `demo/k8s/workloads/` (apart from the namespace), and `postgres-dev` in Docker with a failing health check. Most are broken on purpose.
5. Run the scan: `./bin/podtalk scan --context kind-podtalk -n demo`. It should report the problem named in the "Expected finding" comment at the top of each demo file.
6. Ask a question: `./bin/podtalk "why is crashy crashing?" --context kind-podtalk -n demo`.
7. For a change, ask for a fix and stop at the approval prompt. Hand the approval to the user: ask them to run the same command in their own terminal and answer it. Never answer an approval prompt yourself, never fake a TTY, and never approve on another context.
8. For the web UI, run `./bin/podtalk ui --context kind-podtalk -n demo` and tell the user to open the printed address. Approvals in the browser are the user's to give.
9. When finished: `make demo-down`.

Only ever use the `kind-podtalk` context. If `kubectl config current-context` is anything else, pass `--context kind-podtalk` on every command and do not switch the user's default context.
