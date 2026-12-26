# RAID Log

Risks, assumptions, issues and dependencies for the work described in `intent-statement.md`.

## Risks

| ID | Risk | Likelihood | Impact | Response |
| --- | --- | --- | --- | --- |
| R-1 | A rule promises an undo that does not exist, or a longer time than there is | Medium | High | Leave out rules that are not fully checked. When the period is not certain, show the shortest one that is documented |
| R-2 | An undo depends on an earlier setting that the tool cannot see | High | High | Answer "only if", name the condition, and show a read-only command that checks it |
| R-3 | An option or variable changes what a command does, and the tool misses it | Medium | High | Anything not recognised lowers the answer to "don't know" |
| R-4 | A provider changes a period or a condition after the rule was checked | Medium | High | Scheduled quote check, and the date checked shown with each rule |
| R-5 | Documentation sites refuse requests from the scheduled job | Medium | Medium | Try it from GitHub Actions early. If a site refuses, report it as "not checked", never as "still there" |
| R-6 | An undo command from the documentation fails in practice | Low | High | Try local ones for real, and mark cloud ones as untried |
| R-7 | Nobody outside uses or reports on the tool | Medium | Medium | The 60-day test in the intent statement decides whether to stop |

## Assumptions

| ID | Assumption | How it will be tested |
| --- | --- | --- |
| A-1 | Short quotes with a link to the source are acceptable to the documentation owners | Reviewed when the rules are written, by reading the terms of each documentation site |
| A-2 | People will paste the command they ran, close to how they typed it | Reports after the first release |
| A-3 | Official documentation is accurate about periods and conditions | Local undo commands are tried for real. Cloud ones stay an assumption in the first version |

## Issues

| ID | Issue | Needed by |
| --- | --- | --- |
| I-1 | "Fully checked" has no definition yet, and it decides which rules ship | Requirements |
| I-2 | "Traffic from outside" in the stop rule has no signal or threshold yet | Requirements |
| I-3 | Some collected quotes do not state the period or the condition the rule needs. The `gcloud projects delete` quote says "during this period" without giving its length | Before that rule is written |
| I-4 | How an "only if" answer looks, and which exit code it gives, is open in the brief | Requirements |

## Dependencies

| ID | Dependency | On whom |
| --- | --- | --- |
| D-1 | Public documentation pages stay reachable without a login | AWS, Google Cloud, Microsoft, and the other documentation owners |
| D-2 | Free hosting, scheduled jobs and releases for public repositories | GitHub |
| D-3 | Local copies of git, Docker, Helm, kubectl and Terraform to try undo commands. All five are installed on the development machine | Maintainer |
