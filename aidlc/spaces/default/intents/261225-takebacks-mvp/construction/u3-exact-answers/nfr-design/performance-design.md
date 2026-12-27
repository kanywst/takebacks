# Performance Design: `u3-exact-answers`

How `performance-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and `contract-summary.md`. As in `u1-first-answers`, there is no cache on disk, no pool and no work in parallel.

## Where the Time May Go

The sum stays 200 ms. For the longest input, the parts are:

| Step | Budget | How it stays small |
| --- | --- | --- |
| Start of the program | 50 ms | As in U1. The rules are plain values |
| Reading the text (W4) | 20 ms | As in U1, one pass |
| Matching (W5) | 20 ms | Names that came before are found in a set, not by going through a list |
| Deciding (W6) | 20 ms | Each kind of name is decided once, see below |
| Filling and putting together (W7) | 40 ms | Each result is filled once, see below |
| Writing (W8, W10) | 50 ms | The output is built once in memory and written with one call |

The budgets are upper ends on a shared runner. Only the sums of NFR1.5 and NFR1.6 are tested.

## Many Things Without Many Comparisons

Up to 16,000 things can be named. Comparing each with each other would be 128 million comparisons. Three choices avoid that.

1. **Each kind of name is decided once.** The tests of a rule ask only whether a part of the name starts with one of a few texts. For each name, the answers to these questions are written down: yes, no or open. Names with the same answers have the same possible outcomes, so the cases are gone through once for each different set of answers. The number of these sets depends on the rule and not on the number of names.
2. **Names are put together before anything is filled.** Two results that come from the same possible outcomes, with the same answer, reason, condition and limit, can differ only in their names. So names are collected under these few facts, in the order of the command. For each group, the rows of the rule are then chosen: losses, checks, steps, notes, claims and pages, still with their places open. Groups with the same facts and the same rows become one, also when they come from different outcomes (BR16.2). Only then are the rows filled, once for each name.
3. **Entries that are the same are left out with a set.** Text and command together are the key. The order comes from a list and never from the set, because the order of a Go map changes.

So the work grows with the number of names plus the number of groups, and each command is written once for each name.

## Names in a Loss

- The engine joins all names once and puts the result into each loss (BR16.3). The JSON shows it as it is.
- The text shows each name cut after 40 columns. The writer joins the cut names once, and replaces the joined full names by them in each loss. U1 goes through all names for each loss and through the whole loss for each name, which would be 16,000 times 64 KiB.

## Writing the JSON

`encoding/json` writes into memory. The step that hides signs then goes over the bytes once. It copies whole stretches of ASCII and stops only at the few signs that need work.

## Measuring

| Test | What it does | Requirement |
| --- | --- | --- |
| `TestSpeedOfAnswers` | As in U1, and the five commands a second time with `--json`, judged by themselves | NFR1.5 |
| `TestSpeedOfManyThings` | 100 runs of the built program with shape A as text and 100 with `--json` | NFR1.5 |
| `TestSpeedOfLongRows` | Shapes B and D, 100 tries for each form, from the call to the finished output, inside a test with the test rules | NFR1.6 |
| `TestTimeGrowsWithThings` | Shapes A to D in both forms with 4096 and 65536 bytes, 60 tries each, the first 10 left out, middle values compared | NFR1.7 |

- All four run in the job `timing` of U1, one after the other. At their limits they take about four minutes together, and the job may take ten.
- As in U1, they print the middle time and the slowest five.
- Shape D needs a rule with 100 cases for one thing. It has one option with ten allowed words and nine starts of names, which give ten cases with "none of them". The option is given as `--mode "$MODE"`.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| A limit for the number of things | It would leave out names, or refuse a command that can be judged |
| Several threads | U1 has none, so that every crash is caught in one place. The work is small enough |
| Writing the JSON piece by piece to the output | A failure in between would leave half an object (NFR4.3) |
