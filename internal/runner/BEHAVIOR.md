# How `runner` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

Rules for step 1.11 of the [build plan](../../docs/build-plan.md). They cover reads; changes are added in step 2.4.

## What it is for

`runner` is the only door to a cluster or to Docker. Every operation goes through it, and it never skips a check.

- **It gets:** one operation and the settings.
- **It returns:** a redacted answer, or an error with a clear reason.

## The main rule

**The checks always run, in the same order. When one fails, nothing after it happens.**

## The order

| Rule | Step | When it fails |
| --- | --- | --- |
| X1 | 1. Ask the safety gate. | The refusal is written to the audit log, and the answer is `OPERATION_BLOCKED`. The cluster and Docker are not contacted |
| X2 | 2. Write the start line of the audit log. | The operation does not run |
| X3 | 3. Perform the operation, with the time limit. | The error goes on to step 6 |
| X4 | 4. Hide secrets, before anything is cut. | |
| X5 | 5. Cut a text that is too long. | |
| X6 | 6. Write the result line, also after an error, a timeout or Ctrl+C. | The answer says that the operation ran but was not recorded, and nothing more runs |

## Always true

| Rule | What must be true |
| --- | --- |
| X7 | An operation that is not a read never runs in M1. |
| X8 | What comes out is always redacted: text, objects and error messages. |
| X9 | A connection is made only when it is needed. Scanning Docker works without a kubeconfig, and the other way round. |
| X10 | It does not try again by itself. A failed read is reported, not hidden. |
| X11 | Several operations can run at the same time. Each one has its own lines in the log. |
| X12 | The answer also holds the equivalent command, how long it took, and whether something was cut. |
| X13 | It never changes the operation it was given. |

## How much comes back

| Rule | What | Limit |
| --- | --- | --- |
| X14 | text for people and models, such as a log | `maxOutputBytes`. The newest part of a log is kept. The cut is between two lines, and the answer says that it was cut |
| X15 | objects for the rules of `podtalk scan` | never cut in the middle, because a missing half would hide a problem. The limit is 5,000 objects of one kind (rule K8 of `kube`), and the scan says when it was reached |

`runner` reads a little more than the limit before it hides secrets, so that a secret at the edge is still recognized.

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | an empty answer is a normal answer. An empty operation is blocked (X1) |
| Is something unknown? | X1, X7 |
| Is something very long? | X14, X15 |
| Is something oddly written? | X1 |
| Does order or repetition matter? | X1 to X6, X10 |
| Do two things combine? | X11 |
| Can it fail halfway? | X3, X6 |
| Is someone trying to trick us? | X1, X4, X8 |

## Not its job

- **Choosing what to read.** The tools and the analyzers build the operations.
- **Asking for approval.** `approval` does that in M2.
- **Hiding names from the model.** Anonymization does that later on the way to the model.
- **Showing anything.** The front ends do that.
