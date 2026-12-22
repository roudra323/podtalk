#!/usr/bin/env sh
# Deletes the kind-podtalk cluster and the Docker demo. Touches nothing else.
set -eu

cd "$(dirname "$0")/.."

docker compose --file demo/docker/compose.yaml down --volumes
kind delete cluster --name podtalk
