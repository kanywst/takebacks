# Infrastructure Specification: `u1-first-answers`

What has to exist outside the program so that U1 can be checked and merged. Built on `performance-design.md`, `security-design.md`, `scalability-design.md`, `reliability-design.md`, `observability-design.md`, `logical-components.md`, `components.md`, `functional-spec.md` and `contract-summary.md`. Q1 to Q3 are the answers in `infrastructure-design-questions.md`.

The program itself needs nothing: no server, network, database, queue or secret. `components.md` has no part that runs anywhere but on the computer of the person who asks. The infrastructure of this unit is one workflow and two rulesets on GitHub.

## Deployment

| Facet | Choice | Rationale |
| --- | --- | --- |
| Compute model | None for the program. The checks run on GitHub's own runners, `ubuntu-26.04` (amd64) and `macos-26` (arm64) | Both systems of NFR8.1, and both kinds of processor once. The names have a version, as NFR10.1 asks |
| Networking topology | None for the program. The checks load the repository, Go, Node, the linters and `strace` | The tests themselves need no network |
| Storage strategy | None. Nothing is kept from one run to the next | A stored result could come from an older or a foreign change. The build is small, so little time is lost |
| Environments | None | There is no staging or production. Merging to `main` publishes nothing |
| IaC approach | The workflow file is in the repository. The two rulesets are written down below and switched on by hand | Two settings of one repository are not worth a tool such as Terraform |
| Resource sizing | The standard runners | They cost nothing for a public repository. The time limits in NFR1 are made for them |

## Infrastructure Services

| Service | Role | Configuration | Notes |
| --- | --- | --- | --- |
| GitHub Actions | Runs the checks | One workflow, `.github/workflows/checks.yml`, with seven jobs. See `cicd-pipeline.md` | Read-only rights, no secrets |
| Ruleset 1, "checks" | Blocks a merge | For `main`: the check `all-checks` is required, and only the one that comes from GitHub Actions counts. A branch does not have to be up to date first. Repository admins may bypass it (Q1) | NFR9.2 |
| Ruleset 2, "history" | Protects the history | For `main`: no force push and no deletion. Nobody may bypass it (Q1) | The exception of ruleset 1 must not reach this far |

About these settings:

- **The exception.** The maintainer is the only admin. The exception is there for direct pushes of the record. It also makes it possible to merge a pull request whose checks failed, but only on purpose. Code always goes through a pull request.
- **Not up to date.** Each push of the record would otherwise make every open pull request outdated. The checks run on the merged state when the pull request changes, and once more on `main` after the merge.
- **When.** Both are switched on after the maintainer's go, as soon as `all-checks` has passed once on the first pull request, and before that is merged. GitHub offers a check by its name only after it has run.
- **Test.** After that, the maintainer looks at a pull request with a test that fails on purpose. GitHub must show the merge as blocked. The pull request is then closed.

## Shared Infrastructure

| Shared Resource | Owner Unit | Consumer Units | Access Boundary |
| --- | --- | --- | --- |
| `.github/workflows/checks.yml` | U1 | U2 to U6 | Other units add tests, and jobs only when needed. A new job has to be named in `all-checks`, and a test watches over that |
| The two rulesets | U1 | U2 to U6 | They name only `all-checks` and do not change with new jobs |
| `go.mod`, which names the Go version | U1 | U2 to U6 | One exact version for all workflows |

The workflow for the quote check (U2) and the one for releases (U5) are files of their own, with their own rights.

## What This Does Not Cover

| Point | Why |
| --- | --- |
| linux/arm64 and darwin/amd64 are built but not run | The code has nothing that depends on the processor, and the checks of our own code look at all four targets. U5 decides whether the released binaries are also run there |
| The image of a runner changes behind its name | GitHub renews it. `security-design.md` says how NFR10.1 is read |
