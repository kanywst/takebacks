# Observability Design: `u2-quote-check`

How `observability-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and C6 in `contract-summary.md`.

## What a Run Shows

| Signal | Where | For whom |
| --- | --- | --- |
| Red or green | The list of runs, and the release that called the check | The maintainer |
| The hash of the commit (NFR4.17) | The step before the check | Whoever compares it with a release |
| One line for each problem (NFR4.15) | Standard output | The maintainer |
| The totals (NFR4.16) | The last line of standard output | The maintainer |
| Wrong usage, an empty list, a failed write, a crash | Standard error | Whoever changes the check |

## The Lines

The lines are those of `functional-spec.md`. One function writes all of them. It takes the word at the start from a fixed set, and makes every other part safe before it is put in. A line cannot be written in another way.

The totals are counted from the same results as the lines, and not along the way. A check in the tests reads every report again: the three numbers of the quotes add up to the length of the list, those of the pages too, and there is one line for each result that is not good.

## Who Is Told

GitHub tells the person who created the schedule or changed it last. No message is sent by us (BR5.4). A week without a run is not noticed by anybody. `reliability-requirements.md` says why that is accepted.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Marks of GitHub such as `::error::` | They would make the report depend on GitHub, and it is just as easy to read without them |
| The summary page of a run | The same, and the report is short |
| Lines for quotes that were found | They would hide the ones that matter. The totals show that all were looked at |
