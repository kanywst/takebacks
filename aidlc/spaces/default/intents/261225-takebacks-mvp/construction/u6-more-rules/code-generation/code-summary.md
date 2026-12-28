# Code Summary: `u6-more-rules`

All 22 steps of `code-generation-plan.md` are done. The program has 43 rules for 52 command names, and `--list` prints them. No collected command had to be left out. Nothing was pushed or released, and no undo was tried on a real account.

## Files

| Place | What it holds |
| --- | --- |
| `internal/cli/run.go`, `arguments.go`, `messages.go` | `--list` |
| `internal/rules/form.go`, `problems.go`, `problems_command.go`, `internal/engine/match.go`, `fill.go` | Two additions to the form of a rule: signs in a name that it does not cover, and a first word that is the place |
| `internal/demo/clear.go`, `second.go` | The test rule for both additions |
| `internal/rules/git_push.go` | `git push` with force |
| `internal/rules/aws_recycle_bin.go`, `aws_ec2_delete_volume.go`, `aws_ec2_delete_snapshot.go`, `aws_ec2_deregister_image.go` | The three commands of EC2 that depend on the Recycle Bin |
| `internal/rules/gcloud_iam_service_accounts_delete.go`, `gcloud_storage_rm.go`, `gcloud_kms_keys_versions_destroy.go`, `gcloud_sql_instances_delete.go`, `bq.go` | The five commands of Google Cloud |
| `internal/rules/az_ad_app_delete.go`, `railway.go` | Azure and Railway, with the second names of `railway volume delete` |
| `internal/rules/az.go` | The harmless options of `az` are one helper now. The other answers are the same |
| `internal/rules/shipped.go` | The list of all rules |
| `README.md`, `docs/sources.md` | The new commands, and every quote with its page and the day it was read |
| Tests | New: `internal/cli/list_test.go`, `first_word_test.go`, `release_azure_railway_test.go`, `internal/engine/first_word_test.go`, `signs_test.go`, `internal/rules/shipped_azure_railway_test.go`. The others are listed below |

`go.mod` and the workflows are unchanged.

## Test Coverage

| Check | Result |
| --- | --- |
| All tests on macOS (arm64) | Pass |
| All tests in a Linux container (arm64), project read-only | Pass |
| Statements covered in the whole module | 97.3%, the limit is 80% |
| `gofmt`, `go vet`, `golangci-lint` 2.16.0, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 | No findings |
| Builds for Linux and macOS on amd64 and arm64 | Pass |
| Five tests with random input, 15 seconds each | Pass |
| Time in a Linux container, target 200 ms in 95 of 100 runs | Every run met it. One command: slowest 9.8 ms. `--list`: slowest 8.0 ms. Many things at once: slowest 40 ms |
| No connection, under `strace`, also for `--list` | Pass |
| `quotecheck` over all rules | 589 found, 0 missing, 0 not read, 47 seconds, 13 sites. The limits are 10 minutes and 13 sites |
| Undo of `git push`, git 2.98.0, temporary folder with a bare repository as the remote | Works from a clone that has the commit. Fails and changes nothing from one that does not |

## Tests Before the Code

| Step | What the failed run said |
| --- | --- |
| 2 | `--list: got {code:2 stdout: stderr:takebacks: unknown option --list` |
| 4 | `r.Things.SignsNotCovered undefined`. With only the field added: `TestASignThatIsNotCovered`: `got 2 "depends-on-setup"`, `want DontKnow "case-not-covered"` |
| 6 | `r.Things.FirstWord undefined`. With only the field added: `demo clear north: got the things ["north"], want []` |
| 8 | `[git push --force origin main]: got 5 "DON'T KNOW no rule for \"git push\""` |
| 11 | `[aws ec2 delete-volume --volume-id vol-1]: got 5 "DON'T KNOW no rule for \"aws ec2 delete-volume\""` |
| 13 | `[gcloud storage rm gs://photos/2026/a.jpg]: got 5 "DON'T KNOW no rule for \"gcloud storage rm\""`, and the same for the other four |
| 15 | `[az ad app delete --id 11111111-...]: got 5 "DON'T KNOW no rule for \"az ad app delete\""`, `no rule for "railway volume"` |

These were never seen failing: the change to `FuzzArguments`, the `--list` run under `strace`, `TestASignThatNobodyCanSee`, `TestAPasswordInTheAddressOfARemoteIsNotRepeated`, the new cases in `TestCommandsThatMustNotBeShown`, and `TestTheListAmongTheExamples`. They were written after the code or check test code. `TestProblemsOfSigns` was seen failing only as a build error.

## Every Claim Against Its Page

For each group a reader who had not written the rules opened the pages and tried to prove the claims wrong (Step 20). Corrections were made with the expected answers first.

