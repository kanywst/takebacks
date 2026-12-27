# Scalability Design: `u3-exact-answers`

How `scalability-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and `contract-summary.md`. There is no server, so nothing is balanced, divided or scaled.

## The Number of Cases (NFR1.8)

One function lists the cases of an option and of a part of a name, as BR14.1 says. The program and the test use the same one, so the test counts what the program would do.

| What | Cases |
| --- | --- |
| An option that no test of the rule looks at | 1 |
| An option with allowed words that a test looks at | One for each word |
| An option with any value that a test looks at | One for each value that a test names, and one more |
| A part of a name | One for each start that a test names, and one more |
| Whether a thing is named | 2, only when a test looks at it and a word that can add words may name it |

- The test multiplies them for each rule and refuses more than 100. It reads the rules from the catalogue, so a new rule is counted without anybody thinking of it. A made-up rule with 101 cases or more has to be refused.
- Whether a list of cases is complete is not tested with this function but with the real values of NFR5.6, which are written by hand.

## Many Things

See "Many Things Without Many Comparisons" in `performance-design.md`.

## Limits

This changes the table of U1:

| What | Limit | What happens there |
| --- | --- | --- |
| Things in one command | None of its own | The length of the text ends it |
| Results in one answer | The number of different groups that the rule can give | Each has its heading |
| Cases of one rule | 100 | The tests fail, so the rule cannot be merged |

## More Rules

U4 and U6 add files with rules and change no code. For that, every part of the form is used by a test rule here (NFR9.11). NFR1.4 of U1 is measured with a rule that has the new parts.
