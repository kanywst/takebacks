# Logical Components: `u2-quote-check`

Where the designs for security, reliability, speed and observability apply. Built on `performance-requirements.md`, `security-requirements.md`, `scalability-requirements.md`, `reliability-requirements.md`, `observability-requirements.md`, `tech-stack-decisions.md`, `functional-spec.md`, and the contracts C5 and C6 in `contract-summary.md`.

## Components in the Program

QuoteChecker of `components.md` has four parts:

| Part | Place in the code | May use | Carries |
| --- | --- | --- | --- |
| Start | `cmd/quotecheck` | Check, RuleCatalogue, and the types of Fetch | Hands over arguments, streams, the shipped quotes and the way to the sites. Ignores `SIGPIPE`, silences the standard logger, ends with the code it gets |
| Check | `internal/quotecheck` | Fetch, Text, RuleCatalogue, `internal/safe` | Putting quotes and pages together, one goroutine for each site, the deadline of the run, results, report, exit code |
| Fetch | `internal/quotecheck/fetch` | Nothing of ours | One try: request, moves, status, kind, size, end. Three tries with their waits |
| Text | `internal/quotecheck/text` | Nothing of ours | From HTML to text, the plain form, looking for a whole quote |

```mermaid
flowchart TD
    Start --> Check
    Start -. types .-> Fetch
    Start --> RuleCatalogue
    Check --> Fetch
    Check --> Text
    Check --> RuleCatalogue
    Check --> Safe[internal/safe]
```

In words: the arrows go one way. Fetch and Text do not know each other, so everything about HTML can be tested without a site.

A page with fewer than 500 characters is a failed try (BR2.5), and only Text knows how many there are. So Check hands Fetch a function that looks at the bytes of a page and says whether they will do. Fetch calls it at the end of each try.

## What a Failure Reaches

| Where it fails | What happens | What it never does |
| --- | --- | --- |
| A page | Its quotes are not read. The site goes on with the next page | Stop the others |
| A site | All its pages are not read, at the latest after 20 minutes | Hold up the report |
| Text misreads a page | A quote is missing, and a person looks | Find a quote that no reader sees, as far as the random input tests can show |
| A crash anywhere | Code 2 | Give a report that looks complete |

## Components Around the Program

| Component | Place | Used by |
| --- | --- | --- |
| Local sites and connections in memory | The tests | All tests of Fetch and Check |
| The test that starts itself again | The tests of Start | Closed output, crash, memory |
| Samples that break the rules on purpose | A test data folder | The check of our own code |
| The workflow of the quote check | `.github/workflows/quote-check.yml` | The schedule, the maintainer, the release |

## What Is Shared

| Shared | Between | Rule |
| --- | --- | --- |
| RuleCatalogue | `takebacks` and the quote check | Read only, through the two lists of C5 |
| `internal/safe` | The same | Used as it is. It knows no other package |
| `internal/checks` | All units | Its lists get a second program and a second workflow. What it asks of `takebacks` stays the same |
| `checks.yml` | All units | Three random input tests and two marked tests are added to the jobs that are there |

## Infrastructure

None of its own. The workflow runs on a runner of GitHub, which Infrastructure Design describes.

## What This Changes in Approved Documents

| Document | Change |
| --- | --- |
| `security-requirements.md`, "What Gives Exit Code 0" | Only a call with an argument is tried with the built program. The other cases with code 2 are tried as `reliability-design.md` says |
| `scalability-requirements.md`, NFR4.9 | The run with pages without end has 13 pages and not 200 (`scalability-design.md`) |
| `functional-spec.md`, W2 and W4, and `entities.md`, PageText | The quotes of a page are looked up as soon as it is read, and its text is not kept (`scalability-design.md`) |
| `rules.md`, BR3.1 | Inside `template` and `svg`, comments, `script`, `style`, `noscript` and `title` are left out by their own rules first (`security-design.md`) |
