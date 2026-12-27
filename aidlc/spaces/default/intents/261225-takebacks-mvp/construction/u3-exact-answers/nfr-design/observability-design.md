# Observability Design: `u3-exact-answers`

How `observability-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and C1 and C2 in `contract-summary.md`. As in `u1-first-answers`, there is no log, no metrics and no traces.

## What a Program Sees

| Signal | Where | For |
| --- | --- | --- |
| Exit code | The end of the program | A decision without reading anything |
| `answer`, `reason`, `part` | The top of the JSON | Telling the cases of a `DON'T KNOW` apart (NFR4.20) |
| `unknown` | Each result | Telling "not known" from "does not apply" |
| Message | Standard error, always as plain text | A person who looks at the log of the calling program |

- One table in the code goes from the state of a limit to the fields that are `null` and to those named in `unknown`. It has the seven rows of C2, and one more for `may-be-over` with a period that may start later. That one has the end of the shortest period in `until`, `null` in `until_latest` and `seconds_left`, and both of them in `unknown`. Before that end, such a period follows the row "A limit, with `--ran`" like any other, with the time left.
- The test for the reasons has a list with one command for each value in C2. It fails when a constant of the engine is missing in the list, and when the list has a reason that no command gives.

## The Message for an Internal Failure

As in U1, also with `--json`. The step that writes the JSON is called "writing".

## What the Checks Tell Us

| Event | What the log shows (NFR9.13) |
| --- | --- |
| A replacement gives a better answer | The rule, both commands, the time given with `--ran`, both answers with their limits |
| An open word promises too much | The same, with the real value that shows it, and the row of the table that is broken |
| A JSON does not fit the schema | The command, the place such as `results[1].undo[0].command`, and what was expected there |
| Text and JSON differ | The command and the line of the text that the JSON does not have |
| A part of the form is not used | Its name, such as `Period.Longest` |
| It is slow | The middle time and the slowest five |

The functions that make these messages are tested with a case that has to fail, one for each of the first five rows.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Internal failures as JSON | C1 says that standard output is empty without an answer. A program sees code 1 or 2 |
| The version in the JSON | C2 has no field for it. `format` says how to read it |
