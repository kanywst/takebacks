# Scalability Design: `u2-quote-check`

How `scalability-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and `contract-summary.md`.

## One Line for Each Site (NFR6.4)

Pages are put together by the host name in the address of the rule. Each site gets one goroutine that goes through its pages in order. The connection stays open between pages of the same site. Nothing else limits the number of requests, because there are only 13 sites.

## Memory (NFR4.9)

| Point | Design |
| --- | --- |
| Reading | At most 13 pages at once, each at most 10,000,000 bytes and the room that its buffer needs to grow |
| Making the text | One page at a time in the whole program. The others wait with their bytes |
| Looking up | At once, by the goroutine of the site. Only the results and the last address go on, and the text is dropped |
| Together | About 13 times 20 MB for reading and 40 MB for one text, so 300 MB. Go may use twice that before it cleans up, which is 600 MB |

This changes the order in `functional-spec.md` (settled here): W2 step 4 does not keep the text, and step 1 of W4 happens for each page as soon as it is read. The results are the same, because a quote belongs to one page only. PageText in `entities.md` lives until its quotes are looked up. The deadline changes nothing either: a page counts only when its results came in before it.

The test runs twice:

| Run | Pages | Time |
| --- | --- | --- |
| Large pages | 200 on 13 sites, all just below the limit, half of them packed | About 2 GB from the same computer, read without waits |
| Pages without end | 13, one on each site. Every try stops at the limit | A little more than the waits of 5 and 20 seconds |

NFR4.9 asks for 200 pages in the second run too. That is changed here: the waits are real in it, so it would take at least 7 minutes, and 13 at once already need the most memory.

The test runs on Linux in the `timing` job. The sites are in the test, and the check is a process of its own, as in "How the Exit Codes Are Tried" of `reliability-design.md`. The test reads the highest use of memory of that process after its end.

## What Grows Next

| When | Then |
| --- | --- |
| A normal run takes more than 10 minutes | The rule of one page at a time for `docs.aws.amazon.com` is looked at again |
| Several quotes stand on the same page | Nothing changes. The page is read once |
