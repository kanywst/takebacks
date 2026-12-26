# Monitoring Design: `u1-first-answers`

Nothing runs all the time, so nothing is watched all the time. The program keeps no log and sends no data (`observability-design.md`). What can be watched is the workflow from `cicd-pipeline.md`.

## Metrics & KPIs

| Metric | Source | Threshold | Why it matters |
| --- | --- | --- | --- |
| Time for one answer, the slowest five and the middle one | Log of the job `timing` | 95 of 100 runs within 200 ms (NFR1.1, NFR1.2) | Nobody waits for an answer. A slow change shows before the limit is reached |
| Growth of the time with the length | Log of the job `timing` | At most 32 times for 16 times the length (NFR1.3) | A long command must not hang the program |
| Time for 500 rules | Log of the job `timing` | 95 of 100 tries within 20 ms (NFR1.4) | Shows whether more rules will be a problem |
| Covered statements | Log of the job `tests` on Linux | At least 80% (NFR9.1) | Code without a test can promise too much |
| Known weaknesses | Log of the job `linters` | None that the program uses (NFR10.3) | A weakness blocks the merge |

These numbers are read when a check fails or a change looks slow. They are not collected or drawn.

## Alerts

| Alert | Condition | Severity | Routes to |
| --- | --- | --- | --- |
| A pull request is not ready | `all-checks` failed | Blocks the merge | The author, through GitHub's own message |
| `main` is broken | The run after a merge failed | Fixed before other work | The maintainer, through GitHub's own message |

There is no other alert and no issue that opens by itself, as the team's practices say.

## SLIs / SLOs

| SLI | SLO target | Measurement window |
| --- | --- | --- |
| None | None | None |

There is no service that could be up or down. The limits above are checked in each run and block a merge, which is stricter than a target over a time window.

## Logs & Tracing

| Point | Choice |
| --- | --- |
| Log of the program | None. The command may hold names or secrets (NFR3) |
| Log of the checks | GitHub keeps it, as long as the settings of the repository say |
| What a failed check shows (NFR9.3) | The name of the test, what was expected and what came. For random input, the content of the file that Go wrote for the failed input, in a step that runs only after a failure |
| Files kept from a run | None. Everything that is needed is in the log |
| Tracing | None |
| Dashboard | None. The list of runs on GitHub shows the same |

Everything in this log is public. The tests use only made-up names, so nothing private gets into it.
