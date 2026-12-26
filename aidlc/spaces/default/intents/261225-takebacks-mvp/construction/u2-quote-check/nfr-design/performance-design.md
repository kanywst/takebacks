# Performance Design: `u2-quote-check`

How `performance-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and `contract-summary.md`.

## Time That Grows With the Page (NFR4.8)

| Step | How it stays in proportion |
| --- | --- |
| Leaving out tags and hidden parts | One pass forwards. When the end of a comment, an element or a tag is looked for and not found, the page is over. So the same search never starts twice |
| Collecting the text | Pieces go into one buffer |
| Character references | One pass by the package `html` of the standard library, over the finished text |
| Plain form | One pass |
| Looking for a quote | The search of the standard library. When a place is not a whole quote (BR3.6), it goes on one character later |

What each of the five shapes does:

| Shape | What happens |
| --- | --- |
| Many paragraphs | Each tag becomes a space |
| Only `<` | Each one is text, decided by the next character |
| `<template>` never closed | The number goes up. The page ends without text |
| Comments never closed | The first one has no end, and the page is over |
| Only references | One pass |

The timing test builds the five pages, takes the time for text and 50 lookups, and prints all five times. It is one more marked test in the `timing` job of `checks.yml`.

## Limits of a Run (NFR4.7)

The design of the deadlines is in `reliability-design.md`. One page that never answers is over after 115 seconds, so a test with a few of them would end in time without any limit. The test therefore has two sites with 12 pages each, which would take 23 minutes. One sends a byte every 10 seconds, and the other never answers. On the clock of `testing/synctest`, it checks that:

- the start function returns not before 20:00 and not after 20:05
- the first pages have the problem `no answer within 30 seconds`, and those that were left have `the run took more than 20 minutes`
- the exit code is 1

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Asking for several pages of a site at once | Impolite, and not needed (BR2.6) |
| Keeping pages between runs | A kept page is what must not be trusted here |
