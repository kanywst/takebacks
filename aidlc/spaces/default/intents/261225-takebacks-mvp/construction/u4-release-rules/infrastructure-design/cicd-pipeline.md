# Pipeline: `u4-release-rules`

The rules come in with six pull requests that go through the workflows that exist. There is no new job, service or environment. Built on `security-design.md`, `logical-components.md`, `components.md`, `functional-spec.md` and C5 and C6 in `contract-summary.md`, and on the pipeline of the earlier units, which stays. This unit has no `performance-design.md`, `scalability-design.md`, `reliability-design.md` or `observability-design.md` of its own: `security-design.md` holds what is new about them.

## What Changes in the Workflows

| File and job | New | Time |
| --- | --- | --- |
| `checks.yml`, `tests` | More tests on both systems. Nothing in the file | Below a minute more |
| `checks.yml`, `timing` | One more round in `TestSpeedOfAnswers`, about 200 runs. Nothing in the file | Below a minute at the limit |
| `checks.yml`, all other jobs | Nothing in the file. The random input gets the new commands through two lists in the tests, see the end of this file | None |
| `quote-check.yml` | Nothing. It reads all rules from the catalogue | A few minutes with all rules, below 10 (NFR4.22). The limit of its job stays at 30 minutes |

No right, version or runner changes. The jobs of `checks.yml` stay below their limit of ten minutes.

## The Way of Each Pull Request

Six pull requests in the order of W13: two corrections, then local and hosting, cluster, AWS, and Google Cloud with Azure. Each is one squashed commit on `main`.

| Step | What | Gate |
| --- | --- | --- |
| 1 | On the maintainer's computer: all ordinary tests, the linters, the random input tests, the timing tests in a Linux container, and for groups with a trial the trials. Their commands and results go into the pull request, as `security-requirements.md` says | All pass |
| 2 | A fresh reviewer compares every claim with its page (NFR5.8) | No open doubt |
| 3 | Push of the branch, and pull request | The maintainer's go, then `all-checks` |
| 4 | The quote check, started by hand on the branch. Only for pull requests that add rules | Exit code 0, totals line in the pull request |
| 5 | Merge | The maintainer's go. The run on `main` is looked at afterwards |

- The groups are built one after the other on the maintainer's computer, each on a branch that starts from the one before. They are pushed one at a time. After a merge, the next branch is put on the new `main` and its checks run again, so each pull request shows one group only.
- Steps 1, 2 and 4 hold for the content that they saw. When a rule, a quote or a page changes afterwards, also through the table below, step 1 is repeated, step 2 for the changed rules and step 4 for the whole branch. The pull request names the commit that the quote check ran on. Before the merge, the files under `internal/rules` of that commit and of the last one have to be the same.
- `gh workflow run quote-check.yml --ref <branch>` starts step 4. It works because the workflow is on `main` already.
- The quote check is not a condition that GitHub enforces, because a site that is down for an hour would block every merge. The release enforces it (C6).

## When a Step Fails

| Failure | What happens |
| --- | --- |
| A page is not read from GitHub, but from the maintainer's computer it is | Another page of the vendor with the same sentence is used. If there is none, the rule is left out (BR19.1) |
| A quote is missing | The page has changed. The rule follows it, or is left out |
| The run takes more than 10 minutes, or asks more than 13 sites | `scalability-requirements.md` of U2 is looked at again before the merge |
| No macOS runner comes | The job is started again. Nothing is merged without it |

## Rollback and Secrets

| Point | Answer |
| --- | --- |
| Undoing a group | A pull request that reverts its commit. Its commands then give `no-rule` again. Nothing was published yet |
| Undoing one rule | Its file, its line in `shipped.go` and its entries in the tests are taken out, so that no unused function is left. If fewer than 25 rules are left, or a tool has none, there is no release |
| Secrets | None. No trial and no check has an account |

## Two Points of the Technical Design Made Exact

The last review of the technical design left two points open.

- **The kind of the claim for a second name.** It is `WayBackClaim`, as "the repository without a name" in `gh repo archive`. It is no condition and no loss, so it can change no answer. It is added to a finished rule only, so it cannot hide that the claim about the way back is missing.
- **Tests with lists of tools by hand.** `security-design.md` says that the tests with a real `sh` need nothing but entries from the catalogue. That is not so. These lists in the tests get the new tools and words, before the first rule that needs them:

| Place | Gets |
| --- | --- |
| `newPaster` in `internal/engine/paste_test.go` | A stand-in for each new tool |
| The commands and hostile names in the same file | At least one command of each new tool that shows its commands with a name, and each new `aws` command that shows one, with the four starts |
| `isCommandOrLink` in `internal/cli/run_test.go` | The new tools |
| `placeholders` and the words after them in `internal/cli/fuzz_test.go` | The new placeholders and subcommands |
| `shippedCommands` and `openCommands` in the same file | At least one command for each new rule, and one with an open word for each rule that has several cases |
| `placeholderCalls` in the tests of `internal/engine` | The commands of the new rules that show a placeholder |

So that no tool is forgotten again, one test in each package asks that every tool of the catalogue is in its list, and that every command name is in `shippedCommands`.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| One pull request for all rules | Nobody can read 27 rules with their pages in one go |
| The quote check in every pull request | It asks other people's sites each time, also for changes that have nothing to do with rules |
| A job for the trials | T17 in `tech-stack-decisions.md` |
