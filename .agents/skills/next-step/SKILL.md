---
name: next-step
description: Build the next step of docs/build-plan.md, from reading it to ticking it off. Use when asked to continue the project, do the next step, or work on a numbered step such as 1.6.
---

# Build the next step

1. Read `docs/build-plan.md`: the step named by the user, or the one after **Next step**. Read its **Done when**, the documents it links to, and the Notes.
2. Check the base is healthy before you change it: `make lint test`. If it fails, stop and report that first.
3. Tell the user in a few sentences what you will build and how you will prove it works. If something in the step is unclear or would break a hard rule in `AGENTS.md`, ask before writing code.
4. Build only this step. Write the tests with the code. For a step marked 🔒, read `docs/safety-model.md` first and test the dangerous variants. For a new tool, use the `add-tool` skill.
5. Run `make lint test` until it passes, without weakening a check. Then try the real thing as a user would, when there is something to run.
6. Compare the result with **Done when**, one condition at a time. If one is not met, the step is not done: say so, and do not tick it.
7. Tick the step, move **Next step**, update Notes, the affected docs and `CHANGELOG.md`.
8. Stop and report: what was built, what was checked and how, and what is still open. Do not start the following step, and do not commit unless the user asks.
