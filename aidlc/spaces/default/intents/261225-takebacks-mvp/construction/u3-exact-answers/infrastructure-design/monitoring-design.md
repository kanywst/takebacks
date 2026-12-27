# Monitoring Design: `u3-exact-answers`

What we can see, and where. Built on `observability-design.md`, `scalability-design.md`, `performance-design.md` and `cicd-pipeline.md`. The program itself reports nothing to anyone (NFR3.2).

## Metrics & KPIs

| Metric | Source | Threshold | Why it matters |
| --- | --- | --- | --- |
| Time of a run with many things, as text and as JSON | Log of the job `timing` | 200 ms in 95 of 100 runs (NFR1.5) | Nobody should wait for an answer |
| Time for long rows and for many cases | The same | 150 ms in 95 of 100 tries (NFR1.6) | Later rules have such rows |
| Growth from 4096 to 65536 bytes | The same | 32 times (NFR1.7) | Shows work that grows faster than the text |
| Cases of a rule | The job `tests` | 100 (NFR1.8) | The same, for one rule |
| Statements that tests reach | The job `tests` on Linux | 80% (NFR9.1) | As in U1 |

## Alerts

| Alert | Condition | Severity | Routes to |
| --- | --- | --- | --- |
| A check fails | A job is red | Blocks the merge | The maintainer, through GitHub's own message |
| A job got no runner | It is cancelled without a step | Blocks the merge. Started again later | The same |

## SLIs / SLOs

| SLI | SLO target | Measurement window |
| --- | --- | --- |
| None | None | None |

There is no service that could be up or down.

## Logs & Tracing

| Point | Choice |
| --- | --- |
| Log of the program | None |
| Log of the checks | Kept by GitHub. The timing tests print the middle time and the slowest five, also when they pass |
| Tracing | None |
| Dashboard | None. The list of runs on GitHub shows the same |
