# How `kube` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

Rules for step 1.9 of the [build plan](../../docs/build-plan.md).

## What it is for

`kube` talks to one Kubernetes cluster. It reads objects and logs, and removes the values of Secrets before anyone else sees them.

- **It gets:** your kubeconfig, the context for this run, and operations that already passed the safety gate.
- **It returns:** objects or log text, or an error with a clear reason.

## The main rule

**One run talks to one cluster, and it only reads. A Secret's value never leaves this package.**

## Choosing the cluster

| Rule | What must be true |
| --- | --- |
| K1 | The kubeconfig is found the way `kubectl` finds it: the files in `KUBECONFIG`, or else `~/.kube/config`. |
| K2 | The context is the one from `--context`, or else the current one. It is chosen once. When another program changes the current context later, this run stays where it is. |
| K3 | An unknown context is a mistake (exit code 2). The message lists the contexts that exist. |
| K4 | Without a kubeconfig or a current context, the answer is "no cluster is set up". Podtalk never tries `localhost:8080` or the cluster it may run inside, as other tools do. |
| K5 | It signs in exactly as the context says, also when the context says to act as another user. Nothing else can choose an account. |
| K6 | The namespace is the one from `--namespace`, or else the one in the context, or else `default`. |

## Reading

| Rule | What must be true |
| --- | --- |
| K7 | It can list, get and read a log. Every request that leaves is a `GET`. Any other kind is stopped here, even if a mistake elsewhere asked for it, until a later step adds a rule for it. |
| K8 | A long list is read page by page until it is complete. It stops at 5,000 objects of one kind and then says that there are more. A list that is not complete never looks complete. |
| K9 | When a page fails, the whole list fails. Half a list is not returned as if it were everything. |
| K10 | A log is read once, for one named container, with a limit on lines and size. It never waits for new lines. |
| K11 | Every request stops when the time limit is reached or when you press Ctrl+C. |
| K12 | Several reads can run at the same time. |

## What is removed

| Rule | What | Why |
| --- | --- | --- |
| K13 | from a Secret, everything except its name, namespace, labels, type, age, and the name and size of each key | only what is on this list gets out, so a new field in Kubernetes cannot leak |
| K14 | the same for a Secret inside a list, and in every version of the API | one forgotten way is enough to leak |
| K15 | the note `last-applied-configuration` on every object | `kubectl apply` puts a copy of the whole object there, values included |
| K16 | the bookkeeping in `managedFields` | long, and useless for a reader |

## When something goes wrong

| Rule | What happened | What it returns |
| --- | --- | --- |
| K17 | the cluster does not answer, or signing in fails | `CLUSTER_UNREACHABLE`, with a hint such as "is the cluster running?" |
| K18 | your account may not read this | `OPERATION_FAILED`, "not allowed". **Never "does not exist"**: a wrong "it is missing" leads to a wrong diagnosis |
| K19 | the object does not exist | "does not exist", as its own kind of answer, because it can be the proof we look for |
| K20 | the cluster does not know this kind of object, for example usage figures without metrics-server | "not available on this cluster" |
| K21 | the time limit | `TIMEOUT` |
| K22 | any error | the message never contains a token, a password or the full answer of the server. The Kubernetes library's own messages do not reach the screen |

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | K4, K6, K19. An empty list is a normal answer |
| Is something unknown? | K3, K20 |
| Is something very long? | K8, K10 |
| Is something oddly written? | the safety gate stops odd names, and the Kubernetes library refuses `/`, `%` and `..` in a name again |
| Does order or repetition matter? | K2 |
| Do two things combine? | K12, K14 |
| Can it fail halfway? | K9, K11 |
| Is someone trying to trick us? | K2, K5, K7, K13 to K15, K22 |

## Not its job

- **Deciding whether an operation may run.** The safety gate does that, and only `runner` may use `kube`.
- **Hiding passwords in logs and other objects.** `Redact()` does that next.
- **Starting programs.** There is one exception: your kubeconfig can name a sign-in program, as Google and Amazon clusters need. The Kubernetes library runs it.
- **Changing anything.** That comes in M2.
