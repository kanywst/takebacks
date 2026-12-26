# Scalability Requirements: `u2-quote-check`

Built on NFR4 in `requirements.md`, on `functional-spec.md`, on BR1.2, BR2.4 and BR2.6 in `rules.md` and on C6 in `contract-summary.md`.

## What Can Grow

| What | Today | Expected | Limit |
| --- | --- | --- | --- |
| Rules | 5 | At least 25 after U4, about 50 with U6 | None |
| Pages | 19 | About 200, most of them on `docs.aws.amazon.com` | The 20 minutes. One site is read page by page, so 200 pages there have 6 seconds each |
| Sites | 4 | 13 | All at the same time |
| Size of a page | Below 1 MB | The same | 10,000,000 bytes after unpacking |

The 200 pages are an estimate from today's four pages per rule.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR4.9 | Large pages do not fill the memory | With 200 pages on 13 sites, all just below the limit and half of them packed, the program never holds more than 1 GB. The same with pages without end. To get there, the quotes of a page are looked up as soon as it is read, and its text is not kept | A test on the Linux runner. The check runs in a process of its own, without the sites, and the highest use of memory of that process is read from the system |
| NFR6.4 | More pages do not mean more requests at once | With 200 pages on one local site, there is never more than one open request to it, and each page is asked for once when it answers | A test that counts them |

## When to Look Again

If a normal run takes more than 10 minutes, half of its limit, the rule of one page at a time (BR2.6) is looked at again. The time of each run is on GitHub.

## Does Not Apply

Load balancing, automatic scaling and data growth need a server or stored data. There is neither.
