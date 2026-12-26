# Code Summary: U2 Quote Check

All 25 steps of `code-generation-plan.md` are done. `quotecheck` looks up every quote of the rules on its page. Against the real pages it found all 29 quotes and both pages under "pages read", and ended with exit code 0 after 2.9 seconds.

## Files

| Place | What it holds |
| --- | --- |
| `cmd/quotecheck/` | The start of the program, the tests of its exit codes, and the memory test |
| `internal/quotecheck/` | Puts quotes and pages together, runs the sites side by side, and writes the report |
| `internal/quotecheck/fetch/` | Gets one page. The only part of the module that uses the network |
| `internal/quotecheck/text/` | From HTML to the text a reader sees, and the search for a whole quote |
| `internal/quotecheck/localsites/` | Sites on the same computer for the tests. No program contains it |
| `internal/checks/` | Changed: a list of allowed code for each package of the quote check, the border to `takebacks`, and rules for both workflow files |
| `.github/workflows/quote-check.yml` | The workflow, equal to the text in `cicd-pipeline.md` |
| `.github/workflows/checks.yml` | Changed: three random input tests, two marked tests, two builds. No new job |

`go.mod`, `docs/`, `README.md` and the code of `takebacks` are unchanged.

## Test Coverage

| Check | Result |
| --- | --- |
| All tests on macOS (arm64), and the tests of this unit in a Linux container (arm64) | Pass |
| The tests of this unit with Go's race detector | Pass |
| Statements covered in the whole module | 96.6%, the limit is 80% |
| `gofmt`, `go vet`, `golangci-lint` 2.16.0, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 | No findings |
| Builds for `linux/amd64` and `darwin/arm64` | Pass |
| `FuzzPage`, `FuzzSeen`, `FuzzUnseen`, 15 seconds each | Pass |
| Five pages of 10,000,000 bytes with 50 quotes, limit 5 seconds each | 5 to 228 ms on the Mac |
| Memory with 200 large pages, limit 1 GB | 332 MB, in the container |
| Memory with 13 pages without end, limit 1 GB | 250 MB, in the container |
| The built program with `/dev/full` as output, and with an argument | Exit code 2, with the reason |

## Tests Before the Code

Each Red step failed before its code existed:

| Step | What the failed run said |
| --- | --- |
| 3 | `undefined: newReport` |
| 6 | `TestAPageThatFailsThreeTimesIsNotRead`: got no problem after 0 seconds, want `status 503` after 25 seconds |
| 9 | `"a<!-- no -->b": got "", want "ab"`, 8 tests failed |
| 11 | got `"not read"`, want `"found"`; `the sites do not go side by side: 0s` |
| 14 | `["--help"]: got {code:0 ...}` |
| 17 | `there are 0 lines with a problem` |
| 20 | `TestTheQuoteCheckUsesOnlyWhatIsAllowed linux/amd64: ["context" ...]` |
| 23 | `the folder has ["checks.yml"], and there are rules for ["checks.yml" "quote-check.yml"]` |

The tests of step 14 that look at lines of the report turned green only with step 18, because the report is written there. Two dangers were also shown by taking the protection away: without the ignored `SIGPIPE`, a closed pipe ended the program without an exit code of its own, and with Go's own logger on, a line `::error::from outside` of a site reached the output.

## Tests Not Executed

- Neither workflow has run on GitHub with this code, because nothing is pushed yet. Whether the sites answer GitHub's computers is open until the trial.
- That the schedule starts by itself (AC6.1.6) can show only after the merge.
- No time and no memory was measured on GitHub's Linux runner.
- Nothing ran on amd64. It was only built.

## Decisions

- **A helper for the tests has a package of its own**, `localsites`, because three packages need the same sites. The plan did not name it.
- **The rules for every workflow file** are a time limit for each job, no kept login and no cache. They now hold for `checks.yml` too, which met them already.
- **The lists of allowed code are narrower than in `security-design.md`.** Each package has only the names that it uses.
- **HTML as browsers read it:** `<!-->` is a whole comment. A quote mark hides a `>` only behind a `=`. `<svg width=1/>` does not close itself, because the slash belongs to the value. `CDATA` inside `svg` ends at `]]>`. A script ends at its first closing tag.
- **An accent next to a quote** counts as part of the word, because it makes the last letter another one.
- **An address in the rules that cannot be read, or that has no `https`,** is reported as `no connection`. A login in it is never sent.
- **A result that comes in when the 20 minutes are over** does not count.
- **A problem of a page itself** stands in front of the problems of its quotes.
- **The text of a page is not kept.** Only which quotes were found stays, and one page at a time is turned into text. Otherwise 200 large pages would not fit into the memory limit.

## Deviations from the Plan

None in what is built. The type of a page's text in `entities.md` holds the quotes that were found and not the text, for the reason above.

## For Later Work

- **The schedule.** GitHub switches off schedules in a public repository after 60 days without activity. It is switched on again before the next release. The release calls the check in any case. When the maintainer switches the workflow off, a start by hand does not work either.
- **A draft that is checked again (U5).** The tag is named as `refs/tags/v...`, because the checkout action would take a branch of the same name first.
- **The trial on a throwaway branch** asks one page of each other site in `docs/sources.md`, with the same `User-Agent` and `Accept` as the check. It follows moves, looks at the number of characters, and has its own time limit, read-only rights and fixed versions. Tried from this computer, all 9 sites answered with HTML of 3,838 to 69,806 characters.
- **After the merge,** one run by hand on `main` shows that this start works.
