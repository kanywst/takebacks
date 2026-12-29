# Test Results

Run on 2026-12-29 on macOS (arm64) and in a throwaway Linux container (arm64, `golang:1.27.5`, project read-only). The code was all six open changes put together: 349d015 with 294e705 on top.

**No test found a defect.** In the container, one test could not run for want of `jq`, and one was left out for want of `strace`. Both passed on GitHub. `build-and-test-summary.md` has the matrix with every target.

## Build

| Command | Exit code | Result |
| --- | --- | --- |
| `gofmt -l .` | 0 | Nothing |
| `go vet ./...` | 0 | Nothing |
| `golangci-lint run ./...` (2.16.0) | 0 | `0 issues.` |
| `govulncheck` 1.11.0 | 0 | `No vulnerabilities found.` |
| `markdownlint-cli2` 0.25.0 | 0 | 0 issues in 5 files |
| `go build`, four systems | 0 | Pass |
| `go build ./cmd/quotecheck` | 0 | Pass |

## Tests

| System | Passed | Failed | Left out |
| --- | --- | --- | --- |
| macOS | 376 | 0 | 12: ten that run only on Linux when asked, and one for a full device, in two packages |
| Linux, normal | 377 | 1: `TestTheStepsOfARelease` | 10 that run only when asked |
| Linux, when asked | 9 | 0 | `TestTouchesNothing` |

These are top-level tests. On macOS, 2210 passed with all their cases.

The commands of the Units, on macOS: `u1-first-answers`, `u2-quote-check`, `u3-exact-answers`, `u4-release-rules` and `u6-more-rules` (the same command) and `u5-release` each ended with exit code 0.

## What Did Not Run

- `TestTheStepsOfARelease` on Linux: `these tests need jq: exec: "jq": executable file not found in $PATH`. The container has no `jq`. On macOS the test passes.
- `TestTouchesNothing`: the container has no `strace`. It passed for this work before the last two commits, and on GitHub for `main` on 2026-12-27.

Adding the two packages to the throwaway container was stopped by a check of AI-DLC, because no approved plan names them. It was not tried in another way. The checks on GitHub have both, and both tests passed there.

## Runs on GitHub

Each change was merged after all its checks had passed, on Linux (amd64) and macOS (arm64):

| Pull request | Checks | Quote check on the same commit |
| --- | --- | --- |
| 14, password in an address | Pass | Changes no rule |
| 15, `--list` | Pass | Changes no rule |
| 17, `git push` with force | Pass | 348 found, 0 missing, 0 not read |
| 19, EC2 | Pass | 396 found, 0 missing, 0 not read |
| 20, Google Cloud | Pass | 550 found, 0 missing, 0 not read |
| 21, Azure and Railway | Pass | 589 found, 0 missing, 0 not read |

In the last one, 97.3% of the statements were covered, `TestTouchesNothing` passed, and one run of 100 or more took 202 ms where the next one took 2.7 ms. The limit is 200 ms in 95 of 100 runs.

GitHub had no Mac free for some hours. Several macOS jobs were cancelled before they began and were started again. No test failed.

## Coverage

`go test -count=1 -v -coverpkg=./... -coverprofile=cover.out ./...` on macOS, exit code 0: 97.3% of all statements. The limit is 80%.

## Times

In the Linux container:

| What | Middle | Slowest | Limit |
| --- | --- | --- | --- |
| One command for each name, text, 260 runs | 2.0 ms | 17.1 ms | 200 ms |
| The same as JSON, 260 runs | 2.2 ms | 12.2 ms | 200 ms |
| `--list`, 100 runs | 1.9 ms | 5.9 ms | 200 ms |
| 65536 bytes in small pieces | 2.7 ms | 7.1 ms | 200 ms |
| 65536 bytes as one name | 5.6 ms | 27.2 ms | 200 ms |
| Many things as text | 44.0 ms | 103.1 ms | 200 ms |
| Many things as JSON | 38.8 ms | 97.9 ms | 200 ms |
| Many names with many rows, text | 48.2 ms | 84.7 ms | 150 ms in 95 of 100 |
| The same as JSON | 65.2 ms | 216.2 ms, one of 100. The next is 101.0 ms | 150 ms in 95 of 100 |
| Many open words, text | 39.4 ms | 156.3 ms, one of 100. The next is 69.0 ms | 150 ms in 95 of 100 |
| The same as JSON | 31.3 ms | 47.1 ms | 150 ms in 95 of 100 |
| 500 made-up rules | 2.3 ms | 4.9 ms | 20 ms |

For 16 times the length, reading took 11 and 15 times as long, and whole answers between 6 and 21 times. The limit is 32 times. A page of 10,000,000 bytes took at most 0.25 s, and a run of the quote check at most 327 MB.

## Random Input

Eight tests, 15 seconds each, exit code 0:

| Test | Inputs |
| --- | --- |
| `FuzzCommandText` | 22,909 |
| `FuzzNamesAndValues` | 10,943 |
| `FuzzRefusedText` | 56,853 |
| `FuzzRan` | 215,791 |
| `FuzzArguments` | 156,632 |
| `FuzzPage` | 1,082,785 |
| `FuzzSeen` | 1,029,622 |
| `FuzzUnseen` | 1,022,884 |

## Quote Check

From this computer, exit code 0 after 44 seconds: `quotes: 589 found, 0 missing, 0 not read; pages read: 13 there, 0 not read`. The scheduled run on GitHub for `main` passed on 2026-12-28, with the 329 quotes that are on `main`.

## Release Files

`build-release.sh v0.0.0`, twice in the container: the same bytes, and `checksums.txt` is right. `try-release.sh` passed for all four programs, and their JSON for the five commands is the same. macOS amd64 and Linux amd64 ran under emulation. Each program names the version, the commit and no local change.

## Trial Release

`v0.1.0-rc.1` was published on 2026-12-29 from commit 10c8fad, as `docs/releasing.md` says.

| Step | Result |
| --- | --- |
| Pull request 22, dates and notes | Checks pass. 589 quotes found, 0 missing, 0 not read |
| Release immutability | Switched on, and read back as `true` |
| `release.yml` | All jobs pass. The program was tried on Linux and macOS, on amd64 and arm64, each on a machine of its own kind |
| The draft | A draft and a trial release, the right commit, four archives and `checksums.txt`, no tag |
| `publish.yml` | The quotes were found again, the rebuilt files were the same, and the release is locked. The install test on Linux passed |
| Install on macOS | By hand, with `curl` and with `go install`: the same version and the same JSON for the five commands. The job on GitHub was cancelled three times before it began, because no Mac was free. The fourth time it ran and passed |

## After the Release

A review of `v0.1.0` by fresh reviewers, in two rounds, found answers that promised too much. `v0.1.1` corrects them, from commit 3e078ae.

| Check | Result |
| --- | --- |
| Random words given to zsh, compared with the answer | Of 6,000 words, `v0.1.0` gave exit code 0 for 73 that zsh splits. `v0.1.1` gave it for none |
| Old and new reader on random texts | 73 million texts, no difference in what is refused as unreadable |
| Old and new program on 3,546 calls | No call has exit code 0 only in the new one |
| Quote check on 2026-12-30 | 606 quotes found, none missing |
| Release workflows | All jobs passed. Jobs for macOS had to be started again, because no Mac was free |
| Install on macOS by hand | `curl` and `go install` both gave 0.1.1 |

## Based On

The `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of all six Units, each in `<unit>/code-generation/`.
