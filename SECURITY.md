# Security policy

Podtalk reads and changes your Kubernetes clusters and Docker containers through their APIs, so security reports get priority over everything else.

## Reporting a vulnerability

**Do not open a public issue.** Use GitHub's private vulnerability reporting: open the repository's **Security** tab and choose **Report a vulnerability**.

Please include what you ran, what happened, what you expected, and the Podtalk version (`podtalk --version`). Remove real cluster names, tokens and Secret values from logs before you send them.

| Step | Target |
| --- | --- |
| Acknowledgement | within 3 working days |
| First assessment | within 7 working days |
| Fix or mitigation for a high-severity issue | as soon as possible, usually within 30 days |

We credit reporters in the release notes unless you ask us not to.

## What counts as a vulnerability

Anything that breaks the [safety model](docs/safety-model.md), for example:

- a change operation that runs without approval, or a blocked operation that runs at all
- text in logs, events or model output that gets Podtalk to do something the user did not approve (prompt injection)
- a way to make Podtalk act on a different cluster, context, namespace or Docker endpoint than the one shown, or to start a program
- Secret values, tokens or real names reaching the model, the screen or the audit log when they should be hidden
- the local server or web UI being reachable from another machine or another web page, or usable without its session token
- a project `.env` or `podtalk.config.json` that makes Podtalk less safe
- an approved plan whose operations change before they run
- model or log text that runs script in the web UI or redraws the terminal to hide what Podtalk is doing
- a dependency with a known vulnerability that affects Podtalk

Wrong answers from the model are bugs, not vulnerabilities, unless they lead to one of the above.

## Supported versions

Until 1.0, only the latest release gets security fixes.
