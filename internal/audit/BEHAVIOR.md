# How `audit` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

Rules for step 1.8 of the [build plan](../../docs/build-plan.md).

## What it is for

Podtalk writes down every operation, like the flight recorder of a plane. When you wonder later what happened to your cluster, the answer is in `~/.podtalk`, in one file for each month, such as `audit-2027-01.jsonl`.

- **It gets:** what is about to run, and later how it ended.
- **It writes:** one line before the operation and one line after it.

## The main rule

**If Podtalk cannot write it down, Podtalk does not do it.**

## What is written

| Rule | Line | What it holds |
| --- | --- | --- |
| L1 | **start**, before the operation runs | a random ID, the time, the session, the system, the context or Docker address, the namespace, the action, group, version, resource, name and options, the equivalent command, the class, and the approval |
| L2 | **result**, after it ends | the same ID, the time, `ok` or an error code, how long it took, how much came back, and whether it was cut |
| L3 | a refused operation | a start line with the class `blocked` and the approval `refused`. No result line, because nothing ran |

A start line without a result line means that Podtalk stopped halfway.

## Always true

| Rule | What must be true |
| --- | --- |
| L4 | A file only grows. Podtalk never changes or removes a line. |
| L5 | Only you can read the file (`0600`) and its folder (`0700`). When the file is more open than that, Podtalk closes it first. |
| L6 | Each line is one complete JSON object. A line break inside a name cannot start a new line. |
| L7 | Two Podtalks at the same time never mix their lines. |
| L8 | When the last line is broken, because the computer stopped in the middle, the next line starts on a new line. |
| L9 | Times are in UTC with milliseconds. |
| L10 | A part longer than 1,000 characters is cut, and the line says so. A blocked operation can contain anything. |
| L17 | Each month has its own file, named after the month in UTC. Podtalk never deletes one; you can remove old months yourself. A result line goes into the same file as its start line, also when a new month began in between. |

## Never written

| Rule | What | Why |
| --- | --- | --- |
| L11 | a secret: options and the command are redacted first | the log lives longer than the terminal window |
| L12 | the hash of an operation | it can help someone guess a password. See `Hash()` in [the sheet for `op`](../op/BEHAVIOR.md#hash) |
| L13 | what came back, the content of a change, your question, or the model's answer | the log says what was done, not what was seen |

The log does contain the real names of your pods and namespaces. It stays on your computer.

## When something goes wrong

| Rule | What happens | Then |
| --- | --- | --- |
| L14 | the start line cannot be written: the disk is full, no permission, or the file is not an ordinary file | the operation does not run. The error is `AUDIT_WRITE_FAILED`, exit code 7 |
| L15 | the result line cannot be written | the operation has already run, and the message says so. The same error, and nothing more runs |
| L16 | the folder does not exist | Podtalk creates it |

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | L16. An empty field is left out |
| Is something unknown? | L3 |
| Is something very long? | L10, L17 |
| Is something oddly written? | L6 |
| Does order or repetition matter? | L1 before L2, always |
| Do two things combine? | L7 |
| Can it fail halfway? | L8, L14, L15 |
| Is someone trying to trick us? | L6, L10, L14 |

## Not its job

- **Protecting the file from you.** Anyone who can use your account can change it.
- **Showing the log.** The web UI does that later.
- **Deciding what may run.** It only writes down what was decided.
