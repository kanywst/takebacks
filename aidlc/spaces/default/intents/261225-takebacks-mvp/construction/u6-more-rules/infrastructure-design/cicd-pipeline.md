# Pipeline: `u6-more-rules`

The list, the two additions to the form and the 11 rules come in with five pull requests that go through the workflows that exist. There is no new job, service or environment. Built on `security-design.md`, `logical-components.md`, `components.md`, `functional-spec.md`, and C1, C3 and C5 in `contract-summary.md`, and on the pipeline of the earlier units, which stays. This unit has no `performance-design.md`, `scalability-design.md`, `reliability-design.md` or `observability-design.md` of its own: `security-design.md` holds what is new about them.

## What Changes in the Workflows

| File and job | New | Time |
| --- | --- | --- |
| `checks.yml`, `tests` | More tests on both systems. Nothing in the file | Below a minute more |
| `checks.yml`, `timing` | `takebacks --list` and 16 more command names. Nothing in the file | Below a minute at the limit |
| `checks.yml`, all other jobs | Nothing in the file. The random input gets the new commands through the lists in the tests | None |
| `quote-check.yml` | Nothing. It reads all rules from the catalogue, now with pages on `docs.railway.com` | Below 10 minutes (NFR4.22) |
| `release.yml`, `publish.yml` | Nothing. The next release has whatever is on `main` | None |

No right, version or runner changes.

## The Pull Requests

They follow W14 in `functional-spec.md`. Each is one squashed commit on `main` and leaves the program complete.

| Order | Branch | Content | Quote check before the merge |
| --- | --- | --- | --- |
| 1 | `feat/list-commands` | `takebacks --list` | No, it adds no rule |
| 2 | `feat/rule-git-push` | The two additions to the form with test rules, then `git push` | Yes |
| 3 | `feat/rules-recycle-bin` | The three `aws ec2` rules | Yes |
| 4 | `feat/rules-more-google-cloud` | The four `gcloud` rules and `bq rm` | Yes |
| 5 | `feat/rules-azure-railway` | `az ad app delete` and `railway volume delete` | Yes |

The second pull request is one logical change: a rule for `git push`, and the form grows by what this rule needs. A field that no shipped rule uses would be dead code, so the additions do not come alone. In the branch they are a commit of their own, which passes all checks by itself, so that they can be read apart from the rule.

## The Way of Each Pull Request

The five steps of `u4-release-rules` hold, in short:

| Step | What | Gate |
| --- | --- | --- |
| 1 | On the maintainer's computer: all tests, the linters, the random input, the timing in a Linux container. For `git push`, the trial with a bare repository in a temporary folder | All pass |
| 2 | A fresh reviewer compares every claim with its page (NFR5.8) and asks what meets a condition and still cannot come back (NFR5.16) | No open doubt |
| 3 | Push of the branch, and pull request | The maintainer's go, then `all-checks` |
| 4 | The quote check, started by hand on the branch, where the table above asks for it | Exit code 0, totals line in the pull request |
| 5 | Merge | The maintainer's go. The run on `main` is looked at afterwards |

The groups are built one after the other, each branch on the one before, and pushed one at a time. After a merge the next branch is put on the new `main`, and its checks run again. When a rule, a quote or a page changes after a step, that step is repeated for it, as in U4.

## All Quotes Were Looked Up Before the Code

On 2026-12-28 the reader of the quote check looked up all 244 quotes of `facts-more-rules.md` and `security-design.md` on their pages. 235 were found as written. The other 9 had spaces that only the first way of reading had put there. In this form they were found too, and this is the form that the rules use:

| Quote | Page |
| --- | --- |
| To disallow overwriting the destination table, if it exists, set to true. | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> |
| When you specify a value for a flag, the equals sign (=) is optional. | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> |
| VIEW: A virtual table defined by a SQL query. | <https://docs.cloud.google.com/bigquery/docs/reference/rest/v2/tables> |
| ALREADY_EXISTS: a dataset with the same name already exists in the region in which you tried to restore. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> |
| If you delete a materialized view, you must recreate it. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> |
| If a table has, or has had, row-level access policies, only a principal that is granted the bigquery.rowAccessPolicies.overrideTimeTravelRestrictions permission can access historical data for the table. | <https://docs.cloud.google.com/bigquery/docs/time-travel> |
| gcloud storage cp gs://BUCKET_NAME/OBJECT_NAME#GENERATION_NUMBER gs://BUCKET_NAME | <https://docs.cloud.google.com/storage/docs/using-versioned-objects> |
| delete remove, rm Delete a volume | <https://docs.railway.com/cli/volume> |
| Browse to Entra ID > App registrations, and then select the Deleted applications tab. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> |

The quote for the check after `az ad app delete`, which was still open, is among the 235. The pages were read from the maintainer's computer. The check on GitHub before each merge stays.

## When a Step Fails

| Failure | What happens |
| --- | --- |
| A page is not read from GitHub, but from the maintainer's computer it is | Another page of the vendor with the same sentence is used. If there is none, the rule is left out (BR26.1), and `docs/sources.md` says so |
| A quote is missing | The page has changed. The rule follows it, when the page still says the same. Otherwise the claim is made smaller, or the rule is left out |
| More than 13 sites or 10 minutes | `scalability-requirements.md` of U2 is looked at again before the merge |
| No macOS runner comes | The job is started again. Nothing is merged without it |

## One Point of the Technical Design Made Exact

The last review of the technical design left one point open. The check of shown commands in `internal/cli/fuzz_test.go` has a list of subcommands of the rules that may stand after a placeholder, as in `git -C <folder> show`. The new rules bring in more of them: `ls-remote` and `push` for `git`, `cp` and `show` for `bq`, which has them behind `--project_id` and `--location`. These words join that list, each with one command in the test of the check. They come from the rules and never from the input. This is an addition to the three forms of NFR6.12, and the only one.

## Rollback and Secrets

| Point | Answer |
| --- | --- |
| Undoing the last group that was merged | A pull request that reverts its commit. Its commands then give `no-rule` again, and `--list`, the README and `docs/sources.md` lose them in the same commit |
| Undoing an earlier group of rules (2, 3 or 4) | Not a plain revert, because later groups build on it. A pull request takes out its rules, with their entries in the lists of the tests, their expected answers, their rows in the README and their quotes, and lowers the numbers of rules and names in the test of NFR9.21. Its commands stay in `docs/sources.md` with the reason why they have no rule |
| The two additions to the form, when `git push` is undone | `SignsNotCovered` stays as long as `gcloud storage rm` or `bq rm` uses it, with its tests on the test rule. `FirstWord` is used by `git push` alone and goes with it |
| Undoing `--list` | A pull request that takes out the option, its lines in the help and the README, and its tests. No rule needs it |
| Undoing one rule after a release | A new version without it or with the correction, as `u5-release` says. The old version stays, marked as bad |
| Secrets | None. No trial and no check has an account |

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| One pull request for the whole unit | Nobody can read 11 rules with their pages in one go |
| `--list` last | People can use it with the rules that are there, and it shows each later group |
| Trials against real accounts | They need an account and can cost money (T34 in `tech-stack-decisions.md`) |
