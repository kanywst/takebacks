# Infrastructure Specification: `u2-quote-check`

What has to exist outside the program. Built on `performance-design.md`, `security-design.md`, `scalability-design.md`, `reliability-design.md`, `observability-design.md`, `logical-components.md`, `components.md`, `functional-spec.md` and `contract-summary.md`.

## Deployment

| Facet | Choice | Rationale |
| --- | --- | --- |
| Compute model | One job on a runner of GitHub, `ubuntu-26.04`, for as long as a run takes | It needs a computer for some minutes a week |
| Networking topology | Outgoing `https` to the 13 sites and to where they move. Nothing comes in | It only asks for pages |
| Storage strategy | None | Each run stands on its own. The log stays with GitHub |
| Environments | None | There is no staging or production |
| IaC approach | The workflow file in the repository | The schedule is part of it, so no setting is made by hand |
| Resource sizing | The standard runner | The check needs at most 1 GB (NFR4.9). It costs nothing for a public repository |

## Infrastructure Services

| Service | Role | Configuration | Notes |
| --- | --- | --- | --- |
| GitHub Actions | Starts and runs the check | `.github/workflows/quote-check.yml`, see `cicd-pipeline.md` | Read-only rights, no secrets |
| The 13 documentation sites | What is checked | One page at a time, three tries, `User-Agent` with the address of the repository | They belong to others and promise nothing. A site that refuses GitHub shows as "not read" |

## Shared Infrastructure

| Shared Resource | Owner Unit | Consumer Units | Access Boundary |
| --- | --- | --- | --- |
| `.github/workflows/quote-check.yml` | U2 | U5 | The release calls it as its first job and gives no `ref` (C6) |
| `.github/workflows/checks.yml` | U1 | U2 | Names of new tests in three jobs. No new job, so `all-checks` and the rulesets stay as they are |
| `go.mod`, which names the Go version | U1 | U2 | One version for both workflows |

## What This Does Not Cover

| Point | Why |
| --- | --- |
| Whether each site answers GitHub's addresses | Only a run there can show it. See "Before the Merge" in `cicd-pipeline.md` |
| A schedule that GitHub switches off after 60 days without activity | Accepted in `reliability-requirements.md`. The release calls the check itself |
