# Functional Design Questions: `u2-quote-check`

These are the points of the quote check that no approved document settles.

They rest on a trial of 2026-12-27 from the maintainer's machine. It fetched the 19 pages of the five rules and one page of each documentation site in `docs/sources.md`, once each. Every page answered with status 200, and all 29 different quotes were found. The shortest page had about 2,400 characters of text.

## Q1. [Product] A page that sends the reader to another address

`docs.aws.amazon.com` sends a page that does not exist to the start page of its guide, with status 200. So a status alone does not show that a page is still there. Other sites answered with an error status.

- A. Follow it, over `https` only. A quote that is on the last page counts as found, and the log notes the new address. A page listed under "pages read" has no quote that could prove it, so there another address counts as not read. A slash added at the end is the same address
- B. Any other address counts as not read, for quotes too. A site that only renames its addresses then stops every release
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Follow it, with another address counting as not read for "pages read" (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q2. [Architect] How a page becomes plain text

The trial shows that it matters where a tag stands. In `<code>EnableKey</code>.` the tag has to vanish, and between two table cells it has to become a space. With a space for every tag, nine of the 29 quotes were not found.

- A. Our own small reader. Tags inside a line vanish, all others become a space. Scripts, styles, comments and other parts that no reader sees do not count. A mistake in it gives "missing", which someone looks at
- B. The library `golang.org/x/net/html`. It reads all of HTML, but it would be the first dependency in `go.mod`, and the choice between nothing and a space would still be ours
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Our own small reader (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q3. [Architect] When a page has no readable text

A site can answer with status 200 and a page that only says "Enable JavaScript" or "Checking your browser".

- A. Fewer than 500 characters of text count as not read. Every page in the trial had more than four times as much. A longer page of that kind gives "missing" for its quotes, so the run fails too
- B. Only a page without any text counts as not read
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Fewer than 500 characters count as not read (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q4. [Architect] How it treats the sites

- A. One page at a time for each site, different sites at the same time. After a failed try it waits 5 seconds, then 20. Every kind of failure is tried again in the same way. A page of more than 10 MB counts as not read. The largest one in the trial had about 0.5 MB
- B. Everything one after another. Simple, but three sites that do not answer hold up all the others
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One page at a time for each site, waits of 5 and 20 seconds, at most 10 MB (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q5. [Product] How it introduces itself to the sites

Each request carries the name of the program that sends it.

- A. `takebacks-quotecheck (+https://github.com/kanywst/takebacks)`. The owner of a site can see what it is and where to complain
- B. The name that Go sends by itself, `Go-http-client`. The trial used it, and every site answered. It says nothing about who asks
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. By name, with the address of the repository (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Consolidated Summary Confirmation

- A page may move: its quotes are looked up at the new address, and the log notes it. For a page listed under "pages read", another address counts as not read.
- We write our own small reader for the text of a page. Tags inside a line vanish, all others become a space, and what no reader sees does not count.
- Fewer than 500 characters of text count as not read.
- One page at a time for each site, different sites at the same time, with waits of 5 and 20 seconds between the three tries, and at most 10 MB for each page.
- The check introduces itself by name, with the address of the repository.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
