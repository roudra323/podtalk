# Changelog

All notable changes to Podtalk are recorded here. The format follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/).

Every pull request that changes behavior adds a line under **Unreleased**, in the right group: Added, Changed, Deprecated, Removed, Fixed or Security.

## [Unreleased]

### Added

- Project documentation: README, contributing guide, coding standards, safety model, architecture, configuration, evals, UI guidelines, roadmap, runbooks and architecture decision records.
- Agent instructions (`AGENTS.md`) and shared agent skills in `.agents/skills/`.
- Project base: the Go module, the `podtalk version` command, the web project, linters that enforce the package borders, and the `Makefile`.
- A demo with six broken Kubernetes workloads and one unhealthy Docker container (`make demo-up`).
- A CI workflow that lints, tests, builds and scans every pull request.
- Error codes, with an exit code for each kind of failure and a hint about what to try next.
- The `op.Operation` type, with a hash that approvals will be bound to and the equivalent `kubectl` or `docker` command for reads.
- Behavior sheets (`BEHAVIOR.md`) that say in plain English how settings, the safety gate, redaction, the audit log, cluster and Docker access and `podtalk scan` must behave.
- A step-by-step [build plan](docs/build-plan.md) and a `next-step` agent skill.
- Brand files for the Podtalk logo in `assets/brand/`.
