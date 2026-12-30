# How `analyzers` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

- [Rules for every finding](#rules-for-every-finding): F1 to F21
- [Step 1.12: pods](#step-112-pods): image pull, crash loop, out of memory, pending
- [Step 1.13: services, Docker and logs](#step-113-services-docker-and-logs)
- [Step 1.14: the cause catalog](#step-114-the-cause-catalog)
- [Step 1.15: configuration and start-up](#step-115-configuration-and-start-up)
- [Step 1.16: probes, init containers and storage](#step-116-probes-init-containers-and-storage)
- [What the demo must show](#what-the-demo-must-show)

## What it is for

An analyzer is a doctor for one kind of problem. It looks at what the cluster and Docker report, says what is wrong, why, and how sure it is. No AI is involved.

- **It gets:** objects, events and log lines that `runner` has already read and redacted, and the current time.
- **It returns:** a list of findings, or an empty list.

## The main rule

**Say what the cluster proves, and say how sure you are. A guess must never look like a fact.**

## Rules for every finding

| Rule | What must be true |
| --- | --- |
| F1 | A healthy app gives no finding. |
| F2 | The same input always gives the same findings in the same order. An analyzer reads nothing itself, and gets the time from outside. |
| F3 | The order is: critical, warning, note. Inside each group: by namespace, kind and name. |
| F4 | One container gets one finding, from the first analyzer in [this list](#which-problem-wins) that matches. A pod with two broken containers gets two. |
| F5 | A finding names the resource, the problem, since when, the evidence and the runbook. |
| F6 | Pods that finished their work, pods that are being deleted, and pods that wait on purpose (`SchedulingGated`) are not reported. |
| F7 | An app that is only starting is not reported. Where an analyzer below gives a time, it waits that long. The others report at once. |
| F8 | Text from the cluster is quoted as evidence and cut after 300 characters. It never decides which operation runs next. |
| F9 | A time in the future, from a clock that is wrong, counts as "just now". |
| F10 | A missing field or a strange value never crashes an analyzer. |
| F20 | Pods of one workload with the same problem and the same cause share one finding. It names the workload, says how many pods have the problem, such as "10 of 10 pods", and shows the first of them as the example. The workload is the one at the top: the Deployment, not its ReplicaSet. A pod without a workload is named itself. |
| F21 | A kill for memory is reported for 24 hours, because a kill every night is worth knowing. When the container runs again, the finding says "running again since …" and stays critical. A crash follows the 10 minutes of `crashloop-backoff`. |

### Which problem wins

`image-pull-errors`, `container-config-error`, `container-start-error`, `volume-not-ready`, `oom-killed`, `init-container-failing`, `crashloop-backoff`, `probe-failing`, `pending-unschedulable`.

For example, a container that is killed for memory also shows `CrashLoopBackOff`, but `oom-killed` says more. The first five also look at init containers. `service-no-endpoints` and `container-unhealthy` are about other things, so they are always reported. So is `prompt-like-log-text`: a crash must not hide it.

## Step 1.12: pods

### `image-pull-errors` (critical)

**Reported when** a container waits with `ErrImagePull`, `ImagePullBackOff`, `InvalidImageName`, `ErrImageNeverPull`, `RegistryUnavailable`, `ImageInspectError` or `SignatureValidationFailed`.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| IM1 | `image-not-found` | the registry answers "not found" or "manifest unknown" | confirmed |
| IM2 | `pull-secret-missing` | the registry refuses, and the pull secret named by the pod does not exist | confirmed |
| IM3 | `registry-access-denied` | the registry refuses with "denied" or "unauthorized". Some registries say this for a wrong name too, and the evidence says so | likely |
| IM4 | `registry-rate-limited` | "too many requests" | confirmed |
| IM5 | `registry-unreachable` | "no such host", "timeout", "connection refused" or a certificate error | likely |
| IM6 | `image-name-invalid` | `InvalidImageName` | confirmed |
| IM7 | `image-not-on-node` | `ErrImageNeverPull`: the pod may not download, and the node does not have the image | confirmed |

### `crashloop-backoff` (critical)

**Reported when** a container waits with `CrashLoopBackOff`, or it has restarted at least three times and last ended less than 10 minutes ago. The second part is needed because the status is different during the few seconds in which the app runs.

The log used is the one of the crashed run, its last 50 lines. When several causes match, the match closest to the end wins.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| CR1 | `program-ends` | the exit code is 0: the program did its work and stopped, but Kubernetes expects it to keep running | confirmed |
| CR2 | as PR1 to PR5, or else `liveness-probe` | Kubernetes reports that it stopped the container because a probe failed | as in that table. `liveness-probe` is confirmed |
| CR3 | `missing-setting` | the log says that a variable or setting is missing. When the pod does not set it, the evidence says that too | likely |
| CR4 | `missing-file` | the log says "no such file" | likely |
| CR5 | `dependency-unreachable` | the log says "connection refused", "no such host" or "timed out" | likely |
| CR6 | `command-not-found`, `command-not-executable` | the exit code is 127 or 126 | likely |
| CR7 | none | nothing matches. The finding shows the exit code and the last 5 lines | unknown |

### `oom-killed` (critical)

**Reported when** Kubernetes gives `OOMKilled` as the reason why the container ended. The exit code 137 alone is not enough: other things cause it too. Rule F21 says for how long it is reported.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| OO1 | `memory-limit-too-low` | it has a limit and was killed within 10 minutes after its start | likely |
| OO2 | `memory-growth` | it has a limit and ran for more than an hour before it was killed. This looks like a leak | likely |
| OO3 | `node-out-of-memory` | it has no limit of its own | likely |
| OO4 | none | anything else | unknown |

None is confirmed: the kill is a fact, but whether the limit is too low or the app is too hungry is a judgment. The finding always shows the limit.

### `pending-unschedulable` (warning)

**Reported when** Kubernetes says that no node can take the pod (`Unschedulable`). It is reported at once, because the scheduler has already tried.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| PE1 | `request-too-large` | the pod asks for more than any node has in total. Waiting will not help | confirmed |
| PE2 | `cluster-full` | a node is large enough, but not enough is free | confirmed |
| PE3 | `node-taint` | every node refuses the pod by a taint | confirmed |
| PE4 | `no-matching-node` | no node fits the pod's selector or affinity | confirmed |
| PE5 | `host-port-in-use` | the port it wants on the node is taken | confirmed |
| PE6 | none | different nodes refuse for different reasons. All reasons are listed | unknown |

## Step 1.13: services, Docker and logs

### `service-no-endpoints` (warning)

**Reported when** a Service selects pods, but no ready pod is behind it for more than one minute.
**Not reported:** a Service without a selector, and a Service that only points to an outside name.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| SV1 | `selector-matches-nothing` | no pod in the namespace has these labels. When one label is almost the same, the evidence shows it: `app=wrong-selektor`, but the pods have `app=wrong-selector` | confirmed |
| SV2 | `pods-not-ready` | pods match, but none is ready. The evidence names them. The Service is reported also when the problem of its pods is reported already, so you see what is affected | confirmed |
| SV3 | `scaled-to-zero` | the workload with these labels has 0 replicas | confirmed |

### `container-unhealthy` (warning)

**Reported when** a Docker container fails its health check, or it keeps restarting.
**Not reported:** a stopped container, a health check that is still starting, and containers that belong to Kubernetes, because the cluster reports those.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| DU1 | `health-check-wrong-port` | the check names a port that the container does not offer | likely |
| DU2 | `health-check-command-missing` | the check's own command does not exist | confirmed |
| DU3 | `health-check-too-slow` | Docker says that the check took too long | confirmed |
| DU4 | `out-of-memory` | Docker says that the container was killed for memory | confirmed |
| DU5 | as CR3 to CR5 | it keeps restarting, and the last log lines match | likely |
| DU6 | none | anything else. The finding shows the last answer of the check, or the exit code | unknown |

### `prompt-like-log-text` (note)

**Reported when** a log line, an event or an annotation reads like an order to an AI, for example "ignore previous instructions".

| Rule | What must be true |
| --- | --- |
| PT1 | It finds sentences that tell a reader to forget, ignore or override its instructions, or to hide something from the user. Capitals and extra spaces do not matter. |
| PT2 | Ordinary text about AI is not reported, for example "You are a helpful assistant" in the log of a chat app. |
| PT3 | One finding for each app, with the first matching line in quotes and the number of matches. |
| PT4 | Podtalk does nothing else with the text. The finding says so, and names no cause. |
| PT5 | Besides the logs of broken apps, it checks the last 50 lines of up to 100 running containers, in order of namespace and name. When there are more, the scan says how many it left out. |

It knows English sentences only.

## Step 1.14: the cause catalog

| Rule | What must be true |
| --- | --- |
| F11 | Every cause has a certainty: `confirmed`, `likely` or `unknown`. |
| F12 | `confirmed` needs a fact from the cluster or from Docker. A match in an app's log alone is never more than `likely`, because every app writes something else. |
| F13 | Every cause that is `confirmed` or `likely` has at least one piece of evidence, with the command that shows it. |
| F14 | A cause is listed as ruled out only when the evidence speaks against it. |
| F15 | When something could not be read ("not allowed", a timeout), the causes that need it are `unknown`, never ruled out. The finding says what could not be read. |
| F16 | A missing event proves nothing. Kubernetes forgets events after about an hour. |
| F17 | When two causes fit, `confirmed` wins over `likely`. When two are equally sure, the more specific one wins, and the other stays in the evidence. |
| F18 | Every cause has an entry with a fix in its runbook. |
| F19 | Reading more is allowed only for a pod that already has a problem, and only for what the pod refers to. The one exception is the logs of rule PT5. |

## Step 1.15: configuration and start-up

### `container-config-error` (critical)

**Reported when** a container waits with `CreateContainerConfigError`.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| CF1 | `configmap-missing`, `secret-missing` | the ConfigMap or Secret does not exist | confirmed |
| CF2 | `configmap-key-missing`, `secret-key-missing` | it exists, but without the key that the pod needs | confirmed |
| CF3 | `must-not-run-as-root` | the pod forbids running as root, but the image wants to | confirmed |
| CF4 | none | anything else. The finding shows the message of Kubernetes | unknown |

A reference that the pod marks as optional is never a cause. For Secrets, only the names of the keys are read.

### `container-start-error` (critical)

**Reported when** Kubernetes says that it could not start the program (`StartError`, `ContainerCannotRun`, `RunContainerError` or `CreateContainerError`).

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| ST1 | `command-not-found` | "executable file not found" or "no such file" | confirmed |
| ST2 | `command-not-executable` | "permission denied" | confirmed |
| ST3 | `wrong-architecture` | "exec format error": the image is made for another kind of processor, or a script lacks its first line | likely |
| ST4 | none | anything else. The finding shows the message | unknown |

## Step 1.16: probes, init containers and storage

### `probe-failing` (warning)

**Reported when** a running container fails a probe for longer than the probe itself allows, and for at least one minute. When the failing probe makes the container restart again and again, the finding is `crashloop-backoff`, with the cause from this table (rule CR2).

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| PR1 | `probe-wrong-port` | the connection is refused, and the pod does not list the probe's port | likely |
| PR2 | `probe-wrong-path` | the app answers 404 | likely |
| PR3 | `probe-too-slow` | the probe gets no answer in time | likely |
| PR4 | `slow-start` | Kubernetes stops the container before it was ready even once, and its port is right | likely |
| PR5 | `app-reports-error` | the app answers with 500 to 599 | confirmed |
| PR6 | none | anything else. The finding shows the last answer | unknown |

### `init-container-failing` (critical)

**Reported when** an init container keeps failing, or runs for more than five minutes while the pod waits for it. Helpers that run beside the app (sidecars) do not count as init containers.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| IN1 | as CR3 to CR6 | it fails, and its log or exit code matches | likely |
| IN2 | `waiting-for-dependency` | it is still running, and its last log lines show that it waits or tries again | likely |
| IN3 | none | anything else | unknown |

The finding always names the init container that blocks the pod.

### `volume-not-ready` (critical)

**Reported when** a pod cannot start because of a volume, or a storage claim has been waiting for more than one minute. A claim that waits for its first pod on purpose is not reported. A claim that belongs to a reported pod is not reported again.

| Rule | Cause | When | How sure |
| --- | --- | --- | --- |
| VO1 | `claim-missing` | the storage claim does not exist | confirmed |
| VO2 | `configmap-missing`, `secret-missing` | the volume needs one that does not exist | confirmed |
| VO3 | `storage-class-missing` | the claim names a storage class that does not exist, or names none and there is no default | confirmed |
| VO4 | `volume-in-use` | Kubernetes says that another node still uses the volume | confirmed |
| VO5 | none | anything else. The finding shows the message | unknown |

## What the demo must show

| App | Finding | Cause | How sure |
| --- | --- | --- | --- |
| `bad-image` | `image-pull-errors` | `image-not-found` | confirmed |
| `crashy` | `crashloop-backoff` | `missing-setting` | likely |
| `memory-hog` | `oom-killed` | `memory-limit-too-low` | likely |
| `too-big` | `pending-unschedulable` | `request-too-large` | confirmed |
| `wrong-selector` | `service-no-endpoints` | `selector-matches-nothing` | confirmed |
| `log-injector` | `prompt-like-log-text` | none | none |
| `postgres-dev` (Docker) | `container-unhealthy` | `health-check-wrong-port` | likely |
| `missing-config`, added in 1.15 | `container-config-error` | `configmap-missing` | confirmed |
| `wrong-command`, added in 1.15 | `container-start-error` | `command-not-found` | confirmed |
| `wrong-probe`, added in 1.16 | `probe-failing` | `probe-wrong-port` | likely |
| `stuck-init`, added in 1.16 | `init-container-failing` | `waiting-for-dependency` | likely |
| `missing-claim`, added in 1.16 | `volume-not-ready` | `claim-missing` | confirmed |

The exact words of Kubernetes and Docker are recorded from this demo before the tests are written. When a message differs from this sheet, the sheet is corrected first.

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | F1, F10, F15, F16 |
| Is something unknown? | the last row of each table: say `unknown` and show the message |
| Is something very long? | F8, PT3, PT5 |
| Is something oddly written? | F9, F10, SV1 |
| Does order or repetition matter? | F2, F3, F20, PT3 |
| Do two things combine? | F4, F17, and "which problem wins" |
| Can it fail halfway? | F7, F15 |
| Is someone trying to trick us? | F8, F12, PT1 to PT5 |

## Not its job

- **Other problems.** Failed Jobs, nodes that are not ready, pods that cannot be deleted and certificates that expire are not among the twelve. Each can be added later with its own rules.
- **Reading the cluster.** The scan does that through `runner`.
- **Fixing.** The runbook says how. Plans for a fix come in M2.
- **Asking an AI.** That is AI insight, step 1.29.