| Group | What had to change |
| --- | --- |
| `git push` | Five points: push settings, a remote set up as a mirror, a quiet push, a shallow clone, and which commit the reflog shows |
| EC2 | The answers were right. Five notes: a lifecycle policy can delete a restored snapshot, one volume is asked for by its ID, the wait between the two steps, archived snapshots, and which results of the output count |
| Google Cloud | Six points: a linked dataset and a dataset in AWS or Azure do not come back, enhanced backups of Cloud SQL are elsewhere, the empty list of Cloud Storage needs another option and another way out, paused deletions change the end, and an older object can be in the list. Eight smaller ones were taken up too |
| Azure and Railway | The answers and the times were right. Three notes were wrong: who gets the email of Railway, that naming an environment does not protect the others, and that the secrets of an Azure app do come back. Five smaller points were taken up too |

Left out on purpose:

- Railway: `--project`, `--environment` and `--service` before the word `delete`. They give `DON'T KNOW`.
- EC2: a note about a lost KMS key. The page speaks only of attaching volumes.
- `git push`: tags, hooks, remote groups and pull requests are not mentioned.
- `bq rm`: a table snapshot could be recovered, but the check says no. This is the careful side.
- Common options that still give `DON'T KNOW`: `gcloud storage rm -r`, `--final-backup-expiry-time`, `bq --quiet`, and `bq rm` without `-t`, `-d` or `-r`.

## Tests Not Executed

- Every undo except that of `git push`. They need an account, and each answer says so.
- The time and the quote check on GitHub. They come with the pull requests.

## Decisions

- **`--list` works only by itself.** With anything else it is wrong usage, exit code 2.
- **A setting that the command does not show makes the answer `IF`**, with a check that reads the setting. Where no page describes a check, the answer says so.
- **An undo that overwrites its target never gets the target filled in**: the new instance of Cloud SQL and the new table of BigQuery stay for the person to choose.
- **Options that change what is lost, or whose value is a secret, are not covered**, such as `--2fa-code`. They give `DON'T KNOW`.
- **Copying an older version of an object is described in words**, because `#` starts a comment in some shells.

## Deviations From the Plan

- Two notes about Railway have their source on `railway.com` and in the source of Railway's program. The quote check does not read them, because that would be a 14th site. `docs/sources.md` names both, and says that they have to be looked at by hand.
- The claims were checked after each group, and the corrections are commits of their own (`fix: say ...`) in the same branch.
- An address with a password was repeated in the first line of a `DON'T KNOW`. That was so before this unit. It is fixed in a branch of its own, `fix/password-in-address`, which starts from `main`. `git branch -D` still shows such an address when it is typed as the name of a branch.

## Earlier Tests That Changed

| File and test | Reason |
| --- | --- |
| `cmd/takebacks/touches_test.go`, `TestTouchesNothing` | `--list` is also run under `strace` |
| `internal/cli/fuzz_test.go`, `placeholders`, `problemOfCommand`, `FuzzArguments` | The new placeholders, exactly the new forms of a command, and `--list` |
| `internal/cli/release_cloud_test.go`, `TestCloudCommandsWithoutAnAnswer` | Two messages show more words, because the longest name of a `gcloud` command is longer now |
| `internal/cli/release_cloud_test.go`, `TestNamesInVariablesForTheClouds` | New rows |
| `internal/cli/release_local_test.go`, `TestLocalCommandsWithoutAnAnswer` | `git push --force origin main` has a rule now |
| `internal/cli/run_test.go`, help text and `shownTools` | The line for `--list`, and `bq` and `railway` |
| `internal/demo/demo_test.go`, `TestTheRulesOfEachCatalogue` | The new test rule |
| `internal/engine/catalogue_test.go`, `everyCatalogue` | Good calls of the new rules |
| `internal/engine/paste_test.go`, `standIns` and `TestEveryTemplateWithEveryMixOfNames` | `bq` and `railway`, and the first word is filled in too |
| `internal/engine/paste_test.go`, `TestHostileNamesNeverGetIntoACommand` | A name with a sign that is not covered may get no command. The list of names is shared now |
| `internal/rules/shipped_all_test.go`, `readers`, samples and `triedWith` | The new commands that only read, more that are refused, and `git push` was tried |
| `internal/rules/shipped_cloud_test.go`, `TestNoCloudRuleShowsAPurge` | Stricter: each rule has its own allowed steps |
| `internal/rules/shipped_test.go`, `TestShippedHasEnoughRulesAndEveryTool` | Exactly 43 and 52 instead of at least 25 |
| `internal/rules/shipped_test.go`, `TestShippedQuotes` | The new quotes |

In the other changed test files, entries were only added.
