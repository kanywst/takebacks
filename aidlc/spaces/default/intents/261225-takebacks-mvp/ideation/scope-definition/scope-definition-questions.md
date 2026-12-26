# Scope Definition Questions

## Q1. [Product owner] The smallest release worth making

Rules that are not fully checked are left out, so the final number may be below the 40 or so in the brief. How few is too few to release?

- A. At least one checked rule for each of the eleven tools in the brief, with no minimum total
- B. At least 25 checked rules, with at least one for each of the eleven tools
- C. All commands in `docs/sources.md`, however long that takes
- D. Not yet defined
- X. Other (please specify)

[Answer]: B. At least 25 checked rules, with at least one for each of the eleven tools (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q2. [Product owner] Must-have and nice-to-have

Besides the answer itself (whether it can be undone, how, and until when), which of these must be in the first release: (1) saying how long ago the command ran, (2) `--json` output and exit codes, (3) the scheduled check that quotes are still on their pages, (4) a list of the commands it knows?

- A. All four are must-have
- B. 1 to 3 are must-have, and 4 is nice-to-have
- C. 1 and 2 are must-have, and 3 and 4 are nice-to-have
- D. Not yet defined
- X. Other (please specify)

[Answer]: B. 1 to 3 are must-have, and 4 is nice-to-have (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q3. [Product owner] Railway

`docs/sources.md` has a quote for `railway volume delete`, but Railway is not among the eleven tools in the brief. The PocketOS deletion happened on Railway, through a direct API call that the first version does not cover. Should the `railway` command be included?

- A. Yes, as a twelfth tool
- B. No, leave it for later
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Yes, as a twelfth tool (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q4. [Product owner] What to do first

- A. Riskiest first: one thin version that works end to end with a few rules covering every kind of answer, then the quote check from GitHub Actions, then the remaining rules
- B. Most valuable first: the rules people are most likely to need, then everything else
- C. All shared parts first, then all rules
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Riskiest first (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q5. [Developer] When a rule counts as fully checked

This decides which rules ship. It has no definition yet.

- A. A quote from official documentation supports whether it can be undone, the period and every condition shown, the options that change the answer are listed, and the date is recorded. Trying the undo for real is shown but not required
- B. The same as A, and local undo commands must also have been tried for real
- C. A quote from official documentation is enough
- D. Not yet defined
- X. Other (please specify)

[Answer]: B. The same as A, and local undo commands must also have been tried for real. A rule for a cloud command can ship with its undo marked as not tried (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Consolidated Summary Confirmation

- Smallest release: at least 25 checked rules, with at least one for each of the eleven tools in the brief.
- Must-have: saying how long ago the command ran, `--json` output and exit codes, and the scheduled quote check. A list of known commands is nice-to-have.
- Railway: `railway volume delete` is included, as a twelfth tool.
- Order: riskiest first. One thin version covering every kind of answer, then the quote check from GitHub Actions, then the remaining rules.
- Fully checked: official quotes support whether it can be undone, the period and every condition; the options that change the answer are listed; local undo commands have been tried for real. Cloud rules can ship marked as not tried.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
