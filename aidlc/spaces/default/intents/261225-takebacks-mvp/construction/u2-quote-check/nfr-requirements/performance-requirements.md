# Performance Requirements: `u2-quote-check`

Built on NFR4 in `requirements.md`, on `functional-spec.md`, on BR2.1, BR2.4, BR2.6 and BR2.7 in `rules.md` and on C6 in `contract-summary.md`.

Nobody waits in front of the quote check. It has to end, and it has to end with a list. NFR1 is about the answers of `takebacks` and does not apply here.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR4.7 | A run always ends in time | The report is written and the program has ended at most 5 seconds after the 20 minutes of BR2.7, also when a site never answers or sends one byte at a time | Tests with a local site and a clock that the test moves on |
| NFR4.8 | No page is slow to read | Turning a page of 10,000,000 bytes into text and looking up 50 quotes in it takes 5 seconds or less, for each of the five shapes below | A timing test on the Linux runner, in every pull request |

The five shapes that fill the 10,000,000 bytes:

- Plain text in many short paragraphs
- Only the character `<`
- `<template>` opened again and again and never closed
- A comment opened again and again and never closed
- Character references such as `&amp;`, and nothing else

Each of them makes a careless reader start again from every point, so that the time grows much faster than the page.

## How Long a Run Takes

| Case | Time |
| --- | --- |
| One page that never answers | 3 tries of 30 seconds and waits of 5 and 20 seconds, 115 seconds |
| A site with more than 10 such pages | Ends at 20 minutes. The pages that are left are not read |
| All sites answer | No target. It is written in the log by GitHub |

## Not Set

| Item | Why |
| --- | --- |
| Pages per second | Asking politely matters more than speed (BR2.6) |
| Memory | Follows from `scalability-requirements.md`, NFR4.9 |
