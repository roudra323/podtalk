# 0011. Every cause needs evidence, and AI insight is optional

- **Status:** Accepted
- **Date:** 2026-12-22

## Context

An error name such as `CrashLoopBackOff` is a symptom. The cause can be a missing variable, a wrong command, too little memory or a failing probe. A model that sees only the error name guesses, and a model can also name the right cause without having checked it. Users need to know what is proven and what is not. They also need a useful answer without a model, without a network and without cost.

## Decision

- **Rules come first.** Each analyzer finds a symptom, collects evidence, and tests a list of possible causes against it. The causes are Go code in `internal/analyzers`, not a data file, so the compiler and the tests check them.
- **Rules decide the certainty:** `confirmed`, `likely` or `unknown`. A match on log text alone is never `confirmed`, because every application logs differently.
- **AI insight is off by default.** The user turns it on with `--insight`, the **Explain** button or their own settings. A project file can only turn it off.
- **AI insight only reads.** It uses the normal agent loop with the change tools left out, and the normal step limit for each finding.
- **AI insight must show its evidence.** Its certainty is never higher than `likely`. Each claim names evidence that Podtalk collected; code checks that the evidence exists, and shows the claim as `unknown` when it does not.

## Alternatives considered

- A dictionary from error name to explanation: simple, but it cannot tell causes apart.
- Send all logs and objects to a model: flexible, but slow, costly, less private, and hard to test.
- AI insight on by default: fewer steps for the user, but it sends cluster data to a provider without a clear choice, and makes `podtalk scan` depend on a network.

## Consequences

`podtalk scan` stays fast, free and usable in CI. Each new cause needs a rule, a fixture that confirms it, one that rules it out, and a runbook entry, so the catalog grows slowly. Some problems stay `unknown` until a rule or the insight explains them, and Podtalk says so.
