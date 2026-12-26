# Monitoring Design: `u2-quote-check`

The quote check is itself the monitoring of the quotes. Built on `observability-design.md`, `scalability-design.md` and `cicd-pipeline.md`.

## Metrics & KPIs

| Metric | Source | Threshold | Why it matters |
| --- | --- | --- | --- |
| Quotes found, missing and not read | Last line of the report | 0 missing and 0 not read | A quote that is gone may mean a promise that no longer holds |
| Pages under "pages read" | The same line | 0 not read | The same, for "no way back is mentioned" |
| Length of a run | The list of runs on GitHub | Looked at above 10 minutes | The limit is 20 minutes |
| Time for the largest pages | Log of the job `timing` | 5 seconds for each shape (NFR4.8) | A page must not hang the check |
| Highest use of memory | Log of the job `timing` | 1 GB (NFR4.9) | The same |

## Alerts

| Alert | Condition | Severity | Routes to |
| --- | --- | --- | --- |
| A quote is missing | The run is red, with `missing` lines | Before any other work | The maintainer, through GitHub's own message |
| A page was not read | The run is red, with `not read` lines only | Started again. If it stays, before the next release | The same |
| The check itself fails | The run is red without a report | Before the next release | The same |

## SLIs / SLOs

| SLI | SLO target | Measurement window |
| --- | --- | --- |
| None | None | None |

There is no service of ours that could be up or down, and the sites belong to others.

## Logs & Tracing

| Point | Choice |
| --- | --- |
| Log | The report and the hash of the commit, kept by GitHub as long as the settings of the repository say |
| What is not in it | Text of the pages. It is not ours to publish, and it could steer the log |
| Tracing | None |
| Dashboard | None. The list of runs on GitHub shows the same |
