# How `safety` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

- [`Classify()`](#classify) (step 1.6): may this operation run? Rules C1 to C23.
- [`Redact()`](#redact) (step 1.7): hides passwords and keys. Rules R1 to R22.

## `Classify()`

### What it is for

Every operation passes this gate before it can touch a cluster or Docker. The gate looks at the operation and gives one answer.

- **It gets:** one operation, written as described in [the sheet for `op`](../op/BEHAVIOR.md#how-an-operation-is-written).
- **It returns:** `read` (runs at once), `change` (waits for your approval) or `blocked` (never runs).

### The main rule

**Only what is on the list may run. Everything else is blocked, also everything we did not think of.**

A blocked read is a small problem. A command that runs by mistake is a big one.

### Always true

| Rule | What must be true |
| --- | --- |
| C1 | The answer depends only on the operation. The order of the options does not matter, and the model's wish does not count. |
| C2 | It never crashes, changes nothing and contacts nothing. |
| C3 | Everything must match exactly. `Get`, `pod` and `po` are blocked; the words are `get` and `pods`. |
| C4 | One wrong detail is enough to block, even when everything else is right. |
| C5 | Until milestone M2 adds changes, `change` is never the answer. Every change is `blocked`. |

### What is a read

| Rule | The operation | Options it may have |
| --- | --- | --- |
| C6 | list Kubernetes objects of any one kind, in one namespace or in all. Kinds that only your cluster has, such as certificates, count too: `Redact()` hides everything in them that looks secret | `labelSelector`, `fieldSelector` |
| C7 | get one Kubernetes object of any kind by its name | none |
| C8 | read the log of one named container of a pod | `container`, `previous`, `tailLines` |
| C9 | list or get Secrets. An operation cannot ask for their values, and `kube` removes the values before anything else sees them | as C6 and C7 |
| C10 | list containers; inspect one; read its log; read its resource use once | `all` for the list, `tail` for the log |
| C11 | list all images | `all`, always `true` |

### What is always blocked

| Rule | The operation | Example | Why |
| --- | --- | --- | --- |
| C12 | any change | `patch`, `create`, `delete`, `deletecollection`, `container.stop` | see C5 |
| C13 | a way into a container or through the cluster | `get` on a pod with the part `exec`, `attach`, `portforward` or `proxy` | in Kubernetes these can be `get` requests too, so the word `get` alone proves nothing |
| C14 | any other part of an object except the log of a pod | `status`, `scale`, `token` | not needed, so not on the list |
| C15 | something that never ends | `watch`, a log with `follow` | Podtalk reads once and stops |
| C16 | an option that is not on the list for this operation | `force`, `limit` | we do not know what it does |
| C17 | an option with an empty or unclear value | `previous=f`, `tailLines=010` | Kubernetes and `kubectl` can read it differently. Rules N2 and N13 to N17 of `op` say which values are clear |
| C18 | content on a read | a list with a patch inside | reads send nothing |
| C19 | a missing name, a name where none belongs, or a dangerous one | `../secrets`, `a/b`, `--all`, an invisible character | it could point to something else |
| C20 | no namespace for one common object that lives in one, or a namespace for one that does not | a pod without a namespace, a node with one | it is a mistake somewhere |
| C21 | a badly written resource, group or version, or several in one field | `pods,secrets`, `Pods`, no version | it could read more than it says |
| C22 | a Docker operation with Kubernetes details, or with a resource that does not fit | a container log with a namespace | it is a mistake somewhere |
| C23 | an unknown system or action, or an empty operation | `podman`, `explode` | unknown means blocked |

### Not its job

- **Checking your rights.** The cluster decides what your account may read.
- **Hiding values.** `kube` and `Redact()` do that.
- **Explaining a field, versions, the list of contexts, "may I do this?".** These reads are blocked until the step that builds them (1.20, 1.21) adds a rule here.
- **Trying out a change (dry run).** It belongs to approving a change, in M2. It is not a read.

## `Redact()`

### What it is for

Logs, settings and error messages can contain passwords and keys. `Redact()` replaces them with `[REDACTED]` before the text reaches the screen, the model, the audit log or an error message.

- **It gets:** a text, or an object from Kubernetes or Docker, and the API keys Podtalk itself uses.
- **It returns:** the same, with every secret replaced.

### The main rule

**When in doubt, hide the value. But always leave the name, because the name is what you need to find the problem.**

### Must be hidden

| Rule | What | Before | After |
| --- | --- | --- | --- |
| R1 | every value of a Secret, alone or in a list, as an object or written out in a text | `data: {password: aHVudGVy}` | `data: {password: [REDACTED]}` |
| R2 | the value next to a name that sounds secret | `DB_PASSWORD=hunter2` | `DB_PASSWORD=[REDACTED]` |
| R3 | the same in every common form | `"apiKey": "abc"`, `api-key: abc`, `--password abc`, `?token=abc&page=2` | only the value `abc` is replaced |
| R4 | a variable of a container, where name and value are apart | `name: DB_PASSWORD`, `value: hunter2` | `name: DB_PASSWORD`, `value: [REDACTED]` |
| R5 | sign-in details in an address | `postgres://app:hunter2@db:5432/shop` | `postgres://[REDACTED]@db:5432/shop` |
| R6 | text after `Bearer` or `Basic` in a sign-in header, and tokens in the JWT form | `Authorization: Bearer eyJhbGci…` | `Authorization: Bearer [REDACTED]` |
| R7 | keys with a well-known look, whatever stands before them | `AIza…`, `sk-…`, `ghp_…`, `github_pat_…`, `glpat-…`, `AKIA…`, `xoxb-…`, `sk_live_…`, `hf_…`, `npm_…` | `[REDACTED]` |
| R8 | blocks between `-----BEGIN …-----` and `-----END …-----` | a private key | `[REDACTED]` |
| R9 | a block that is cut at one end | a log that starts in the middle of a key | everything on the side that belongs to the key |
| R10 | a secret value on several lines | `password: \|` with indented lines below | all those lines |
| R11 | the API keys and the session token that Podtalk uses, anywhere in a text | | `[REDACTED]` |

**A name sounds secret** when it contains `token`, `secret`, `password`, `passwd`, `passphrase`, `pwd`, `apikey`, `privatekey`, `accesskey` or `credential`. Capitals do not matter, and neither do `-`, `_` or `.` between the words: `API_KEY`, `api-key` and `apiKey` are the same.

**Where a value ends:** in an object, the whole value is hidden. In a text, a value in quotes ends at the closing quote. Without quotes, it ends at the next space after `=`, and at the end of the line after `:`.

### Must stay visible

| Rule | What | Example | Why |
| --- | --- | --- | --- |
| R12 | the name | `DB_PASSWORD` | it shows which setting is meant |
| R13 | the name of a Secret, or of a key inside it, where an object refers to it | `secretName: db-login`, `secretKeyRef`, `imagePullSecrets` | "the Secret `db-login` does not exist" is a common answer |
| R14 | an empty value, `true`, `false` and `null` | `DB_PASSWORD=` | an empty password is often the problem itself |
| R15 | sentences and names that only mention a secret | `invalid token for user bob`, the pod `password-reset-7d9f` | there is no value next to it |
| R16 | the variable `PWD` alone | `PWD=/app` | it is the current folder, not a password. `DB_PWD` is hidden |
| R17 | everything else, letter for letter | an ordinary log | a changed log misleads you |

It is accepted that `MAX_TOKENS=4096` is hidden too: the name sounds secret, and hiding too much is the small problem.

### Always true

| Rule | What must be true |
| --- | --- |
| R18 | The replacement is always `[REDACTED]`. It does not tell how long the value was. |
| R19 | Doing it twice gives the same result as doing it once. |
| R20 | It runs before a text is cut to its final length, so a cut can never leave half a secret. |
| R21 | It never crashes, also with broken characters. Twice the text takes about twice the time, never much more, so a strange log cannot freeze Podtalk. |
| R22 | It returns a new object or text and leaves the one it got unchanged. |

### Not its job

- **A password in an ordinary sentence**, such as `hunter2 is wrong`. Nothing marks it as a secret.
- **A secret under a harmless name**, such as `DB_LOGIN=hunter2`. Only a known look (R5 to R8) would show it.
- **Hiding the names of your pods and apps from the model.** Anonymization does that.
- **Saying that a hidden value changed.** The approval screen does that in M2.

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | C17, C19, C20, C23, R14 |
| Is something unknown? | C16, C23, and both main rules |
| Is something very long? | R20, R21 |
| Is something oddly written? | C3, C17, C19, C21, R3, R10 |
| Does order or repetition matter? | C1, R19 |
| Do two things combine? | C4, C13 |
| Can it fail halfway? | R9, R20 |
| Is someone trying to trick us? | C13, C19, C21, R9, R21 |
