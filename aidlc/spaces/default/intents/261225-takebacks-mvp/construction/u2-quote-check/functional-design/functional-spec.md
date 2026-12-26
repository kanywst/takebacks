# Functional Specification: `u2-quote-check`

How the quote check works, step by step. It looks up every quote of the rules on its page and fails when one is not there or a page could not be read.

Built on `unit-of-work.md`, `unit-of-work-story-map.md`, `stories.md`, `requirements.md`, `components.md` and `contract-summary.md`. The data is defined in `entities.md` and the decisions in `rules.md`. This file is the source for the order of steps, the states and the lines of the report. `Q1` to `Q5` are the answers in `functional-design-questions.md`.

## Stories

From `stories.md`, this unit implements US6.1 completely. It also checks whether the pages under "pages read" can still be reached (design finding R-23).

## Workflows

### W1. One Run

1. With any argument, say how to call it and end with exit code 2 (BR1.4).
2. Take the quotes and pages of the rules that ship (BR1.1). Without a quote, end with exit code 2 (BR1.3).
3. Put them together by page (BR1.2), and the pages by site.
4. Start all sites at the same time. Each site goes through its pages one by one (W2).
5. When all are done, or after 20 minutes (BR2.7), give every quote and every page its result (W4).
6. Write the report (W5) and end with the exit code (BR5.1).

### W2. Reading One Page

1. Ask for the page and follow it when it moves (BR2.3).
2. Check the status and the kind of the answer, and read it to its end (BR2.2, BR2.4).
3. Make the text (W3). Fewer than 500 characters are a failure too (BR2.5).
4. If all went well, keep the text and the last address. The page is read.
5. If something failed, wait and start again at step 1, up to three tries in all (BR2.1). Then keep the problem of the last try. The page is not read.

### W3. From HTML to Text

1. Go through the page once, from left to right.
2. Leave out what no reader sees (BR3.1).
3. Drop each tag inside a line, and put a space for every other tag (BR3.2, BR3.3).
4. Read the character references in what is left (BR3.4).
5. Bring the text into its plain form (BR3.5).

### W4. Giving the Results

1. For each quote, bring it into the same plain form and look for it in the text of its page (BR3.6, BR4.1).
2. For each page under "pages read", compare its last address with its own (BR4.2).
3. For each page with a quote that was found at another address, keep the new address for the report (BR4.3).

### W5. Writing the Report

1. Sort by page, then by quote.
2. Write the lines for the problems, then those for moved pages, then the totals (BR5.2, BR5.3).

### W6. The Workflow on GitHub

1. It starts by its schedule, by hand or by a call (BR6.1).
2. It checks out the commit it was given, or the one of the run, and writes the full hash (BR6.2).
3. It runs the check. The run is red when the exit code is not 0.
4. It does nothing with the result. A person reads the log.

## Lines of the Report

`...` stands for the quote or the address. A quote stands in double quotes, as the rule has it.

| Case | Line |
| --- | --- |
| A quote is not on its page | `missing: aws s3 rm: "..." on https://...` |
| The same, and the page moved | `missing: aws s3 rm: "..." on https://... (moved to https://...)` |
| A page with quotes was not read | `not read: aws s3 rm: "..." on https://... (status 503)` |
| A page under "pages read" was not read | `not read: docker volume rm: https://... (status 404)` |
| The same, because it moved | `not read: docker volume rm: https://... (moved to https://...)` |
| A quote was found, but at another address | `moved: https://... to https://...` |
| Totals | `quotes: 29 found, 0 missing, 0 not read; pages read: 2 there, 0 not read` |

Several rules that need the same quote stand in one line, A to Z, with commas between them. The report goes to standard output. Wrong usage, an empty list and failures inside go to standard error.

The problem in brackets is one of these:

| Problem | When |
| --- | --- |
| `status 503` | Any status other than 200 at the end |
| `no answer within 30 seconds` | The try took too long |
| `no connection` | The site could not be reached, or its certificate was not accepted |
| `not HTML`, `not UTF-8` | The kind of the answer |
| `the answer ended early` | Fewer bytes than announced, or a broken connection |
| `more than 10 MB` | BR2.4 |
| `fewer than 500 characters of text` | BR2.5 |
| `moved to an address without https`, `moved more than 10 times` | BR2.3 |
| `the run took more than 20 minutes` | BR2.7. The page was not started, or not finished |

## States

### A Page

```mermaid
stateDiagram-v2
    [*] --> Waiting
    Waiting --> Trying: its turn at this site
    Trying --> Read: a text of 500 characters or more
    Trying --> Pausing: failed, first or second try
    Pausing --> Trying: after 5 or 20 seconds
    Trying --> NotRead: failed, third try
    Waiting --> NotRead: 20 minutes are over
    Trying --> NotRead: 20 minutes are over
    Pausing --> NotRead: 20 minutes are over
    Read --> [*]
    NotRead --> [*]
```

