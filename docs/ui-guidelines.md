# UI guidelines

Podtalk has two interfaces, the terminal (one-shot commands and an interactive mode) and a web UI served by `podtalk ui`, and both follow the same rules. The maintainer keeps the reference screens in a design canvas; screenshots of them will be added to `docs/images/` in milestone M5.

## Shared rules

1. **Always show where you are.** Kube context, namespace, model and whether names are hidden appear in the web sidebar and on the first line of terminal output.
2. **Show every operation that ran as its equivalent `kubectl` or `docker` command**, with a tick and its duration. The web UI folds them under the answer. A scan runs dozens of reads, so it shows only the commands that prove a finding, and the number of all reads.
3. **Status always has a word, not only a colour.**
4. **Changes look different from reads**, and every plan shows a preview before approval.
5. **One approval per plan.** The default answer is no.
6. **End each answer with the next useful step**: a button, or the next command to type.
7. **Say how sure you are.** Every cause shows Confirmed, Likely or Unknown, with its evidence below it. AI insight is labelled "AI insight" and kept apart from what the rules found.
8. **Plain English.** Short sentences, sentence case, no jargon without the command that explains it.

## Words

| Concept | Web | Terminal |
| --- | --- | --- |
| Severity | Critical, Warning, Note | `● CRIT`, `▲ WARN`, `○ NOTE` in scan rows; the full word (`● CRITICAL`) in a diagnosis header |
| Certainty | Confirmed, Likely, Unknown | `confirmed`, `likely`, `unknown` after the cause |
| Class | Read, Change, Blocked | `READ`, `CHANGE`, `BLOCKED` |
| Approval | Approve plan, Don't run | `[y] yes  [n] no  [e] edit a step` |
| Result | OK, Refused, Not run | `✓`, `✗`, `–` |

In code the classes are `read`, `change` and `blocked`; users see Read, Change and Blocked.

## Web UI

**Colours** (dark theme, the default):

| Token | Hex | Use |
| --- | --- | --- |
| background | `#0B0E14` | page, top bar |
| surface | `#11151D` | sidebar, cards, tables |
| surface-2 | `#161B24` | card headers, table headers, inputs, footers |
| raised | `#1C2230` | chips, your messages, active nav item |
| border | `#232A36` | dividers, card borders |
| border-strong | `#2F3847` | inputs, buttons |
| terminal | `#07090D` | command blocks and diffs |
| text | `#E6EAF0` | main text |
| text-secondary | `#A3ADBD` | secondary text |
| text-tertiary | `#8B95A7` | labels, hints (at least 5:1 on every surface) |
| accent | `#2563EB` | primary buttons (white text, 5.2:1) |
| accent-text | `#7CB4FF` | links, selection, focus |
| critical | `#FF8A80` on `#2A1517` | critical and blocked chips |
| warning | `#F5B455` on `#2A1F0E` | warning and change chips |
| good | `#4ADE80` on `#0E2418` | running, OK |
| note | `#7CB4FF` on `#0F1C33` | notes, info, read-only |

Chips carry a 1 px border in a darker shade of their text colour. A light theme can follow later; keep colours in tokens so it is a swap.

**Type:** Inter for the interface, JetBrains Mono for commands, resource names and numbers in tables, Space Grotesk for page titles. The wordmark uses Space Grotesk and is an outlined SVG in `assets/brand/`.

**Screens:** Chat (conversation, result tables, diagnosis cards, plan cards, selected-resource panel with its logs and what changed), Scan (summary tiles and findings tables with the cause and its evidence, Explain, which shows the AI insight as it happens, and Plan a fix), Settings (model, privacy, AI insight, safety, audit log).

**Untrusted text:** render model replies as Markdown with raw HTML disabled and remote images blocked; show logs, events and other output as plain text in monospace; keep a strict Content Security Policy. See the [safety model](safety-model.md#untrusted-text).

**Accessibility:** real buttons, links, labels and tables; `aria-label` on icon-only buttons; text contrast at least 4.5:1; touch targets at least 44 px; full keyboard use; visible focus; the layout works at phone width (the sidebar stacks above the content).

## Terminal

- Data on stdout; progress, prompts and logs on stderr.
- Lines fit in 100 columns.
- Colours only on a TTY and never with `NO_COLOR` or `--no-color`. Meaning never depends on colour alone: symbols and words carry it.
- Colours map to ANSI names: green for success and running, red for critical, yellow for warnings and changes, blue for links, commands and notes, dim for secondary text.
- Symbols: `✓` done, `✗` failed, `●` critical, `▲` warning, `○` note, `◆` context line, `›` interactive prompt.
- `--json` output is one JSON document and nothing else on stdout.
- Strip ANSI, OSC and other control characters from logs, events, API output and model text before printing them, so they cannot redraw the screen or hide an approval prompt.
- Interactive mode (`podtalk` with no arguments) is a Bubble Tea program styled with Lip Gloss. It shows a status line with context, model, anonymization and read-only state, plus key hints.

## Brand

The logo is a speech bubble holding a terminal prompt. Files and usage rules are in [assets/brand](../assets/brand/README.md).
