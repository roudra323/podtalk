# How `render` must behave

This sheet says what must happen, in plain English. The tests are written from it, and each test names the rule it checks. When the code and this sheet disagree, one of them is wrong: decide which before changing either.

Rules for step 1.17 of the [build plan](../../docs/build-plan.md).

## What it is for

`render` turns results into text for the terminal: the safe version of a text, tables and colours.

- **It gets:** results that are already redacted, the width of the terminal, and whether colours are allowed.
- **It returns:** the text to print.

## The main rule

**Text from a cluster can never control your terminal, and a reader without colours misses nothing.**

A log line can contain hidden codes that clear the screen, move the cursor or paint over a question. A stranger could use them to hide what really happens.

## Safe text

| Rule | What must be true |
| --- | --- |
| T1 | Every text from a cluster, Docker, a file or a model passes `Safe` before it is printed. |
| T2 | `Safe` removes colour codes, cursor codes, window titles, links hidden in codes, and every other control character. The visible letters stay. |
| T3 | A code that is cut off at the end of a text is removed too. |
| T4 | In a log, line breaks and tabs stay. In a table or a name, a line break becomes a space, so a name cannot start a new row. |
| T5 | Characters that reverse the reading direction are removed. They can make `exe.txt` out of something else. |
| T6 | Letters of every language stay, also the invisible joiners that some languages and emoji need. |
| T7 | A broken character becomes `�`. |
| T8 | Doing it twice gives the same result as doing it once. Ordinary text stays as it is, letter for letter. |

## Tables

| Rule | What must be true |
| --- | --- |
| T9 | Lines fit into 100 columns, or into the terminal when it is narrower. |
| T10 | Names and commands are never cut, because you copy them. When a row is too long, it continues on the next line, indented. |
| T11 | Columns line up, also with letters that are two columns wide. |
| T12 | An empty table prints a sentence, not an empty box. |

## Colours and symbols

| Rule | What must be true |
| --- | --- |
| T13 | There are colours only when the output is a terminal. There are none with `--no-color`, with `NO_COLOR`, or when `TERM` is `dumb`. |
| T14 | Every status has a word and a symbol: `● CRIT`, `▲ WARN`, `○ NOTE`. Without colours, the text is the same. |
| T15 | Every colour is switched off again at the end of its word. |

## Edge cases, checked one by one

| Question | Answer |
| --- | --- |
| Is something empty or missing? | T12. An unknown width counts as 100 |
| Is something unknown? | T2: an unknown code is removed |
| Is something very long? | T9, T10 |
| Is something oddly written? | T5, T6, T7, T11 |
| Does order or repetition matter? | T8 |
| Do two things combine? | T3 |
| Can it fail halfway? | T15 |
| Is someone trying to trick us? | T1 to T5 |

## Not its job

- **Hiding secrets.** `Redact()` has already done that.
- **JSON.** The JSON of `--json` has its own rules for special characters, and nothing is removed from it. Control characters are written as codes such as `\u001b`, which a terminal does not obey.
- **Deciding what to show.** The commands do that.
