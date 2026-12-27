# Infrastructure Specification: `u5-release`

What has to exist so that a version can be built, tried and published. Built on `security-design.md`, `components.md` and `contract-summary.md`. This unit is packaging, so it has no `functional-spec.md`, `performance-design.md`, `scalability-design.md`, `reliability-design.md`, `observability-design.md` or `logical-components.md`.

No server is added. `components.md` has no part that runs anywhere but on the computer of the person who asks. A release is a set of files on GitHub and a tag that Go's module proxy reads.

## Deployment

| Facet | Choice | Rationale |
| --- | --- | --- |
| Compute model | GitHub's own runners: `ubuntu-26.04` for building and publishing, and `ubuntu-26.04-arm`, `macos-26-intel` and `macos-26` in addition for the trials | Each file is tried on its own system (NFR8.6) |
| Networking topology | The runners load the repository and Go. `quotes` reads the documentation pages, and `installs` reads Go's module proxy | The jobs that may write reach only GitHub |
| Storage strategy | Files between two jobs are kept by GitHub for the run. The archives of a version are kept in its release for good | The second build does not need the first one's files |
| Environments | None. A draft is seen only by people who may write, and it is the step before the public | There is no staging. GitHub's protected environments are a setting outside the repository (T21) |
| IaC approach | Two workflow files and two scripts in the repository. One setting on GitHub is written down below and switched on by hand | As for the rulesets of `u1-first-answers` |
| Resource sizing | The standard runners | They cost nothing for a public repository |

## Infrastructure Services

| Service | Role | Configuration | Notes |
| --- | --- | --- | --- |
| GitHub Actions, `release.yml` | Makes the draft | Started by hand, seven jobs. See `cicd-pipeline.md` | Two jobs may write to the repository |
| GitHub Actions, `publish.yml` | Publishes it | Started by hand, six jobs | Two jobs may write to the repository |
| GitHub Releases | Keeps the files | Four archives and `checksums.txt` for each version | About 2.8 MB for each archive |
| Release immutability | Locks the files and the tag of a published version (NFR10.12) | A setting of the repository, off on 2026-12-28. It is switched on before the first release | It counts only for releases that are published later. Nobody can unlock one |
| Go's module proxy and checksum database | Serve `go install` | None. They read the tag when somebody asks for it the first time | They keep a version for good, also when it is taken back |
| GitHub Issues, one form | Takes the reports | `.github/ISSUE_TEMPLATE/rule.yml` | Issues are on already |

## Shared Infrastructure

| Shared Resource | Owner Unit | Consumer Units | Access Boundary |
| --- | --- | --- | --- |
| `checks.yml` | U1 | U5 calls it | It gets the trigger `workflow_call`, and another name for its group of parallel runs. Its job `build` also runs the two scripts |
| `quote-check.yml` | U2 | U5 calls it | Nothing changes. It has the trigger already |
| `internal/checks`, the tests that read the workflow files | U1, U2 | U5 adds the rules for its two files | The rules for the older files stay |
| `go.mod` | U1 | U5 | Names the Go version of the release. A `retract` line comes only after a bad release |

## Settings That Need the Maintainer's Go

| Setting | When | Command |
| --- | --- | --- |
| Release immutability | Once, before the first release | `gh api --method PUT repos/kanywst/takebacks/immutable-releases` |

The tag and the release themselves are made by `publish.yml`, and starting it is the go.