In words: a page waits for its turn, is tried up to three times with a pause after the first and the second failure, and ends as read or not read. The end of the 20 minutes turns every page that is not done into not read.

## Entities at a Glance

Derived from `entities.md`.

```mermaid
erDiagram
    PageText ||--o{ QuoteResult : "is searched for"
    PageText ||--o| PageResult : "shows whether it is there"
    QuoteResult ||--|{ QuoteUse : "names the rules of"
    PageResult ||--|{ PageUse : "names the rules of"
    Report ||--|{ QuoteResult : contains
    Report ||--o{ PageResult : contains
```

In words: each page is read once and gives a text. The quotes of that page are looked up in it. A page under "pages read" also has to be at its own address, whether it has quotes or not. The report holds all results, with the rules that need them.

## Rules at a Glance

Derived from `rules.md`.

| Rules | In short |
| --- | --- |
| BR1.1 to BR1.4 | The list comes from the rules that ship. Each page is fetched once |
| BR2.1 to BR2.8 | Three tries of 30 seconds, `https` only, at most 10 MB, at least 500 characters, 20 minutes in all |
| BR3.1 to BR3.6 | Tags, white space and typographic quote marks do not count. Letter case does. Only whole quotes are found |
| BR4.1 to BR4.3 | Not read is never found. A page under "pages read" has to be at its own address |
| BR5.1 to BR5.4 | Exit code 0 only when everything was found and read. Nothing is changed |
| BR6.1 to BR6.4 | Weekly, by hand or by call, for an exact commit, with read-only rights |

## Examples Across the Steps

The quote is `To enable the KMS key, use EnableKey.` unless the row says otherwise.

| Page has | Result | Exit code |
| --- | --- | --- |
| `<p>To enable the KMS key,` line break `use <a href="x"><code>EnableKey</code></a>.</p>` | found | 0 |
| `to enable the KMS key, use EnableKey.` | missing, letter case | 1 |
| `To enable the KMS key, call EnableKey.` | missing, wording | 1 |
| The sentence only inside a comment or a script | missing | 1 |
| `enable-key --key-id &lt;value&gt;`, for the quote `enable-key --key-id <value>` | found | 0 |
| `you can&#8217;t retrieve`, for the quote `you can't retrieve` | found | 0 |
| `within 130 days`, for the quote `30 days` | missing | 1 |
| `restore-db-instance`, for the quote `restore-db` | missing | 1 |
| `1<!-- > -->30 days`, for the quote `30 days` | missing, because nothing stands between `1` and `30` | 1 |
| `<svg/>` and then the sentence | found | 0 |
| `<template>a<template>b</template>`, the sentence, `</template>` | missing, because it is inside the outer one | 1 |
| Status 503 twice, then the page | found | 0 |
| Status 503 three times | not read | 1 |
| Status 200 and only `Checking your browser` | not read | 1 |
| The page is gone, and the site sends its start page with status 200 | missing for a quote, not read for a page under "pages read" | 1 |
| The page has a new address and still has the quote | found, with a `moved` line | 0 |
| The same, and the page also stands under "pages read", such as the reference page of `docker volume rm` | the quote is found, the page is not read | 1 |

## What This Changes in Approved Documents

| Document | Change |
| --- | --- |
| `contract-summary.md`, C6 | The output also has a line for each page that moved. It is not a problem. The run ends within 20 minutes. An argument gives exit code 2 |
| `components.md`, QuoteResult | It also has the rules that need the quote. A page under "pages read" has a result of its own, PageResult |

Nothing changes for U5: the workflow, its inputs and the exit codes are those of C6.

## Not Covered on Purpose

| Point | Why |
| --- | --- |
| A page under "pages read" that mentions a way back since it was read | No program can tell. The maintainer reads these pages again when a date is renewed (FR8.6) |
| A page under "pages read" whose site answers with status 200 at the same address and shows something else | No program can tell that either. On 2026-12-27, all 13 sites were asked for a page that does not exist. `docs.aws.amazon.com` moved to a start page, and all others answered with an error status |
| A quote that is still there, while the text around it now says something else | Same reason |
| Pages that show their text only after a script has run | All 13 sites of `docs/sources.md` have it in the page itself. Such a page gives "missing" or "not read", never "found" |
| Text that a style hides | BR3.1. It would take a browser to know |
| Which sites answer GitHub | The first run there shows it. `bolt-plan.md` says what happens then |
