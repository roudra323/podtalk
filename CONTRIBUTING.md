# Contributing to Podtalk

Thanks for helping. This guide covers setup, the workflow, and what a pull request needs before it can merge. The detailed coding rules are in [docs/coding-standards.md](docs/coding-standards.md).

By contributing, you agree that your contribution is licensed under the project's [MIT license](LICENSE), and you follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Before you start

- **Small fixes** (typos, docs, an obvious bug): open a pull request directly.
- **Anything bigger** (a new tool, a new feature, a change to the safety model): open an issue first so we can agree on the approach before you write code.
- **Security problems:** do not open an issue. Follow [SECURITY.md](SECURITY.md).

Issues labelled `good first issue` are a good place to begin. The [build plan](docs/build-plan.md) lists the next steps in order.

## Set up your machine

You need:

| Tool | Version |
| --- | --- |
| Go | 1.26 or later; 1.27 recommended |
| golangci-lint | v2 |
| make | GNU make (on Windows, use Git Bash or WSL) |
| Node.js and pnpm | Node 24 or later (26 LTS in `.nvmrc`), pnpm via `corepack enable`; only needed to build or change the web UI |
| Docker | a running engine (Docker Desktop, OrbStack, Colima or Docker Engine) |
| kind and kubectl | to create and inspect the local demo cluster |
| A model | a Gemini API key, or Ollama with `qwen3:8b` pulled |

```sh
git clone https://github.com/roudra323/podtalk.git
cd podtalk
mkdir -p ~/.podtalk
cp -n .env.example ~/.podtalk/.env    # then add your key
chmod 600 ~/.podtalk/.env
make tools
make demo-up
```

Check everything works:

```sh
make lint test build
./bin/podtalk version
```

## Workflow

1. Create a branch from `main`: `feat/rollout-status-tool`, `fix/cli-no-color`, `docs/safety-model`.
2. Make a focused change with tests. Keep unrelated refactors out.
3. Run `make lint test` locally.
4. Commit using [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/).
5. Push and open a pull request using the template.
6. Address review comments with new commits; do not force-push during review.
7. A maintainer squash-merges when checks pass and the review is approved. While the project has a single maintainer, their own pull requests are merged after checks pass and the safety checklist is complete (see [coding standards](docs/coding-standards.md)).

### Commit messages

```
<type>(<scope>): <summary in the imperative, under 72 characters>

<optional body: what and why, wrapped at 72 characters>
```

| Type | Use for |
| --- | --- |
| `feat` | a new feature |
| `fix` | a bug fix |
| `docs` | documentation only |
| `test` | tests only |
| `refactor` | code change that neither fixes a bug nor adds a feature |
| `perf` | performance |
| `build`, `ci` | build system or CI |
| `chore` | anything else, including dependency updates (`chore(deps): …`) |

Scopes: `agent`, `tools`, `safety`, `runner`, `kube`, `docker`, `cli`, `tui`, `server`, `web`, `evals`, `demo`, `docs`, `ci`, `deps`. A breaking change adds `!` after the scope and a `BREAKING CHANGE:` footer.

## What every pull request needs

- [ ] `make lint test` passes.
- [ ] New or changed behavior has tests.
- [ ] Any new operation is in the classifier with tests (see [adding a tool](docs/adding-a-tool.md)).
- [ ] Docs are updated where behavior, commands, configuration or safety changed.
- [ ] `CHANGELOG.md` has a line under Unreleased (not needed for docs-only or test-only changes).
- [ ] No secrets, kubeconfig files, real cluster names or real logs in the diff.
- [ ] New dependencies are explained in the description.

Pull requests that touch the safety gate, approvals, the runner, plan mode, redaction, anonymization, configuration loading or the server need a second look from a maintainer and must not lower test coverage of those files.

## Reviews

Reviewers check correctness, safety, tests, readability and docs, in that order. Comment on the code, not the person. Prefix optional suggestions with "nit:". If you disagree with a review comment, say why; the goal is the best result, not winning.

Aim for pull requests under about 400 changed lines. Large changes are easier to review as a series.

## Using AI coding agents

You are welcome to use coding agents. The repository's agent instructions are in [AGENTS.md](AGENTS.md) and shared skills in `.agents/skills/`. Claude Code loads skills through the committed `.claude/skills` link; on Windows, run `git config --global core.symlinks true` (with Developer Mode on) before cloning, or run `scripts/link-agent-skills.sh` afterwards. You are responsible for every line you submit: read it, test it, and be ready to explain it. Do not commit agent scratch files.

## Releases

Maintainers release from `main` by pushing a `vX.Y.Z` tag; GoReleaser builds the binaries and the Homebrew cask. The version follows [Semantic Versioning](https://semver.org/); before 1.0, minor versions may include breaking changes, listed in the changelog.
