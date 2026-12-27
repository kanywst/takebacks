# Code Summary: U4 Release Rules

All 28 steps of `code-generation-plan.md` are done. `takebacks` now has 32 rules and 4 second names, for 11 tools. The five rules of U1 are among them.

The work is in six pull requests. The first four are merged (#6, #7, #8, #9). The branches `feat/rules-aws` and `feat/rules-gcloud-azure` stand on them, and the second of them holds everything.

## Files

| Place | What it holds |
| --- | --- |
| `internal/rules/` | One file for each new rule. Shared parts are in `git.go`, `kubectl.go`, `terraform.go`, `names.go`, `aws.go`, `gcloud.go`, `az.go` and `az_keyvault.go` |
| `internal/rules/shipped*_test.go` | The list of rules and tools, every quote with its page and date, the tests over all rules |
| `internal/engine/` | A command of one word, a variable in a quoted option, and the tests over all rules |
| `internal/cli/` | Expected answers for every rule, at both sides of every time limit |
| `internal/demo/one_word.go` | New, for tests: a rule whose command has one word |
| `cmd/takebacks/` | Tests only: the 24 examples of the design, and the time of one command for each name |
| `docs/sources.md` | Every quote of every rule, and corrections of older entries |

`go.mod`, `README.md`, `docs/brief.md`, `docs/answer.schema.json` and the workflow files are unchanged. `source-manifest.json` has every file.

## Test Coverage

| Check | Result |
| --- | --- |
| All tests on macOS (arm64) | Pass |
| Statements covered in the whole module | 97.1%, the limit is 80% |
| `gofmt`, `go vet`, `golangci-lint` 2.16.0, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 | No findings |
| Builds for the four targets | Pass |
| Random input: `FuzzCommandText`, `FuzzNamesAndValues` and `FuzzRefusedText`, 15 seconds each | Pass on the last code |
| `FuzzRan` and `FuzzArguments`, 15 seconds each | Pass, before the last corrections of the texts |
| One command for each of the 36 names, limit 200 ms | Slowest 3.1 ms as text and 3.8 ms as JSON, in a Linux container (arm64) |
| The other timing tests, in the same container | Pass |
| `quotecheck` on the real pages | 329 quotes found, none missing, no page unread, about 10 seconds |

## Tests Before the Code

| Step | What the failed run said |
| --- | --- |
| 2 | `erase -rf build: got 0 "unknown-option", part "-rf"` |
| 4 | `got DON'T KNOW the answer depends on --mode=$M / want DON'T KNOW the answer depends on $M` |
| 6 | `TestTheCollectionHasEveryQuote ... aws kms schedule-key-deletion: If you do not include a value, it defaults to 30.` |
| 8 | `[git reset --hard HEAD~3]: got 5 "DON'T KNOW no rule for \"git reset\""`, and the same for all nine |
| 10 | `got "tried: no" want "tried: yes 2026-12-28 git 2.98.0"` |
| 12 | `undefined: kubectlDeletePvc`, `undefined: withName` |
| 14 | `got "tried: no" want "tried: yes 2026-12-28 terraform 1.17.3"` |
| 16 | `[aws secretsmanager delete-secret --secret-id db]: got 5 "DON'T KNOW no rule for ..."` |
| 19 | `[gcloud secrets delete projects/my-project/secrets/db]: got 5 "DON'T KNOW no rule for ..." want 4 "NO the documentation says it cannot be undone"` |

Step 22 had no failed run, because the rules were already there when its test was written. In steps 16 and 19 some expected texts were wrong, for example about the wording for a missing name. The tests were corrected there, not the rules.

## Trials

| Command | Where | Result |
| --- | --- | --- |
| `git reset --hard`, `git branch -D` | A temporary repository, git 2.98.0 | After `git reset --hard`, the new branch `rescue` held the old commits and their files, and the own branch stayed where it was. After `git branch -D`, the branch was back with the same commits |
| `terraform state rm` | A temporary folder with local state, terraform 1.17.3 | The shown steps brought back the state, and the plan showed no changes |
| `terraform state rm` | The same with an `http` backend | No backup file was written, although the vendor's page says so. A copy saved before could be pushed back |

Every other rule with an undo says "not on a real account".

## The Reading of Every Claim (Step 26)

Readers who had not written the rules opened every page and compared it with the rule. The first three groups were read twice. What changed after the last reading of a group was checked against the pages by its author only.

| Rules | Doubts | What came of them |
| --- | --- | --- |
| Local and hosting (9) | 6, then 3 | All corrected |
| Cluster and infrastructure (5) | Several, then 3 | All corrected |
| AWS (8, and `sqs purge-queue` and `kms` again) | 11, then none | 9 corrected, 2 left (see below) |
| Google Cloud and Azure (5) | 8 | All corrected |

Left as they are:

- **`aws logs delete-log-group`** says that no way back is mentioned. An article in the AWS Knowledge Center says plainly that there is none, but it refuses programs, so the quote check could never read it. The exit code is the same.
- **`aws kms schedule-key-deletion`** has the note "until both steps are done, anything that uses the key fails". The page says that some services notice it later. The note is stricter than the page.

## Tests Not Executed

- No undo and no check was run against a real account or cluster.
- The whole test suite did not run on Linux here. It does on GitHub for each pull request. Nothing ran on amd64 here, it was only built.
- The last two branches have not run on GitHub yet, because they are not pushed.

## Decisions

- **`DON'T KNOW` instead of a guess** for options that make things worse or that no page explains: `rm -P`, `--cascade` of kubectl, `-lock=false` and `-ignore-remote-version` of `terraform state rm`, and the value `Microsoft.Databricks/workspaces` of `--force-deletion-types`. The last one also deletes data that is kept otherwise.
- **`WorseOption: Exists`** also for `git clean` and `npm unpublish`. With `--dry-run` they delete nothing, so even a `NO` would say too much for an unquoted variable.
- **The check of `git reset --hard`** is `git status --short --untracked-files=all --ignore-submodules=none`, because settings can hide changes from the shorter one. A note says that files marked "assume unchanged" are still not shown.
- **`terraform destroy`** says that it cannot be undone. A tutorial of the vendor shows the prompt "There is no undo."
- **Key Vault**: the first line has the condition "and nobody purges it", because without purge protection the 7 days are not certain.
- **Backups**: the checks ask for their time and state and not only whether there is one. An old backup looked fine before.
- **`judge` in the timing test** takes 100 runs or more and needs 95% of them. For 100 runs that is the same as before, and the limit is unchanged.

## Deviations from the Plan

- `terraform.go`, `git.go`, `kubectl.go`, `gcloud.go`, `az.go` and `az_keyvault.go` hold what several rules share. The plan does not name all of them.
- Each group has further commits with the corrections from the reading.
- One saved random input changed its number, because it counts the rules.

During the build, an agent that read the claims ran a `git reset --hard` in the project by mistake. Edits of 13 test files that were not committed yet were lost and made again. No commit and none of the person's files were touched. Since then readers get only a copy.

## Design Texts That No Longer Match

- `functional-spec.md`, examples and notes: the first lines of `helm uninstall --keep-history` and of both Key Vault commands, the check of `git reset --hard`, what a deleted project loses, and the note about resources that can be restored one by one.
- `rules.md`: BR23.3 (the loss of `helm uninstall --keep-history`), and lines 287, 288 and 304.
- `facts-cloud-cluster.md`: the sentence about backups with remote state, and the versions of two Key Vault pages.
- `security-design.md`: the list of commands that only read, and "What Each Cloud Case Loses" for DynamoDB, RDS, EC2, Google Cloud projects and resource groups.
- The option lists for `rm -P` (`facts-local.md`), `--cascade` of `kubectl`, and `-lock=false` and `-ignore-remote-version` of `terraform state rm` (`functional-spec.md`, `facts-cloud-cluster.md`): the sheets call these harmless, and the rules do not in every case. An option that a rule leaves out gives `DON'T KNOW`.
- Mockup 3c, and mockup 4a of U1, which now has a note about messages sent in the 60 seconds after a purge.

## Still Open

- In `terraform destroy -var password=<secret>$X`, without quotes, the first line shows the whole word. The design has it under "What Stays Open".
- `rm -P build` gives `DON'T KNOW`, but `rm -rf "$DIR"` gives `NO` with a chance, although `$DIR` could add `-P`. AC2.8.5 asks for this `NO`. No answer promises a way back here, and the exit code is 4 in both cases.
- The first line of `docs/sources.md` still calls the quotes raw material for the rules. It is the person's text and was left.
