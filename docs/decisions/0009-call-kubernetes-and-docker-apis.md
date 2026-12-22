# 0009. Call the Kubernetes and Docker APIs instead of running kubectl and docker

- **Status:** Accepted
- **Date:** 2026-12-21

## Context

Podtalk could run the real `kubectl` and `docker` binaries or call the APIs they use. Running the binaries safely needs a long list of blocked flags (`--kubeconfig`, `--context`, `-H` and many more), an allow-listed child environment, output parsing, and care with exit codes such as `kubectl diff` returning 1 for "differences found". In Go, the official client libraries are first-class.

## Decision

Podtalk talks to Kubernetes with `k8s.io/client-go` (typed, dynamic and discovery clients) and to Docker with the official Engine API client, `github.com/moby/moby/client` (the old `github.com/docker/docker` module is deprecated). Tools produce typed `op.Operation` values; the safety gate classifies operations, not argument lists; only `internal/runner` performs them.

Every operation can print its `kubectl` or `docker` equivalent with `Equivalent()`, so users still learn the commands. That text is shown and audited, never executed. Podtalk starts no programs at run time, apart from credential plugins that the user's own kubeconfig names, which `client-go` runs to sign in.

Previews use server-side dry run (`dryRun=All`) and a diff computed in Go.

## Alternatives considered

- Run the binaries without a shell: familiar output and the user's own versions, but a large injection surface to police, and a dependency on both binaries being installed.
- Use the Docker Compose Go library for Compose: possible later; it is large, so Compose up and down are left out of v1.

## Consequences

No flag injection, no shell and no child processes to secure. Users do not need `kubectl` or `docker` installed for Podtalk itself (the demo scripts still use them). The equivalent command shown may differ slightly from what `kubectl` would send for complex verbs such as `drain`; each tool documents how it builds its operations. `docker compose up` and `down` are not in v1.
