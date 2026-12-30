# How `op` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

- [`Hash()`](#hash): the fingerprint that approvals are bound to. Rules H1 to H16.
- [`Equivalent()`](#equivalent): the command a person would type. Rules A, K, D and N.

## `Hash()`

### What it is for

When you approve a change, Podtalk remembers the operation's hash: a short fingerprint of everything in it. Just before the change runs, Podtalk makes the hash again. If the two differ, something changed after you said yes, and the change does not run.

- **It gets:** one operation, with all its parts: the system, action, group, version, resource, namespace, name, options and content.
- **It returns:** 64 characters, such as `9f86d081…`.

### The main rule

**Two operations have the same hash only when they ask for exactly the same thing. When in doubt, they are different.**

Being asked twice is a small problem. Running something you did not approve is a big one.

### Always true

| Rule | What must be true |
| --- | --- |
| H1 | The same operation always gives the same hash, however often it is made, and whatever order its options are in. Two operations built separately from the same values have the same hash. |
| H2 | A change to any one part gives another hash, except for the two cases in H16. This includes a part that is added to `Operation` later. |
| H3 | The hash is always 64 characters, each a digit or a small letter from `a` to `f`, even for an empty operation. |
| H4 | It uses SHA-256, so nobody can build a second operation with the same hash. A test can check only the length; the reviewer checks this in the code. |
| H5 | The whole operation counts, however long it is. In a very long content, a change to the last character gives another hash. |
| H6 | It only reads the operation. It changes nothing, runs nothing and contacts nothing. |
| H7 | It never crashes and never refuses. An operation that is unknown, wrong or empty gets a hash too. |

### Must have different hashes

| Rule | One operation | The other | Why |
| --- | --- | --- | --- |
| H8 | namespace `demo`, name `checkout` | namespace `democheck`, name `out` | the letters are the same, but they moved from one part to the next |
| H9 | name `web`, option `force=true` | name `web,force=true`, no options | a value must not be able to imitate another part |
| H10 | options `replicas=1` and `limit=2` | options `replicas=2` and `limit=1` | each value belongs to its own option |
| H11 | an option `force` with an empty value | no option `force` | Kubernetes can treat them differently |
| H12 | name `web` | name `Web`, or `web` with a space after it | nothing is tidied up before the hash is made |
| H13 | `a` from our alphabet | the Cyrillic `а`, which looks the same | they are different names, even if you cannot see it |
| H14 | a name with one broken byte | the same name with another broken byte | many programs replace both with the same symbol `�`, which would hide the difference |
| H15 | content `{"replicas":1}` | content `{"replicas": 1}` | the meaning is the same, but comparing meaning can go wrong; asking again is harmless |

### Must have the same hash

| Rule | One operation | The other | Why |
| --- | --- | --- | --- |
| H16 | no options, or no content | an empty list of options, or empty content | both ask for the same thing, and only the code can tell them apart |

### Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | H3, H11, H16 |
| Is something unknown? | H7 |
| Is something very long? | H5 |
| Is something oddly written? | H12, H13, H14, H15 |
| Does order or repetition matter? | H1 |
| Do two things combine? | H8, H9, H10 |
| Can it fail halfway? | No. It only reads and calculates (H6, H7) |
| Is someone trying to trick us? | H4, H8, H9, H13, H14 |

### Not its job

- **Comparing.** `approval` keeps the hash, and `runner` makes it again just before the change runs.
- **Naming the cluster.** An operation does not say which cluster it is for, so the same operation has the same hash on every cluster. The approval must remember the cluster too.
- **Noticing changes in the cluster.** If someone replaces the object after you approved, the hash stays the same. The approval must remember which object it was for.
- **Plans.** A plan has several operations, and their order matters. The approval covers that.
- **Deciding whether an operation is allowed.** The safety gate does that.
- **Hiding secrets.** Someone who has the hash and knows the rest of the operation can find a short password by trying many. So a hash needs the same care as the operation itself, and the audit log never contains one. The log links its lines by a random ID.
- **Staying the same in another version of Podtalk.** An approval ends when Podtalk stops, so two hashes are only compared within one run. A later version may add a part to `Operation`, and then every hash changes.

## `Equivalent()`

### What it is for

Podtalk talks to Kubernetes and Docker directly, without running `kubectl` or `docker`. `Equivalent()` takes one operation and returns the command a person would type to do the same thing. People read it to learn the command and to check what Podtalk did.

- **It gets:** one operation (the action, the resource, the namespace, the name and the options).
- **It returns:** one command as text, or nothing.

#### How an operation is written

| What it does | Action (`Verb`) | Resource | Options it can have |
| --- | --- | --- | --- |
| list Kubernetes objects | `list` | such as `pods` | `labelSelector`, `fieldSelector` |
| get one Kubernetes object | `get` | such as `pods` | none |
| read the log of a pod | `get` | `pods` | `subresource` set to `log`, `container`, `previous`, `tailLines` |
| list containers | `container.list` | `containers` | `all` |
| inspect a container | `container.inspect` | `containers` | none |
| read the log of a container | `container.logs` | `containers` | `tail` |
| read the resource use of a container | `container.stats` | `containers` | none |
| list images | `image.list` | `images` | `all`, always set to `true` |

### The main rule

**The command must ask for exactly what the operation asks for. If that is not possible, show nothing.**

A missing command is a small problem. A wrong command is a big one, because someone may trust it.

### Always true

| Rule | What must be true |
| --- | --- |
| A1 | The same operation always gives the same text, whatever order its options are in. Their flags come last, in alphabetical order. |
| A2 | Two different operations never give the same command. |
| A3 | The command is one line of ordinary visible characters (English letters, digits, common symbols and spaces). |
| A4 | It is safe to paste into `sh`, `bash` or `zsh`: it starts one command, and every value stays plain text. A word that a shell could misread is put in single quotes as a whole, such as `'--selector=app in (web, api)'`. |
| A5 | Nothing is cut or shortened. A very long name is shown in full. |
| A6 | It only reads the operation. It changes nothing, runs nothing and contacts nothing. |
| A7 | It never crashes. Input it does not understand gives nothing. |

### Kubernetes

| Rule | The operation | The command |
| --- | --- | --- |
| K1 | list pods in `demo` | `kubectl get pods -n demo` |
| K2 | get the pod `web` in `demo` | `kubectl get pods web -n demo` |
| K3 | read the log of the container `app` in the pod `web` in `demo` | `kubectl logs web -n demo --container=app` |
| K4 | the same, but for the previous run and only the last 50 lines | `kubectl logs web -n demo --container=app --previous=true --tail=50` |
| K5 | list pods with the label `app=web` that have failed | `kubectl get pods -n demo --field-selector=status.phase=Failed --selector=app=web` |
| K6 | list a common resource | its short name, such as `kubectl get deployments -n demo` |
| K7 | list any other resource, or another version of a common one | its full name, such as `kubectl get certificates.v1.cert-manager.io -n demo` |
| K8 | list a custom resource that shares a common name, such as `nodes` in the group `example.com` | its full name: `kubectl get nodes.v1.example.com -n demo` |

**Common resources** are the ones people use every day, at version `v1`:

| Group | In a namespace | For the whole cluster |
| --- | --- | --- |
| none (core) | pods, services, endpoints, configmaps, secrets, events, serviceaccounts, persistentvolumeclaims, limitranges, resourcequotas | nodes, namespaces, persistentvolumes |
| `apps` | deployments, replicasets, statefulsets, daemonsets | |
| `batch` | jobs, cronjobs | |
| `networking.k8s.io` | ingresses, networkpolicies | |
| `discovery.k8s.io` | endpointslices | |
| `storage.k8s.io` | | storageclasses |
| `rbac.authorization.k8s.io` | | clusterroles, clusterrolebindings |

**A full name** is `resource.version.group`, so all three are needed:

- The resource, and each part of the group between its dots, has only lower-case letters, digits and dashes. It does not start or end with a dash, and a resource starts with a letter.
- The version looks like `v1` or `v1beta1`.

#### The namespace

Without a namespace, `kubectl` uses your current one, but the Kubernetes API does not. This table covers every combination.

| Rule | The operation | With a namespace | Without a namespace |
| --- | --- | --- | --- |
| K9 | list something that lives in a namespace | `-n demo` | `--all-namespaces` |
| K10 | list something for the whole cluster | nothing | no flag: `kubectl get nodes` |
| K11 | list any resource that is not common | `-n demo` | `--all-namespaces` |
| K12 | get one thing, or a log, that lives in a namespace | `-n demo` | nothing |
| K13 | get one thing for the whole cluster | nothing | no flag: `kubectl get nodes worker-1` |
| K14 | get one thing of any resource that is not common | `-n demo` | nothing, because we cannot tell whether it needs a namespace |

### Docker

| Rule | The operation | The command |
| --- | --- | --- |
| D1 | list containers, including stopped ones | `docker ps --all=true` |
| D2 | list all images | `docker images --all=true` |
| D3 | inspect the container `postgres-dev` | `docker container inspect postgres-dev` |
| D4 | read its last 50 log lines | `docker logs postgres-dev --tail=50` |
| D5 | read its resource use once | `docker stats --no-stream postgres-dev` |

### Shows nothing

One of these is enough to show nothing, even when everything else is right.

| Rule | The operation has | Example | Why |
| --- | --- | --- | --- |
| N1 | an option we cannot show | `force=true` on a list | the command would hide it |
| N2 | an option with no value | an empty `tail` | the command would not work |
| N3 | content to send | a patch | only changes have content, and the command would not show it |
| N4 | a name or namespace that starts with a dash | `--all-namespaces` | it would read as a flag |
| N5 | a name or namespace with `/` or `%`, or that is only `.` or `..` | `deployment/web` | it would point to something else |
| N6 | any other character than those in A3 | a line break, an invisible space, a Cyrillic `а` | it can redraw the terminal or imitate another name |
| N7 | more than one resource in one field | `pods,secrets` | the command would read both |
| N8 | a missing or badly written resource, version or group | no version, no group where a full name needs one, or a group such as `-web` | we cannot tell what is meant |
| N9 | no name where one is needed, or a name where none belongs | a log without a pod | the command would do something else |
| N10 | Kubernetes details on a Docker operation, or a resource that does not fit the action | a Docker log with a namespace | it is a mistake somewhere, and hiding it would not help |
| N11 | an action or system we do not know | `explode` | we cannot describe it |
| N12 | a log of anything but a pod | the log of a Deployment | the operation reads one pod only |
| N13 | a pod log that names no container | a log of `web` alone | with several containers, Kubernetes refuses but `kubectl` picks one |
| N14 | a number of lines that is not a plain whole number | `-1`, `many`, `010` | the two can read it differently: for `-1`, Kubernetes refuses but `kubectl` reads the whole log; `010` is 10 for Kubernetes but 8 for `kubectl` |
| N15 | a yes-or-no option (`previous`, `all`) that is not exactly `true` or `false` | `previous=f` | Kubernetes reads `f` as yes, but `kubectl` reads it as no |
| N16 | a field selector that starts or ends with a space | only a space | `kubectl` removes the space and lists everything, but Kubernetes refuses it |
| N17 | an image list that does not ask for all images | no `all`, or `all=false` | since Docker 29, `docker images` hides images without a tag, but the Docker API returns them |

### Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty? | N2, N8, N9, N13, N17, and the namespace table |
| Is something unknown? | N1, N11, K7, K14 |
| Is something very long? | A5 |
| Is something oddly written? | A4, N4, N5, N6, N8, N14, N15, N16 |
| Does order or repetition matter? | A1 |
| Do two things combine? | the namespace table, K4, K5, and "one of these is enough" |
| Can it fail halfway? | No. It only builds text (A6, A7) |
| Is someone trying to trick us? | A2, A4, N4 to N8 |

### Not its job

- **Changes** (scale, delete, apply) show nothing until rules for them are added here.
- **Other reads** (describe, events of one object, top, rollout status, versions) show nothing until the step that builds them adds a rule here.
- **Deciding whether an operation is allowed.** The safety gate does that.
- **Hiding secrets.** Redaction does that before the text is shown or saved.
- **Checking the resource.** It cannot know whether a resource that is not common exists, is written as its plural name, or lives in a namespace. The code that builds the operation asks the cluster first.
- **Naming the cluster.** The screen shows it beside the command.
- **Filling the gap.** When there is no command, the screen says "No exact command for this" and shows the action, resource, namespace and name. It never leaves an empty space.
