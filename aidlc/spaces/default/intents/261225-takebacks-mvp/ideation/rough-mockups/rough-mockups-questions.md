# Rough Mockups Questions

takebacks has no screens. Its interface is the text it prints in a terminal, its exit codes and its `--json` output.

## Q1. [Product owner] How the command is given

- A. As one quoted argument, as in the brief, or on standard input for commands that are hard to quote
- B. As one quoted argument only
- C. Without quotes, after `--`
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. As one quoted argument, or on standard input (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q2. [Designer] The first line

The first line should answer the question by itself, for someone who reads nothing else.

- A. The answer word, then the time limit and how much is left, for example `UNTIL 2027-01-02 03:10 (6 days 22 hours left)`
- B. The answer word and the time limit only, as in the brief
- C. A full sentence, for example `You can undo this until 2027-01-02 03:10`
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. The answer word, then the time limit and how much is left (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q3. [Designer] The answer that depends on earlier setup

The brief asks whether `IF` is clear enough, or whether the first line should name the condition.

- A. Name the condition in the first line, for example `IF versioning was on for the bucket`, and show the command that checks it as the first item below
- B. Print `IF` alone in the first line, with the condition below
- C. Replace the word, for example `MAYBE`
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Name the condition in the first line, with the check command first below (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q4. [Developer] Exit codes

An agent or a script may run the command only when takebacks succeeds, as in `takebacks '...' && ...`. So success should mean "can be undone", and nothing less certain.

- A. 0 for `YES` and `UNTIL`; a different code above 2 for each of `IF`, `NO` and `DON'T KNOW`; 2 for wrong usage
- B. 0 for `YES`, `UNTIL` and `IF`; other codes for the rest
- C. 0 whenever takebacks gives an answer; scripts read `--json`
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. 0 only for `YES` and `UNTIL`; 2 for wrong usage; a different code above 2 for each of the rest (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q5. [Designer] Before and after the command

The output is ordered for a person who has already run the command. What should someone see who has not run it yet?

- A. The same layout. Without a "ran" time, the first line gives the length, for example `UNTIL 7 days after you run it`
- B. A separate mode with its own layout
- C. The same layout, always assuming the command ran just now
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. The same layout, with a length instead of a date (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Q6. [Designer] Accessibility and appearance

- A. Plain text that makes sense without colour. Colour only in a terminal, and off when `NO_COLOR` is set. No symbols that a screen reader skips, lines that fit in 80 columns where possible, and output in English only
- B. The same as A, with output in Japanese too
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Plain text that makes sense without colour, in English only (**Mode:** chat; the proposal shown was accepted with "ぜんぶやれ")

## Consolidated Summary Confirmation

- Input: one quoted argument, or standard input.
- First line: the answer word, then the time limit and how much is left.
- `IF`: the first line names the condition, and the command that checks it comes right below.
- Exit codes: 0 only for `YES` and `UNTIL`; 2 for wrong usage; a different code above 2 for each of `IF`, `NO` and `DON'T KNOW`.
- Before the command has run: the same layout, with a length instead of a date, for example `UNTIL 7 days after you run it`.
- Appearance: clear without colour, colour only in a terminal and off with `NO_COLOR`, English only.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
