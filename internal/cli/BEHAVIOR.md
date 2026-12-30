# How `podtalk scan` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

Rules for step 1.18 of the [build plan](../../docs/build-plan.md).

## What it is for

`podtalk scan` is one command that looks at your cluster and at Docker, and lists what is broken and why. It uses no AI, needs no API key and changes nothing.

- **It gets:** the flags `--context`, `--namespace` (`-n`), `--json` and `--no-color`.
- **It prints:** the findings, and ends with an exit code that a script can use.

## The main rule

**Never say "all is well" about something that was not checked.**

## What it looks like

```text
◆ kind-podtalk / all namespaces   Docker: orbstack   no AI used

● CRIT  demo / deployment/memory-hog   OOMKilled · limit 32Mi · 6 restarts · 1 of 1 pods
        cause     memory-limit-too-low (likely)
        evidence  killed 2s after its start, the limit is 32Mi
                  kubectl get pods memory-hog-58d4b-w7tnc -n demo
        runbook   runbooks/oom-killed.md

▲ WARN  demo / service/wrong-selector   no pods behind it
        cause     selector-matches-nothing (confirmed)
        evidence  it selects app=wrong-selektor, the pods have app=wrong-selector
                  kubectl get services wrong-selector -n demo
        runbook   runbooks/service-no-endpoints.md

7 critical · 4 warnings · 1 note      38 read operations in 2.1s
Next   open runbooks/oom-killed.md
```

The numbers are an example.

## What it does

| Rule | What must be true |
| --- | --- |
| SC1 | It reads the cluster and Docker at the same time, with at most 8 reads at once, so it is quick and does not flood the cluster. |
| SC2 | Every read goes through `runner`, with the safety gate and the audit log. |
| SC3 | It first reads the lists: pods, workloads, services, events, storage claims and nodes. More is read only for apps with a problem, and a few logs (rule PT5 in [the sheet for `analyzers`](../analyzers/BEHAVIOR.md#prompt-like-log-text-note)). |
| SC4 | `--namespace demo` limits the scan of the cluster to `demo`. A namespace that does not exist is a mistake (exit code 2), not "no problems". |
| SC26 | Without `--namespace`, it scans all namespaces your account may read, so it does not miss a problem next door. When your account may not list them all, it scans the current one and says so. |
| SC5 | It finds all twelve problems of the demo. |

## What it prints

| Rule | What must be true |
| --- | --- |
| SC6 | The first line shows the context, the namespace and the Docker engine, so you always know where you are. |
| SC7 | Each finding shows how bad it is, where, what, why, how sure, and the evidence with its command. |
| SC8 | The last lines show the totals and one useful next step. It never suggests a command that this version does not have. |
| SC9 | Without problems it says "No problems found" and what was checked. |
| SC10 | What could not be checked stands under "Not checked", with the reason, for example "secrets: not allowed for your account". |
| SC11 | Findings go to stdout. Progress and warnings go to stderr, and progress is shown only on a terminal. |
| SC27 | It shows only the commands that prove a finding, and the number of all reads. Every read is in the audit log. |

## With `--json`

| Rule | What must be true |
| --- | --- |
| SC12 | Stdout holds exactly one JSON document: the version of its shape, the context, the namespace, the findings, what was not checked, and the totals. |
| SC13 | No findings is an empty list `[]`, never `null`. |
| SC14 | When the scan cannot start, stdout stays empty and the error goes to stderr. |
| SC15 | It holds the same findings as the normal output, and it is redacted too. |

## The exit code

| Rule | What happened | Exit code |
| --- | --- | --- |
| SC16 | the scan is complete, and nothing is critical. Warnings and notes do not count | 0 |
| SC17 | at least one critical finding, also when something else could not be checked | 1 |
| SC18 | a wrong flag, setting, context or namespace | 2 |
| SC19 | nothing critical, but the cluster or Docker is set up and does not answer. The other one is still scanned and shown | 4 |
| SC20 | nothing critical, but a read ran into the time limit | 6 |
| SC21 | the audit log cannot be written. This stops the scan and wins over all others | 7 |
| SC22 | Ctrl+C. It stops within a second and prints no half result | 130, as other programs do |

Something your account may not read does not change the exit code; it stands under "Not checked". Many accounts in a CI system may not read everything.

## When only one is there

| Rule | What you have | What happens |
| --- | --- | --- |
| SC23 | only Docker, no kubeconfig | Docker is scanned. One line says that no cluster is set up. This is normal |
| SC24 | only a cluster, no Docker | the cluster is scanned. One line says that Docker was not found. This is normal |
| SC25 | neither | an error with the hint how to start one, exit code 4 |

Docker counts as "set up" when you chose an engine yourself (rules E1 to E3 in [the sheet for `docker`](../docker/BEHAVIOR.md)). When only Docker's default is left and nothing is there, it counts as "not there".

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | SC9, SC13, SC23 to SC26 |
| Is something unknown? | SC4, SC18 |
| Is something very long? | SC1, SC10 |
| Is something oddly written? | `render` makes every text safe |
| Does order or repetition matter? | the order of the findings, rule F3 of `analyzers` |
| Do two things combine? | SC17, SC19 to SC21 |
| Can it fail halfway? | SC10, SC19 to SC22 |
| Is someone trying to trick us? | SC2, SC11, SC15 |

## Not its job

- **Finding the problems.** `analyzers` does that.
- **Asking an AI.** The flag `--insight` comes with step 1.29.
- **Fixing.** Plans for a fix come in M2.
- **Watching.** It looks once and ends.
