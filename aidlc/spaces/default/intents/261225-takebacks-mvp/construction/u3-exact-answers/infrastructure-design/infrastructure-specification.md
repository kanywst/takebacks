# Infrastructure Specification: `u3-exact-answers`

What has to exist outside the program. Built on `performance-design.md`, `security-design.md`, `scalability-design.md`, `reliability-design.md`, `observability-design.md`, `logical-components.md`, `components.md`, `functional-spec.md` and `contract-summary.md`.

Nothing new. The program runs on the computer of the person who starts it, and the checks run in the workflow of `u1-first-answers`.

## Deployment

| Facet | Choice | Rationale |
| --- | --- | --- |
| Compute model | None of ours. A program on the person's computer | As in U1 |
| Networking topology | None | The program opens no connection (NFR2.1) |
| Storage strategy | None | It keeps nothing (NFR3.1) |
| Environments | None | Merging publishes nothing. U5 brings the release |
| IaC approach | The workflow file in the repository | It exists already and gets four more names |
| Resource sizing | The standard runners of GitHub | The largest output is about 20 MB and stays in memory for less than a second |

## Infrastructure Services

| Service | Role | Configuration | Notes |
| --- | --- | --- | --- |
| GitHub Actions | Runs the checks of each pull request | `.github/workflows/checks.yml`, see `cicd-pipeline.md` | Same jobs, rights and versions as today |

## Shared Infrastructure

| Shared Resource | Owner Unit | Consumer Units | Access Boundary |
| --- | --- | --- | --- |
| `.github/workflows/checks.yml` | U1 | U3 | Names of new tests in two jobs. No new job, so `all-checks` and the ruleset stay as they are |
| `docs/answer.schema.json` | U3 | U5, which can name it in the README | A file in the repository. It changes only together with the output |
| `internal/demo` | U3 | U4 and U6, in their tests | Only tests may import it |

## What This Does Not Cover

| Point | Why |
| --- | --- |
| Too few macOS runners at GitHub | On 2026-12-27, two runs on `main` waited 15 minutes for one and were cancelled. A pull request then stays blocked until a later run gets one. Leaving macOS out would break NFR8.1 |
| A place on the web for the schema | Nobody has asked for one. The file has no `$id` that would promise an address |
