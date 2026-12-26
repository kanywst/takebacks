# Performance Design: `u1-first-answers`

How `performance-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and `contract-summary.md`.

The program does very little: it reads up to 64 KiB, compares some words and prints a page of text. The design keeps it that way. There is no cache, no pool and no work in parallel, because there is nothing to wait for.

## Where the Time May Go

| Step | Budget | How it stays small |
| --- | --- | --- |
| Start of the program | 100 ms | Little is done before the arguments are read: the rules are plain values in the program. No file is read and no pattern is compiled |
| Reading the text (W4) | 40 ms | One pass from left to right, which never goes back |
| Matching and deciding (W5 to W7) | 20 ms | A few comparisons per word |
| Writing (W8) | 40 ms | The text is built once in memory and written with one call |
| Together (NFR1.1, NFR1.2) | 200 ms | |

The budgets are upper ends on a shared runner. Only the sum is tested.

## Time That Grows With the Length (NFR1.3)

- The reader looks at each byte a fixed number of times. Pieces of a word are collected in a buffer and not joined one by one, which would copy the beginning again and again.
- Nested signs such as `${...}` are followed with a counter and not by starting over.
- Making a part safe and cutting it stops after 40 columns. Only commands have the whole name.
- Breaking lines goes once over the text.

## Measuring

| Test | What it does | Where |
| --- | --- | --- |
| NFR1.1 | Starts the built program 100 times, 20 for each of the five commands, and takes the time from start to end | Linux runner |
| NFR1.2 | The same 100 times for each of the two long shapes, through standard input, because a single argument may be shorter than that on some systems | Linux runner |
| NFR1.3 | Reads both lengths of both shapes 60 times inside a test, leaves out the first 10, and compares the middle values | Linux runner |
| NFR1.4 | See `scalability-design.md` | Linux runner |

- The four run in a job of their own, one after the other, with nothing beside them.
- The job prints the five slowest times and the middle one, also when it passes. So a slow change shows before the limit is reached. Go shows this only with `-v`, so the job uses it.
- Like the watching test, they run only when a variable is set. The job fails when one of them did not run and pass. How, stands in "Tests That Run Only in the Workflow" in `security-design.md`.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Finding rules with an index | 25 to 50 rules are compared faster than an index is built. NFR1.4 shows when that changes |
| Comparing with the last run instead of a fixed limit | It needs stored results and fails for reasons that lie in the runner |
