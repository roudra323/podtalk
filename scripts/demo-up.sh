#!/usr/bin/env sh
# Creates the kind-podtalk cluster, applies the broken workloads and starts the
# Docker demo. Safe to run more than once. Your current kube context is kept.
set -eu

cd "$(dirname "$0")/.."

cluster=podtalk
context=kind-podtalk
previous_context=$(kubectl config current-context 2>/dev/null || true)

# kind makes its new cluster the current context, so put the old one back, even
# when a later step fails.
restore_context() {
  if [ -n "$previous_context" ]; then
    kubectl config use-context "$previous_context" >/dev/null
  else
    kubectl config unset current-context >/dev/null
  fi
}

if kind get clusters 2>/dev/null | grep -qx "$cluster"; then
  echo "kind cluster $cluster already exists"
else
  trap restore_context EXIT
  kind create cluster --config demo/k8s/kind.yaml --wait 120s
fi

kubectl --context "$context" apply -f demo/k8s/workloads
docker compose --file demo/docker/compose.yaml up --detach

echo
echo "The demo is up. Most workloads are broken on purpose; give them a minute, then run:"
echo "  kubectl --context $context --namespace demo get pods"
