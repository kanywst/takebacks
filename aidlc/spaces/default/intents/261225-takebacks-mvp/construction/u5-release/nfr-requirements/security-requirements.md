# Security Requirements: `u5-release`

Built on NFR3, NFR5 to NFR8 and NFR10 in `requirements.md`, on FR8.5, FR8.6, FR9.1 and FR9.3, on US5.1 to US5.3 and US6.2 in `stories.md`, and on C6 and C7 in `contract-summary.md`. This unit is packaging and has no functional design, so there is no `functional-spec.md` and no `rules.md` for it. Those of the earlier units describe the program that is released. The sub-numbers go on after those of the earlier units.

This unit decides what people install. A mistake here reaches everyone at once, and Go's module proxy keeps a version for good. So the main rule is: nothing is public before the last check has passed and the maintainer has started the publishing by hand.

## What Is Protected

| Asset | Threat | Answer |
| --- | --- | --- |
| The promise of a release | A version goes out while a quote is missing, not read or checked too long ago | NFR10.8, NFR10.9 |
| The people who install it | The file is not what was built from the tested commit, or `go install` gives another commit than the download | NFR10.10, NFR10.11, NFR10.17, NFR6.10 |
| A published version | Its files or its tag are changed later | NFR10.12 |
| The repository | A workflow that may write runs foreign code, or an input becomes an order for the shell | NFR10.13, NFR10.14 |
| The person who believes the README | An example promises more than the program | NFR5.13 |
| The person who reports a problem | A public report holds names of accounts, projects or secrets | NFR3.7 |

Trusted: the maintainer, GitHub, Go's module proxy and its checksum database, and the code on `main`. Not trusted: the documentation sites, the text of the inputs, and anything from a fork. The two workflows of this unit never run for a pull request.

## The Way of a Release

1. The maintainer starts the first workflow by hand on `main` and names the version, such as `v0.1.0`.
2. It runs all checks and the quote check on that commit, builds the four files, tries each on its own system and stores them in a draft for the full hash of that commit. No tag exists yet, and only people with write access see a draft.
3. The maintainer reads the draft and gives the go by starting the second workflow by hand.
4. It runs the quote check again on the commit of the draft, builds the files again from it, compares them with those of the draft and publishes. GitHub creates the tag on that commit at this moment.
5. It asks GitHub whether the tag is on that commit and the release is locked. Then it installs the new version from GitHub Releases and with `go install`, once each.

### Why the Tag Comes Last

`go install` needs only the tag. A tag that is pushed first would offer the version to everyone before the quote check has run, and the module proxy would keep it even if the check fails. AC6.2.1 forbids this for both ways to install.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR10.8 | Nothing is public before the go | Until the publishing step there is no tag on GitHub and the release is a draft. Both workflows start only by hand and only on `main`. No other workflow can create a tag or a release | A test that reads all workflow files, and a look at the tags after the first draft |
| NFR10.9 | No release with an old or failed quote check | The second workflow runs the quote check on the full commit hash of the draft. The publishing step needs its success, and stops when more than 24 hours have passed since a time noted before the check began. So a job that is repeated a day later cannot use the old result | The test that reads the workflow files. The comparison of times is tried with 23 hours 59 minutes, 24 hours, and 24 hours and 1 second |
| NFR10.10 | Only a fully checked commit is built | The first workflow runs every job of `checks.yml` and the quote check on its own commit, and does not look up an earlier run. The draft is made only when all of them, the builds and the trials have succeeded. A commit that changes only the AI-DLC record has no run of its own on `main` | The test that reads the workflow files, with samples in which the checks, the quote check or a trial is not needed |
| NFR10.11 | What is published is what was built | Each program in the files names the version, the commit hash of the run, and no local change, read with `go version -m`. Before publishing, a job without write access builds the four archives again from the commit of the draft. The draft holds exactly these four with the same bytes, and a `checksums.txt` that is right. So an archive that was replaced together with its line in the list is found too | Steps of the workflows. They are tried with a missing file, an extra file, a changed byte, and a changed archive with a matching list |
| NFR10.12 | A published version never changes | GitHub locks the files and the tag of a published release when "release immutability" is on. After publishing, a job asks GitHub whether the release is locked, and turns red when it is not | The job after publishing. The setting is switched on before the first release, with the maintainer's go. It was off on 2026-12-28 |
| NFR10.13 | A job that may write runs none of our code | At the top of each file: `contents: read`. Only the jobs that read, create or publish the draft have `contents: write`. These use GitHub's `gh` program, the pinned action that fetches the files from the build jobs, and shell steps in the file. They do not check out the repository and do not start a built program. No other permission and no secret is given | The test that reads the workflow files |
| NFR10.14 | The version is a value, never code | The input reaches a step only through `env`. The first step of both workflows refuses everything that is not `v`, three numbers without leading zeros and, if wanted, a suffix such as `-rc.1`. The first workflow also refuses a version whose tag or release exists, a draft included. The second one needs a draft of that version and refuses when its tag exists | The same test, and a test of the step with `v1`, `1.0.0`, `v01.0.0`, `v1.0.0;id`, `v1.0.0+x` and a line break |
| NFR10.15 | Every action is pinned | NFR10.1 holds for the new files, also for the actions that store and fetch files between jobs. The workflows of this repository are called with `./`, which takes them from the same commit | The same test |
| NFR10.16 | A bad release can be replaced quickly | The steps are written down: a new version with the fix and a `retract` line in `go.mod`, then a warning in the title and the notes of the bad one. Its files and tag stay. GitHub allows a new title and new notes for a locked release | `docs/releasing.md`, compared with AC6.2.7. The `retract` line is tried in a throwaway module |
| NFR10.17 | The tag, the files and the quote check are for the same commit | The draft is made with the full commit hash as its target, and never with a branch. Before publishing, the target of the draft is a full hash, that commit is on `main`, and no tag of that name exists, because GitHub ignores the target when there is one. The quote check and the second build get this hash. After publishing, the tag is read back and points to it | The test that reads the workflow files. The steps are tried with a branch as the target, a hash that is not on `main`, a tag that exists, and a tag on another commit |
| NFR6.10 | The same commit gives the same files | Two builds in two different folders give the same bytes for each of the four archives. So anyone can build a version again and compare | A step of the first workflow |
| NFR8.6 | Each file works on its own system | On Linux and macOS, on amd64 and arm64, the unpacked program shows the right version and gives the right first line and exit code for one known command of each of the five answers, before the draft is made | One job for each system in the first workflow |
| NFR8.7 | Both ways to install give the same | After publishing, on Linux and on macOS, the program from GitHub Releases and the one from `go install` give the same version, and the same JSON for the five commands, dates of the quotes included | A job at the end of the second workflow |
| NFR5.13 | The README says enough and promises nothing more | It has the download with `curl` and the check of the checksum for the four systems, `go install`, one example of each of the five answers, what is not covered, the notice "Information from vendor documentation, not a guarantee.", how to report, with the same three things as the template, and the sentence that a person should look before an agent runs an undo. Each example is exactly what the program of the same commit prints, or its first lines with a mark where it is cut | A test that reads the README, looks for each of these parts and runs the examples with a fixed clock |
| NFR3.7 | A report needs no private data | The template asks for three things only: the command, the expected answer and a link. It says to replace names, account numbers and secrets first, because the report is public. The link in the program puts nothing from the command into the address | A test that reads the template, and the tests of the link in `u1-first-answers` |

