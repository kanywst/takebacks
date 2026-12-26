# Delivery Planning Questions

The questions decide in which order the six units are built. A Bolt is one build pass over a piece of the work, ending in something that runs. Which unit needs which is already settled in `unit-of-work-dependency.md`.

## Q1. [Delivery] What to build first

Practices already fix that the thin slice from end to end comes first. This is about what follows it.

- A. The riskiest part next. After the slice (U1) comes the quote check (U2), because it shows early whether the documentation sites answer GitHub's servers. Then exact answers (U3), the rules (U4), the release (U5), and the extras (U6)
- B. The most valuable part next. After the slice come exact answers and the rules, and the quote check only just before the release
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The riskiest part next: U1, U2, U3, U4, U5, U6 (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Delivery] Whether to score the work

WSJF is a way to rank work by its value and urgency, divided by its size.

- A. No scores. Six units with fixed dependencies leave only two real choices: where U2 goes, and whether U5 or U6 comes first. The reasons are written down in words
- B. Score every unit with WSJF, with the same weight on value, urgency and risk
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. No scores, the reasons in words (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Delivery] How big one Bolt is

- A. One unit is one Bolt, so there are six. The rules (U4) still go in as several pull requests, one for each command or for a few commands of the same tool
- B. Fewer and larger Bolts, for example U2 together with U3, and U5 together with U6
- C. Split the rules into one Bolt for each kind of tool, so that there are eight
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. One unit is one Bolt, and U4 goes in as several pull requests (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Delivery] One after another, or side by side

- A. One after another. Each unit is designed, built, checked and shown to the maintainer before the next one starts. This is also the setting saved for this work
- B. U2 and U3 at the same time after U1. It may be faster, but two units wait for the same person's approval
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One after another (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Delivery] What to do when something outside holds the work up

Two things come from outside. A push, a setting on GitHub and a release wait for the maintainer's go. A documentation site may refuse requests from GitHub's servers.

- A. Work goes on where it can. If the go for the first run of the quote check on GitHub is not there yet, U3 starts, but U4 does not start before that run. If a site refuses, the same statement is looked for on another official page. If there is none, the rule is left out of the release
- B. Stop and wait each time
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Work goes on where it can, and U4 waits for the first run on GitHub (**Mode:** chat; the proposal shown was accepted with "done")

## Q6. [Delivery] The biggest worry

- A. A rule that promises too much. So the slice uses real, fully checked rules, and the test that an unknown part never improves an answer comes in U1 and runs over every later rule
- B. Too few people using it. So the release comes as early as possible, with fewer than 25 rules. This would change an approved requirement
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. A rule that promises too much (**Mode:** chat; the proposal shown was accepted with "done")

## Q7. [Delivery] The command that checks each finished unit

After each unit one command runs all tests and checks before the maintainer is asked. There is no code yet, so there is nothing to run now.

- A. Choose it when U1 has code. It is shown to the maintainer for approval before the first check. It has to run the tests, the coverage check, the linters, and the built program with one real command for each kind of answer
- B. Fix its name now, before the script exists
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Choose it when U1 has code (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- Order: U1 the slice, U2 the quote check, U3 exact answers, U4 the rules, U5 the release, U6 the extras. After the slice the riskiest part comes first.
- No scores. The reasons for the order are written in words.
- One unit is one Bolt, so there are six. U4 goes in as several pull requests.
- One after another. Each unit is finished and shown before the next one starts.
- The one exception: when the go for the first run of the quote check on GitHub is missing, U3 may start. U4 waits for that run.
- A site that refuses GitHub: another official page, or the rule is left out of the release.
- The biggest worry is a rule that promises too much, so its tests come in U1.
- The command that checks each unit is chosen and approved when U1 has code.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
