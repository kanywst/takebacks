# Units Generation Questions

The questions decide into which units the work is split. A unit is built, tested and shown to the maintainer as one piece. In which order they are built, where there is a choice, is settled later in Delivery Planning.

## Q1. [Architect] How to cut the work

Practices already fix that a thin slice from end to end comes first, with five real rules.

- A. By what the tool can do afterwards. The first unit is the slice, and each later one adds something that can be shown with the built program
- B. By component, one unit for each of the six
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. By what the tool can do afterwards, the slice first (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Delivery] How many units

- A. Six: the slice, the quote check, exact answers for hard cases with JSON, the rules for the release, the release itself, and extras that do not hold it up
- B. Nine or more, with the rules split by vendor and JSON on its own. More can go on side by side, but each unit brings its own design papers and approvals
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Six (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Architect] What the first unit holds

- A. The five rules with one thing and plain names, all three kinds of input, `--ran`, text output and exit codes. Variables and several things give `DON'T KNOW` until the third unit makes them exact. The checks for pull requests come with it, so that they guard every later unit
- B. Everything in the backlog item B-1, also variables, several things and every kind of condition
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Five rules, one thing, plain names, with the checks for pull requests (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Architect] What may go on side by side

- A. A unit waits only for the units whose code it needs. The quote check and the exact answers both need only the slice, so they can go on at the same time
- B. Strictly one after the other
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. A unit waits only for the units whose code it needs (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Architect] How the units fit together and ship

- A. One Go module in one repository. Units meet in Go types and function calls, plus the JSON format for scripts. One program is released, once, by the release unit. The quote check is a second program that is never released
- B. Several modules with versions of their own
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One Go module, one released program, and the quote check as a second program that is never released (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- The work is cut by what the tool can do afterwards, into six units: `u1-first-answers`, `u2-quote-check`, `u3-exact-answers`, `u4-release-rules`, `u5-release` and `u6-more-rules`.
- U1 is the thin slice: five real rules, `--ran`, text output, exit codes, and the checks for pull requests. What it cannot handle yet gives `DON'T KNOW`.
- U2 and U3 need U1. U4 and U6 need U3. U5 needs U2, U3 and U4. U6 does not hold up the release.
- Kinds: U1 and U3 are `service`, U2 is `service`, U4 and U6 are `library`, U5 is `packaging`.
- One Go module, one released program. The quote check is a second program that is never released.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
