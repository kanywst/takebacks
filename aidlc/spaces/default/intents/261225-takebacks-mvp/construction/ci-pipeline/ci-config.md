# CI Configuration

The pipeline exists and runs. It was built with Units U1, U2, U3 and U5. This step compared it with the results of Build and Test and changed nothing in it.

The files in `.github/workflows/` are the truth. This page says what they are for.

## Workflows

| File | Starts | Does | May write |
| --- | --- | --- | --- |
| `checks.yml` | For every pull request, for `main` unless only `aidlc/` changed, by hand, and from `release.yml` | All checks below | No |
| `quote-check.yml` | Every Monday, by hand for a branch or commit, and from the two release workflows | Looks up every quote on the vendors' pages | No |
| `release.yml` | By hand, on `main` only | Runs both of the above, builds the files twice, tries them on four systems, and makes a draft | Only the jobs that read and make the draft |
| `publish.yml` | By hand, on `main` only | Looks up the quotes again, builds again and compares, publishes, looks at the lock, and installs both ways | Only the jobs that read and publish the draft |

`.github/dependabot.yml` came from the maintainer in pull request 16. It proposes newer versions of the actions once a month and of Go modules once a week. The program has no modules to update.

## Jobs of `checks.yml`

| Job | Runs on | Command or content |
| --- | --- | --- |
| `tests` | Linux and macOS | `go test` over everything, and at least 80% of all statements on Linux |
| `linters` | Linux | `gofmt`, `go vet`, `golangci-lint` 2.16.0, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 |
| `touches-nothing` | Linux | `TestTouchesNothing` with `strace` |
| `random-input` | Linux | Eight tests, 15 seconds each |
| `timing` | Linux | Nine tests for time and memory |
| `build` | Linux | Four systems, and the files of a release twice with the same bytes |
| `all-checks` | Linux | Passes only when all six passed |

## The Same Commands as in Build and Test

| In the instructions | In CI |
| --- | --- |
| `build-instructions.md`: build, linters, release files | `build`, `linters` |
| `integration-test-instructions.md`: all tests and coverage | `tests` |
| `integration-test-instructions.md`: quote check | `quote-check.yml` |
| `performance-test-instructions.md` | `timing` |
| `security-test-instructions.md`: `strace`, random input, known weaknesses | `touches-nothing`, `random-input`, `linters` |
| `security-test-instructions.md`: personal data, `kwangmyong scan` | Not in CI. It runs by hand before each push, because it looks for names that only the maintainer's computer knows |

## Settings

- Every action is pinned to a full commit hash, and every tool to an exact version. A test in `internal/checks` fails otherwise.
- Each workflow has `contents: read` at the top. There are no secrets and no cache.
- The ruleset `checks` on `main` requires `all-checks`. The ruleset `history` forbids deleting `main` and rewriting it.
- Release immutability is on since 2026-12-29.

## Known Limits

- **GitHub can run out of Macs.** On 2026-12-28 and 29 many macOS jobs were cancelled after 15 minutes without having begun. No check was left out for this. `gh run rerun NUMBER --failed` starts them again. For `release.yml`, that is safe as long as the job `draft` has not begun.
- **An update of an action in `release.yml` or `publish.yml` needs a second change.** A test holds the whole text of both files, so a pull request from Dependabot stays red until somebody has read the change and brought the test up to date.
- **The quote check needs the vendors' sites.** A site that does not answer makes the run red. It blocks a release, and no merge.

## Based On

The `code-summary.md` of each Unit, `build-and-test-summary.md` and `test-results.md` (the step's input `build-test-results`).
