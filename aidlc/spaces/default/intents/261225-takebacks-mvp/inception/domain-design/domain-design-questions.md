# Domain Design Questions

One program, no server, no database and one maintainer are settled in `requirements.md`. Asked here is how the code is divided and who owns what.

## Q1. [Architect] The building blocks

- A. Six: CommandLine (arguments, input, exit codes), CommandReader (splits the text into words, runs nothing), RuleCatalogue (the rules and their evidence), AnswerEngine (decides what is certain, and the time), Presenter (text and JSON), QuoteChecker (looks for the quotes on their pages)
- B. Three: one for reading and deciding, one for the rules, one for the output
- C. One for each vendor, with its own reading and deciding
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Six building blocks (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Architect] What a rule is

- A. Data only, written as Go values, one file per command. The compiler checks the form, and a rule cannot run code of its own
- B. Data in JSON files that are built into the binary. Easier for people who do not write Go, but the form is checked only when the tests run
- C. A Go function per command, free to do anything
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Data only, as Go values, one file per command (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Architect] Who lowers an answer when something is not certain

- A. Only AnswerEngine. A rule states what the documentation says, and one shared place deals with variables, unknown options and periods. "Never better than certain" is then built and tested once
- B. Each rule for itself
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Only AnswerEngine (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Architect] Where the quote check lives

- A. A second program in the same repository. The released tool holds no network code at all
- B. A hidden option of takebacks
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. A second program in the same repository (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Designer] One command, several things, different answers

The first line shows the worst answer (FR2.6). The review of the mockups asked what happens to the rest (R-03).

- A. The answer keeps one result for each thing. The first line and the exit code come from the worst one, and `undo`, `lost` and the other rows are shown for each thing under its name
- B. Only the worst one is kept, and one line says to ask about the others one at a time
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One result for each thing, and the worst one gives the first line and the exit code (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- Six building blocks: CommandLine, CommandReader, RuleCatalogue, AnswerEngine, Presenter and QuoteChecker.
- A rule is data written as Go values, one file per command, with no code of its own.
- Only AnswerEngine lowers an answer when something is not certain.
- The quote check is a second program in the same repository, and the released tool holds no network code.
- When things get different answers, each keeps its own result. The worst one gives the first line and the exit code.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
