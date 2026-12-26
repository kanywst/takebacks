# Contract Design Questions

A contract here is what other people or other units may rely on: the command line, the exit codes and the JSON for scripts outside, and the Go types and workflows between the units. The questions cover what is still open after the mockups and the design of the building blocks.

## Q1. [Architect] What counts as public

- A. The command line, the exit codes and the JSON. All Go code sits under `internal/`, so nobody outside can depend on it
- B. Also a Go package that other programs can import
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The command line, the exit codes and the JSON (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Designer] The JSON when a command names several things

The mockups show one flat object. It has no place for a second thing with another answer (mockup finding R-03).

- A. The facts of each thing go into a list, `results`, which is always there, also for one thing. At the top stay `format`, `answer`, `reason`, `first_line`, `report` and `notice`. Scripts then read one shape in every case
- B. Keep the flat object for the worst thing and add a list `others` only when there are more
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. A list `results` that is always there (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Architect] How exact `reason` is for `DON'T KNOW`

The mockups have one value, `not-readable`, for all unclear commands. FR6.3 asks for more (mockup finding R-01).

- A. One value for each kind of case, such as `unknown-option`, `several-commands` or `unquoted-variable`, and a field `part` with the piece of the command that caused it
- B. Keep `not-readable` and add only the field `part`
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One value for each kind of case, and `part` (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Architect] What may change without a new format version

- A. New fields, and new values of `reason`. A script decides by `answer` or the exit code, and treats a `reason` it does not know as "see `answer`". Anything removed, renamed or changed in meaning, and any new `answer`, raises the version
- B. New fields only, as in the mockups. Each new `reason` raises the version, so one new kind of unclear command would do so too
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. New fields and new values of `reason` (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Designer] Facts the JSON could not show yet

- A. Settle all three. An undo step is an object with `text` and `command`, so a step by hand has a place. `tried` gets a third value, `not-on-a-real-account`. When the time may be over, `seconds_left` is `null` and named in `unknown`, not 0
- B. Keep the fields as they are and leave these facts to the text
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Settle all three (**Mode:** chat; the proposal shown was accepted with "done")

## Q6. [Delivery] How a release proves that the quotes were checked

- A. The release workflow runs the quote check itself, on the commit it builds, before anything else. If the draft is older than 24 hours when it is to be published, the check runs again
- B. The release workflow looks for an earlier run on the same commit and reads its result
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The release workflow runs it itself (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- Public are the command line, the exit codes and the JSON. All Go code sits under `internal/`.
- The JSON always has a list `results` with one entry for each thing. The overall answer stays at the top.
- `reason` has one value for each kind of unclear command, and `part` names the piece that caused it.
- New fields and new values of `reason` do not raise the format version. Everything else that could break a script does.
- Undo steps have `text` and `command`, `tried` has a third value, and an unknown time left is `null` and not 0.
- The release workflow runs the quote check itself on the commit it builds, and again when the draft is older than 24 hours.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
