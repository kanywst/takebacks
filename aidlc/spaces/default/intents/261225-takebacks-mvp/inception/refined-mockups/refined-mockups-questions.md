# Refined Mockups Questions

takebacks prints text and JSON, and has no screens. The layout, the first line, the exit codes and the accessibility rules were settled in `rough-mockups-questions.md` and `requirements.md`. Only what those left open is asked here.

## Q1. [Designer] The first line for `rm`

The documentation says that some of the contents might be recovered with enough expertise or time. This is the third form of `NO` in FR3.6.

- A. `NO dependable way back, only a chance to recover some of it`
- B. `NO way back you can count on`, with the chance in a `note`
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. `NO dependable way back, only a chance to recover some of it` (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Designer] Long commands in `check`, `undo` and `note`

- A. Each command stays on one line, however long, so that one line is one command to copy
- B. Commands are split with a backslash to fit in 80 columns, as in the rough mockups
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Each command stays on one line (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Designer] Colour of the answer word

Colour appears only in a terminal, never with `NO_COLOR`, and only on the answer word.

- A. Green for `YES` and `UNTIL`, yellow for `IF` and `DON'T KNOW`, red for `NO`, all in bold
- B. Bold only, without colour
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Green for `YES` and `UNTIL`, yellow for `IF` and `DON'T KNOW`, red for `NO`, in bold (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Developer] Missing values in the JSON

FR6.4 asks for "unknown", "does not apply" and "not tried" to be told apart.

- A. Every field is always there. `null` means that it does not apply. The names of fields that apply but are not known are in a list called `unknown`. `tried` has the values `yes`, `no` and `null`
- B. Fields that do not apply are left out, and `null` means unknown
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Every field is always there, `null` means that it does not apply, and `unknown` lists the fields that are not known (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- The first line for `rm` is `NO dependable way back, only a chance to recover some of it`.
- Each command in the output stays on one line, however long.
- The answer word is bold, and green for `YES` and `UNTIL`, yellow for `IF` and `DON'T KNOW`, red for `NO`.
- Every JSON field is always there. `null` means that it does not apply, and a list called `unknown` names the fields that are not known.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