NFR7.6 and the requirements for the build tools are in `tech-stack-decisions.md`.

## Failures and What Happens

| Failure | Result | What the maintainer does |
| --- | --- | --- |
| A quote is missing before the draft | No draft | Corrects the rule in a pull request and starts again |
| A quote is missing or a page is not read before publishing | The draft stays a draft, and no tag exists | For a page, starts the second workflow again. For a quote, deletes the draft, corrects the rule and starts from the beginning |
| `main` has moved on since the draft | The draft is published from its own commit. If a workflow file was changed in between, GitHub refuses, because the token of a workflow may not do this ([REST API for releases](https://docs.github.com/en/rest/releases/releases)) | Makes a new draft from the new `main` |
| GitHub stops before publishing | The draft stays a draft | Starts the second workflow again |
| GitHub stops after publishing, or a way to install fails for a reason of the moment, such as a proxy that does not know the version yet | The version is public, and the run is red. Looking at the tag and the lock, and each trial, are jobs of their own | Uses "Re-run failed jobs" on the same run. This repeats only what is missing. A new start is refused, because the tag exists |
| The tag is on another commit, the release is not locked, or a trial fails again | The run stays red. The version is public already | Follows the steps for a bad release |

## Accepted Risks

| Risk | Why it is accepted |
| --- | --- |
| The maintainer can publish a draft on GitHub's web page and pass by the last quote check | GitHub offers no rule against it for the owner of a repository. The steps in `docs/releasing.md` say not to. The draft itself has passed the quote check once |
| The maintainer, or somebody with their account, can push a tag by hand | The same |
| The programs are not signed by Apple. A file that is downloaded with a browser is stopped by macOS | Signing costs money every year (C-08). The README shows the download with `curl`, which macOS does not stop, and `go install` |
| Until people have a newer version, the retraction in `go.mod` reaches only those who ask Go for the newest one | This is how Go does it. The warning on GitHub reaches the others |

## Does Not Apply

| Topic | Why |
| --- | --- |
| Accounts, login, encryption of stored data | This unit has none |
| Our own signature on the files | GitHub signs a record of the tag, the commit and the files of every locked release. A second signature would need a key to protect |
| A list of the libraries in the program | There is no library except Go's own. `go version -m` shows the Go version |

## Changes to Approved Documents

| Document | Before | Now | Why |
| --- | --- | --- | --- |
| `checks.yml` and the tests in `internal/checks` | `checks.yml` starts for pull requests, on `main` and by hand. The tests allow only `contents: read`, only actions with a hash, and only two files in the folder | `checks.yml` can also be called by another workflow. The tests also allow a workflow called with `./`, and `contents: write` for the named jobs of the two new files only | NFR10.10 and NFR10.13. Everything else in the tests stays |
| C6 in `contract-summary.md` | When the draft is older than 24 hours, the check runs again with the version tag as `ref` | It always runs again before publishing, with the commit hash of the draft | There is no tag before publishing. The check takes less than a minute, and a rule without an exception is easier to test. This also settles the open question of how the 24 hours are measured |
| `team-practices.md`, "by version tag" | Can be read as: a tag starts the release | The release creates the tag | See "Why the Tag Comes Last" |

## Sources

Read on 2026-12-28:

- [Immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases): what is locked, that title and notes can still be changed, and the signed record
- [REST API for releases](https://docs.github.com/en/rest/releases/releases): who sees drafts, and the limit for commits that change workflow files
- [Reusing workflow configurations](https://docs.github.com/en/actions/reference/workflows-and-actions/reusing-workflow-configurations): a called workflow cannot get more permissions than its caller
- [Go modules reference](https://go.dev/ref/mod#go-mod-file-retract): a retraction counts once a higher version with it is out
