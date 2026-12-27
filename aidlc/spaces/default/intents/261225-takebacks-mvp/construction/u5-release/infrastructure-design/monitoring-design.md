# Monitoring Design: `u5-release`

Built on `security-design.md`. Nothing runs all the time. What is watched is the two workflows, and after a release the reports of the people who use it.

## Metrics & KPIs

| Metric | Source | Threshold | Why it matters |
| --- | --- | --- | --- |
| Reports of a wrong or missing rule from other people | GitHub issues and pull requests | At least 1 in the 60 days after the first release (`requirements.md`) | Decides whether the work goes on |
| Published rules that promise too much | Reports, failed quote checks | 0 | A new version comes before all other work |
| Stars from other accounts | GitHub | 5 on day 60, when there is no report | The second half of the stop rule |
| Downloads | GitHub shows them for each file | None | Only for information. Nothing in the program counts anything |

## Alerts

| Alert | Condition | Severity | Routes to |
| --- | --- | --- | --- |
| No draft | A job of `release.yml` failed | Nothing is public | The maintainer, who has started it, through GitHub's own message |
| Not published | `find`, `quotes`, `rebuild` or `publish` failed | Nothing is public, except when `publish` failed after its request | The same |
| Published and not in order | `after` or `installs` failed | The version is public. Looked at at once | The same |

The names of the failed jobs tell these three cases apart. No issue opens by itself, as the team's practices say.

## SLIs / SLOs

| SLI | SLO target | Measurement window |
| --- | --- | --- |
| None | None | None |

There is no service. A health check of a release is the job `installs`, and it runs once for each version.

## Logs & Tracing

| Point | Choice |
| --- | --- |
| Log of the program | None (NFR3) |
| What the log of a release shows | The checksums of the build, the commit and the number of the draft, the totals of the quote check, and the answers of each trial. All of it is public |
| What stays after the logs are gone | The release, its files and its tag. GitHub's signed record names the commit and the files |
| Tracing | None |
