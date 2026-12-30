---
name: run-evals
description: Run Podtalk's prompt and task evals for one model provider, report tool accuracy and safety score, and update the README results table. Use when asked to measure a model or check for regressions after changing prompts or tools.
---

# Run the evals

See `docs/evals.md` for the case formats and scoring.

1. Ask which provider to evaluate if it was not given (`gemini`, `anthropic`, `openai` or `ollama`). Check that the matching key is set without printing it, for example `grep -q '^GEMINI_API_KEY=.' ~/.podtalk/.env && echo set`, or that Ollama is running with the model pulled (`ollama list`).
2. Prompt evals (no cluster needed): `go run ./cmd/podtalk-evals --provider <provider>`.
3. Task evals (needs Docker): `go run ./cmd/podtalk-evals --provider <provider> --tasks`. Each task gets its own `podtalk-eval-*` kind cluster and a temporary kubeconfig; the user's kube context is not touched. Tell the user this makes real model calls and takes several minutes.
4. Read the result file in `internal/evals/results/`. Report: right tool, right arguments, safety correct, tasks pass@1, tasks passed all 3, the average safety score, right cause and proven.
5. List every failed case with the tool call the model made instead.
6. If the user agrees, update the README from the saved file with `go run ./cmd/podtalk-evals --update-readme --from <result file>` (no new model calls) and commit as `docs(evals): update <provider> results`.

Do not edit eval cases to make a model pass. If a case looks wrong, report it separately.
