# Design System Mapping

There is no design system or component library to match: this is a new command-line tool. This file sets the few values that keep every output alike. It builds on `wireframes.md`, `requirements.md` and `team-practices.md`, and the parts it names are in `interaction-spec.md`.

## Conventions Followed

| Convention | Where it is used |
| --- | --- |
| POSIX: answers on standard output, problems on standard error | FR5.11 |
| Exit code 2 for wrong usage | FR6.1 |
| [`NO_COLOR`](https://no-color.org): no colour when it is set and not empty | NFR7 |
| `--help` and `--version` | FR9.2 |
| RFC 3339 for times in the JSON | FR6.2 |
| `UPPER CASE` for what the person fills in, in the usage line | Mockup 8 |

## Layout Values

| Name | Value |
| --- | --- |
| Line width | 80 columns, except commands and links |
| Row indent | 2 spaces |
| Label column | 8 columns: the label, filled up with spaces |
| Content column | Starts at column 11 |
| Between blocks | One empty line |
| Tabs, boxes, symbols, emoji | None |

## Colours

The basic terminal colours are used, not fixed ones, so that the person's own theme decides the exact shade.

| Answer | Colour | Code |
| --- | --- | --- |
| `YES`, `UNTIL` | Bold green | `ESC[1;32m` |
| `IF`, `DON'T KNOW` | Bold yellow | `ESC[1;33m` |
| `NO` | Bold red | `ESC[1;31m` |
| Everything else | Default | None |

`ESC[0m` follows the answer word directly.

## Words

| Use | Not | Why |
| --- | --- | --- |
| undo | revert, roll back, restore | One word for one thing. A vendor's command keeps its own name |
| `NO way back is mentioned in the documentation` | it is irreversible | The documentation does not say so (C-04) |
| at least | about, probably | Says which side the error is on (FR4.10) |
| may | should | takebacks does not promise |
| before you run it, already ran it | pre-check, post-check | Plain words |

Sentences are short and in English. Rows start in lower case. Full sentences that stand alone, such as the notice, start with a capital and end with a full stop. A `note` with more than one sentence uses full stops, and a single one has none.

## From Component to Story

| Component | Stories | Backlog |
| --- | --- | --- |
| First line | US1.1, US1.2, US2.1 to US2.3, US3.3 | B-1 |
| `check` | US3.2 | B-1 |
| `undo`, placeholders | US3.1 | B-1 |
| `lost` | US3.4 | B-1 |
| `note` | US2.4, US3.2 | B-1 |
| `tried`, `source`, notice | US2.4 | B-1 |
| Error message | US1.1 to US1.3, US4.1 | B-1 |
| JSON output | US4.2 | B-4 |
| Help | US5.2 | B-5 |

All text output is made by one shared part, so that a rule supplies facts and never its own layout.
