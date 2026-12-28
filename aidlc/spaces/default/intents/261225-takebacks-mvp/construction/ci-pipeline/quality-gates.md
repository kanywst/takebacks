# Quality Gates

## Before a Merge

GitHub blocks the merge until `all-checks` has passed.

| Gate | Passes when |
| --- | --- |
| Tests | Every test passes on Linux and macOS |
| Coverage | At least 80% of all statements. Now 97.3% |
| Code | `gofmt`, `go vet` and `golangci-lint` report nothing |
| Known weaknesses | `govulncheck` reports nothing |
| Markdown | `markdownlint-cli2` reports nothing |
| Touches nothing | `strace` shows no connection, no other program and no written file |
| Random input | Eight tests, 15 seconds each, without a crash |
| Time | One run takes 200 ms or less in 95 of 100 runs, and the other limits of `performance-test-instructions.md` hold |
| Build | All four systems, and a release has the same bytes twice |

Three more things are done by hand, and GitHub does not enforce them:

- For a change of rules, `quote-check.yml` has passed on the commit that is merged.
- Somebody who did not write a rule has compared it with its pages.
- The maintainer has given the go.

## Before a Release Is Public

| Gate | Where |
| --- | --- |
| Every check above, on the commit of the release | `release.yml` |
| Every quote found on its page, once for the draft and again before publishing, at most 24 hours old | `release.yml`, `publish.yml` |
| Each file gives the right version, and the right answer for one command of each kind, on its own system | `release.yml` |
| The draft has exactly the files that its commit gives | `publish.yml` |
| The maintainer has read the draft and starts `publish.yml` | By hand |

After publishing, `publish.yml` checks the tag and the lock and installs the version in both ways on Linux and macOS.

## Seen Working

- A pull request with a test that failed on purpose could not be merged (pull request 2).
- A macOS job that never began kept pull requests 14 and 17 from being merged until it had passed.
- `release.yml` made no draft while a macOS job was missing, and `publish.yml` published `v0.1.0-rc.1` only after its quote check and the second build.

No gate was lowered or left out.

## Based On

The `code-summary.md` of each Unit, `build-and-test-summary.md` and `test-results.md` (the step's input `build-test-results`).
