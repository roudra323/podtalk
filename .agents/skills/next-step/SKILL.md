---
name: next-step
description: Build the next step of docs/build-plan.md, from reading it to ticking it off. Use when asked to continue the project, do the next step, or work on a numbered step such as 1.6.
---

# Build the next step

1. Read `docs/build-plan.md`: the step named by the user, or the one after **Next step**. Read its **Done when**, the documents it links to, and the Notes.
2. Check the base is healthy before you change it: `make lint test`. If it fails, stop and report that first.
3. Tell the user in a few sentences what you will build and how you will prove it works. If something in the step is unclear or would break a hard rule in `AGENTS.md`, ask before writing code.
4. Decide the behavior before writing code, as described in `docs/coding-standards.md` (Decide the behavior first).
   - **For a step marked 🔒:** read `docs/safety-model.md`, then write `BEHAVIOR.md` next to the code, with the dangerous variants and your open questions. Stop and wait until the user approves it. When the Notes of the build plan say that its sheet is approved, use that sheet as it is.
   - **For any other step:** a few lines on what must happen and what must not are enough. Put them in the message from step 3.
5. Write the tests from that description, and run them before the code exists: they must fail. For a step marked 🔒, start a separate agent for this, in a scratch folder with only the sheet, the types and a stand-in for the function. Tell it not to look for the code, not to invent rules, and to report every case the sheet does not decide. If you cannot start one, write the tests yourself before the code, and say so in your report.
6. Build only this step. Never change a test to make it pass; if one looks wrong, settle it in the sheet with the user. For a new tool, use the `add-tool` skill.
7. For a step marked 🔒, break a scratch copy of the code on purpose, one small mistake at a time. If the tests miss one, add the missing test, or ask about the missing rule.
8. Run `make lint test` until it passes, without weakening a check. Then try the real thing as a user would, when there is something to run.
9. Compare the result with **Done when**, one condition at a time. If one is not met, the step is not done: say so, and do not tick it.
10. Tick the step, move **Next step**, update Notes, the affected docs and `CHANGELOG.md`.
11. Stop and report: what was built, what was checked and how, what the tests found, and what is still open. Do not start the following step, and do not commit unless the user asks.
