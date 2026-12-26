# Code Summary: U1 First Answers

All 26 steps of `code-generation-plan.md` are done. The built program answers one real command of each kind, with the vendor's words and the right exit code.

## Files

| Place | What it holds |
| --- | --- |
| `go.mod` | The module, Go 1.27, no dependencies |
| `cmd/takebacks/` | The start of the program, and the tests of the built program: demo table, strace, speed |
| `internal/cli/` | Arguments, standard input, `--ran`, messages, exit codes, the random input tests |
| `internal/shell/` | Reads the command text into words, in one pass |
| `internal/rules/` | The form of a rule, its checks, and the five rules |
| `internal/engine/` | Finds the rule and decides. The only place that gives an answer other than `DON'T KNOW` |
| `internal/plain/`, `internal/safe/` | Names that may go into an undo command, and text that is safe to print |
| `internal/present/` | The first line and the rest of the output |
| `internal/checks/` | Tests that read the code and the workflow: allowed packages and functions, fixed versions, permissions |
| `.github/workflows/checks.yml` | The seven jobs of `cicd-pipeline.md` |
| `.golangci.yml`, `.markdownlint-cli2.jsonc` | Settings of the linters |
| `docs/sources.md` | Changed, as the plan says: entries for `gh repo archive` and `gh repo unarchive` |

## Demo

Run with the built program.

| Command | First line | Exit code |
| --- | --- | --- |
| `gh repo archive octo/demo` | `YES no fixed end` | 0 |
| `aws kms schedule-key-deletion ... --pending-window-in-days 7` | `UNTIL 7 days after you run it` | 0 |
| `aws s3 rm s3://my-bucket/report.csv` | `IF versioning was on for the bucket` | 3 |
| `aws sqs purge-queue --queue-url ...` | `NO the documentation says it cannot be undone` | 4 |
| `docker volume rm pgdata` | `NO way back is mentioned in the documentation` | 4 |
| `terraform destroy` | `DON'T KNOW no rule for "terraform destroy"` | 5 |

## Test Coverage

| Check | Result |
| --- | --- |
| All tests on macOS (arm64) and in a Linux container (arm64) | Pass |
| Statements covered | 98.2%, the limit is 80% |
| `gofmt`, `go vet`, `golangci-lint` 2.16.0, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 | No findings |
| Builds for Linux and macOS, amd64 and arm64 | Pass |
| `TestTouchesNothing` with strace, in the container | Pass |
| Four random input tests, 15 seconds each | Pass, 0.5 to 1.4 million tries each |
| One answer, limit 200 ms | Middle 0.5 ms, slowest 2.2 ms, in the container |
| 65536 bytes, limit 200 ms | Middle 1.8 ms, slowest 3.7 ms, in the container |
| 16 times the length, limit 32 times the time | About 11 and 16 times |
| 500 rules, limit 20 ms | Middle 2.2 ms, slowest 6.6 ms |

Tests were written first. Each Red step failed before its code existed. Two things differ: the tests of Step 21 passed at their first run, and samples of forbidden code prove that they find something; `TestPartsOfManyWordsAreNotMixedUp` was added after the code it guards.

## Tests Not Executed

- The workflow has not run on GitHub, because nothing is pushed yet. Its shell commands were tried by hand in containers.
- No time was measured on GitHub's Linux runner. The container times are only a hint.
- The strace test ran with strace 6.13. The workflow installs 6.19, which was only installed as a trial.
- Nothing ran on amd64. It was only built.

## Decisions

- **Forty-eight hours is shown as "2 days".** BR6.3 says so. `interaction-spec.md` shows "48 hours".
- **Joined lines come first.** A backslash at the end of a line is taken out before anything else is read.
- **An assignment alone** (`A=b`) is refused, like one in front of a command.
- **`docker "$X"`** gives `DON'T KNOW`. A named part that starts with `-`, such as `s3://b/-a`, does too.
- **Names that the AWS CLI would load:** a value that starts with `file://`, `fileb://`, `http://` or `https://` is never copied into an `aws` command. The CLI would put the content of that file or page in its place. The answer is `DON'T KNOW`. The design did not name this case, and the first review found it.
- **Several arguments:** `'cmd' --rna` counts as two arguments and is refused.
- **Names over 40 columns** are cut in text, never in commands.
- **The last outcome of a rule must have no conditions**, because contract C3 has no field to say that a rule leaves cases open.
- **The version** is the release tag without `v`, otherwise `devel`.
- **`AtLeast` and `LatestEnd` are left out.** They belong to U3.

## Deviations from the Plan

- **Random input:** `-fuzzminimizetime 10x` is added in the workflow. With only `-fuzztime 15s`, as in `cicd-pipeline.md` and `unit-test-instructions.md`, Go spent most of the time shortening inputs and made 14,844 tries. A failing input may be printed a little longer.
- **The reader keeps all parts in one list.** The first version took 43 times as long for 16 times the length, and the limit is 32. The limit was not changed.
- **The strace test allows a few more calls** that Go's runtime makes: `tgkill` with SIGURG, `fstat`, `arch_prctl`, `exit`.

## Still Open

In `traceability.json`, `OK` for AC2.5.6, BR10.6, NFR9.2 and BR10.5 means the part that code can meet: the demo test and the job `all-checks`. The first two points below are the rest, and they wait for the maintainer.

- The maintainer approves the slice (AC2.5.6, BR10.6).
- Two GitHub rulesets make `all-checks` block a merge and protect the history of `main` (NFR9.2, BR10.5).
- The `--json` part of AC4.1.1 comes with U3. Until then `--json` is an unknown option.

## After the Merge

- The workflow passed on GitHub at its first run, in pull request 1. All limits were met there too: one answer took 1.5 ms in the middle and 2.6 ms at most.
- Both rulesets are on. Pull request 2 had a test that failed on purpose, and GitHub showed its merge as blocked. It was closed.
- `TestTouchesNothing` failed there without a reason in the program. When the program ends, the kernel stops its other threads, and `strace` sometimes cannot read the call that such a thread was about to make. It then writes `???( <unfinished ...>`. In 34,072 runs this happened in 77, always after `exit_group`. The test now accepts exactly this line, and only after `exit_group`. The old version failed in 10 of 900 repeats, the new one in none.
