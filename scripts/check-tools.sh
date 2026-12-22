#!/usr/bin/env sh
# Checks that the tools needed to work on Podtalk are installed. Changes nothing.
set -eu

missing=0

check() {
  name=$1
  hint=$2
  if command -v "$name" >/dev/null 2>&1; then
    echo "ok       $name"
  else
    echo "MISSING  $name: $hint"
    missing=1
  fi
}

check go "install Go 1.26 or later from https://go.dev/dl/"
check node "install Node.js 24 or later, for example with nvm install"
check pnpm "run: corepack enable"
check golangci-lint "install v2: https://golangci-lint.run/docs/welcome/install/"
check govulncheck "run: go install golang.org/x/vuln/cmd/govulncheck@latest"
check docker "install Docker Desktop, OrbStack, Colima or Docker Engine"
check kind "install it from https://kind.sigs.k8s.io/"
check kubectl "install it from https://kubernetes.io/docs/tasks/tools/"

if command -v node >/dev/null 2>&1; then
  node_major=$(node -p 'process.versions.node.split(".")[0]')
  if [ "$node_major" -lt 24 ]; then
    echo "TOO OLD  node $node_major: the web UI needs Node.js 24 or later"
    missing=1
  fi
fi

if command -v docker >/dev/null 2>&1 && ! docker info >/dev/null 2>&1; then
  echo "STOPPED  docker: start the Docker engine before make demo-up"
fi

exit "$missing"
