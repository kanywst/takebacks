# Reliability Design: `u2-quote-check`

How `reliability-requirements.md` is met, with NFR4.10 from `security-requirements.md` and NFR4.7 from `performance-requirements.md`. Built also on `functional-spec.md`, `tech-stack-decisions.md` and C6 in `contract-summary.md`.

## Not Read Until Proven

Every quote and every page starts as "not read". Only a page that went through all checks of BR2.1 to BR2.5 can change that. The exit code is counted from the results at the end: 0 needs every single one to be good, at least one quote, and a report that was written. Anything that is forgotten or lost on the way is therefore a failure.

```mermaid
flowchart TD
    A[Arguments?] -- yes --> E2[Message, code 2]
    A -- no --> L[Any quote?]
    L -- no --> E2
    L -- yes --> S[All results: not read]
    S --> P[Sites hand in pages one by one]
    P --> D{All pages in, or 20 minutes over}
    D --> W[Write the report with one call]
    W -- fails --> E2
    W -- all good --> E0[Code 0]
    W -- else --> E1[Code 1]
```

In words: wrong usage and an empty list end at once with code 2. Otherwise results come in until all are there or the time is over. Then the report is written, and the code follows from the results.

## Time Limits (NFR4.7, NFR4.14)

| Limit | Design |
| --- | --- |
| 20 minutes for the run | One deadline above everything. The part that collects results waits for the next page or for the deadline, and never for a site. So a reader that is busy cannot hold up the report |
| 30 seconds for a try | A deadline below that one, from the request to the last byte |
| 5 and 20 seconds between tries | A wait that also ends with the run |
| A page that comes in after the deadline | It is ignored. The report is written from one goroutine only |

Making the text is not part of the 30 seconds, because it does not depend on the site. The deadline of the try is looked at for the last time when the last byte is there. A page that turns out to be too short after that has that problem and not `no answer within 30 seconds`.

## Which Problem Is Reported

The first that fits:

1. The deadline of the run is over: `the run took more than 20 minutes`
2. The deadline of the try is over: `no answer within 30 seconds`
3. A move that is not allowed: its own problem
4. The request failed in another way: `no connection`
5. The status, then the kind, then the size, then an early end, then UTF-8, then fewer than 500 characters

A quote gets the problem of the last try (BR2.1).

## A Crash

A crash is not caught. Go then ends the program with code 2, whichever goroutine it happens in, also inside `net/http`, and prints the place. This is what C6 asks for, and there is nothing private to hide here, unlike in `takebacks`. Catching it could only turn it into something that looks better than it is.

## How the Exit Codes Are Tried (settled here)

`security-requirements.md`, under "What Gives Exit Code 0", says that all cases with code 2 except the crash are tried with the built program. This table replaces that sentence, because it cannot be done: the built program always has the shipped rules, and it writes only after it has asked real sites. So the start of the program is a function that gets the list and the way to the sites, and `main` only calls it with the real ones.

| Case | Tried with |
| --- | --- |
| An argument, `--help` included | The built program |
| An empty list | The start function |
| Standard output with no reader, and `/dev/full` on Linux | A process of its own: the test starts itself again, and that process calls the start function with made-up quotes and local sites. So the ignored signal is really needed |
| A crash beside the others | The same kind of process, with a site part that crashes |
| All cases with code 0 and 1 | The start function |

## The Same Report Each Time (NFR6.5, NFR7.3)

Results are sorted before they are written, by page and then by quote. Rule names are sorted A to Z. The time a run took is not in the report. The test gives each local site another random delay in each of the 20 runs.

## Tests Without a Network (NFR9.7)

- Tests hand in their own way to connect. It leads every name to a local site and fails the test for a name that the test did not set up. So real addresses can be used in tests and never reach the network.
- The certificates are made at the start of the tests, by an issuer that only the tests know. One of them has the names that a test uses, real ones included. The others have a wrong name, an unknown issuer or an old date.
- Tests about time run in `testing/synctest` with connections in memory.

## Both Systems and Coverage (NFR8.3, NFR9.6, NFR9.8)

The new tests run in the jobs that are there. `./...` includes the quote check, so it counts for the 80%. The job in `quote-check.yml` has a limit of 30 minutes, and GitHub never shows a run that it stopped as passed.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Remembering between runs that a site is down | It would need a store, and each run has to stand on its own |
| Giving up on a site after its first dead page | The other pages of the site may well answer. The 20 minutes limit the harm |
| Longer waits when a site asks for them (`Retry-After`) | Two waits are enough so far. The first runs on GitHub will show |
