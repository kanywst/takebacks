# NFR Design Questions: `u1-first-answers`

Most of this design follows from the approved requirements. A draft of it was written before these questions were asked. It is changed or confirmed with the answers here. These are the choices in it that could have gone another way.

## Q1. [Product] What an internal error shows

A crash text from Go can hold a part of the command, and so a name or a secret. People post error messages in public reports.

- A. The step and the place in our code, such as "while deciding (internal/engine/match.go:120)". The crash text is left out, and the message says so little that a report may need a question back
- B. The crash text as well. Finding the bug is easier, but a part of the command may end up in public
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The step and the place only (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q2. [Security] How the code is kept from touching anything

- A. A list of the packages and functions that our code may use. Anything else fails the tests until it is added with a reason
- B. A list of what is forbidden. It needs less care, but the last review already found functions that were missing from it
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. A list of what is allowed (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q3. [Quality] Which check blocks a merge

- A. One last job that passes only when all the others passed. The setting on GitHub names only this one, so a new job is never forgotten
- B. Every job is named in the setting. Each new job needs a change of the setting
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One last job (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Consolidated Summary Confirmation

- An internal error names the step and the place in our code, and never the crash text (Q1)
- Our code may use only a short list of packages and functions, and tests watch over it (Q2)
- One last job collects all checks and is the only one that GitHub requires (Q3)
- The whole output is built in memory and written with one call
- No cache, no threads of our own, no retry. The clock is read once, at the start
- The four open points of the last review are settled: how much of an endless input may be read, the check of the workflow file, the list of functions, and the closed-in test shell

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
