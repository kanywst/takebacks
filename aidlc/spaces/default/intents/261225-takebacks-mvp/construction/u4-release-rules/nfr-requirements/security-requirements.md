# Security Requirements: `u4-release-rules`

Built on NFR2, NFR3 and NFR5 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C1, C2, C5 and C6 in `contract-summary.md`. All requirements of the earlier units stay in force. The tests that go over the whole catalogue (NFR2.7, NFR2.9, NFR5.1 to NFR5.6 and NFR1.8) take in each new rule from the catalogue. Its good calls and real values are written by hand, and a rule without them fails. This file has only what those tests cannot see.

They check that a rule does not contradict itself. They cannot check that it is true. The main risk of this unit is a rule that is complete, passes every test and promises something that no page says.

## What Is Protected

| Asset | Threat | Answer |
| --- | --- | --- |
| The person's data | A rule promises more than the documentation | NFR5.7, NFR5.8 |
| The person's data | A rule says something about a command that does nothing or acts in another way | NFR5.9 |
| The person's data | A limit is one day too long | NFR5.10 |
| The person's data | A command shown as a check changes something | NFR2.10 |
| The person's data | A command is shown without the place of the original, and acts somewhere else | NFR2.11 |
| Tokens and passwords | A command holds one, and the answer repeats it | NFR3.6 |

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR2.10 | A check or a note never changes anything | Every command under a check or a note of a shipped rule starts with an entry of "Commands That Only Read" and has none of the words refused there. `IsReadOnly` in the rule alone is not enough, because the author of the rule sets it | A test over the whole catalogue. The list stands in the test, so a new command needs a second place to be changed, and the review sees it |
| NFR2.11 | The place is never lost | For every shipped rule and each place option that it knows, with a value, every command that is shown has the option with the same value, or the answer is `DON'T KNOW` with "may lead to another place" | A test over the whole catalogue |
| NFR3.6 | An option for a token or a password gets no answer, and its value is not repeated | For each option in "Options That Take a Secret", as one word with `=` and as two words, the answer is `DON'T KNOW` with `unknown-option`. The value is nowhere in the text, the JSON or standard error | A test with a made-up value |
| NFR5.7 | The expected answers do not come from the rule | For each case in `rules.md`, the test holds the whole expected answer as text: first line, exit code, losses, checks, undo steps, notes, pages read and what "tried" says. The first line is taken from `rules.md` and the rows from the rule sheet. All are written before the rule. A row too many fails as well as a missing one | A test for each case, and review of the pull request |
| NFR5.8 | Somebody else has compared every claim with its quote | Before a merge, a reviewer who did not write the rule opens every page of the new rules. For each way back or its absence, condition, period, loss, undo step, command and output of a check, they find the quote there and say whether it carries the claim. For "no way back is mentioned", they read all the pages named and look for one. Then they compare the rule with its sheet for anything left out. An open doubt is settled the way BR19.3 says, or the rule is left out | The review of the pull request. Its result, by rule, stands in the summary of the code |
| NFR5.9 | A command that does nothing gets no claim | For every new rule, with `--help` added, and with the vendor's dry run added where there is one, the answer is `DON'T KNOW` | A test over all new rules. It holds the dry run of each tool by hand |
| NFR5.10 | A limit ends when the page says | For each new rule with a period, one second before the end, at the end and one second after it give the answer that BR14 and `functional-spec.md` of U3 ask for. The two Key Vault rules are tested at both ends, 7 and 90 days. The usual 30 days of `git reset --hard` never change the answer word, one second before, at and after them. The expected moment is written as a date | Tests with a fixed clock |
| NFR5.11 | The pages say it on the day of the merge | A run of the quote check over all rules, on the commit that is to be merged, ends with exit code 0 | The workflow of U2, started by hand on the branch before each merge that adds rules. It runs on GitHub, because a site may answer the maintainer's computer and refuse GitHub, which the release needs. The totals line stands in the pull request |
| NFR5.12 | Two opposite switches never help | For every shipped rule and each of its switches that is known with and without `no-`: with both in the command, in either order, the answer is not better than the worse of the two answers with one of them alone. "Better" is meant as in NFR5.4 | A test over the whole catalogue, from the good calls. For `rds delete-db-instance` and `secretsmanager delete-secret`, the expected answers are also written by hand |

NFR5.8 needs a person or a fresh reviewer that has not seen how the rule was made. The maintainer works alone, so it is done by the code review of each pull request, and it does not replace the maintainer's go.

## Commands That Only Read

| Tool | Commands |
| --- | --- |
| `git` | `reflog`, `status`, `show`, `config --get`, `fsck`. Refused after them: `expire`, `delete`, `--lost-found`, `--output` |
| `gh` | `repo view` |
| `kubectl` | `get` |
| `helm` | `history` |
| `terraform` | `state pull` |
| `aws` | Subcommands that start with `describe-` or `list-` |
| `gcloud` | `projects describe` |
| `az` | `keyvault show`, `keyvault show-deleted`, `keyvault secret show-deleted` |

The commands of the five rules of U1 are added to the list in the test. The refused words change something or write files.

## Options That Take a Secret

| Tool | Options |
| --- | --- |
| `kubectl` | `--token`, `--username`, `--password` |
| `helm` | `--kube-token` |
| `npm` | `--otp` |
| `gcloud` | `--access-token-file`, `--trace-token` |

Tried on 2026-12-27 with the program on `main`: `docker volume rm --token=s3cret pgdata`, the same with a space, and `docker --token s3cret volume rm pgdata` show `--token` and nowhere `s3cret`, as text and as JSON.

A secret can still stand in a value that is known, such as `-var` of `terraform destroy`. An answer that comes from a rule does not show the value of a harmless option. NFR3.6 therefore also tests `terraform destroy -var=password=s3cret`, where the answer is `NO` and `s3cret` is nowhere.

## An Undo That Destroys

Two undo steps can do harm themselves. The answer says so in a note, and the tests of the two rules look for it:

- `terraform state push -force` discards every later change of the state.
- `helm rollback` puts back old settings. When somebody has installed the release again since, it replaces the new ones. The sheet of `helm uninstall` has no such note yet, so it gets one: "if the release was installed again since, this replaces the new one".

The other new undo steps (`aws rds restore-db-instance-from-db-snapshot`, `restore-db-instance-to-point-in-time`, `aws dynamodb restore-table-from-backup` and `git branch`) make something new and overwrite nothing.

## Trials Are Run Safely

W12 deletes things on purpose. Each trial runs in a new temporary folder with its own repository or state. The environment is cleared but for `PATH`, so that no `GIT_DIR`, `TF_CLI_ARGS` or credential is taken over. `HOME` points into the folder, `git` gets a made-up name and an address at `example.com` through variables of this one run, and `terraform` uses only `terraform_data`, which is built in and needs no provider. The folder is written out in full in the script, so that an empty variable cannot turn `rm` or `git clean` on something else. Before a result goes into a pull request, the folder is written as `<folder>`, and nothing else of the computer is in it.

## Does Not Apply

| Topic | Why |
| --- | --- |
| Accounts, encryption, personal data rules | As in U1 |
| New rights in the workflows (NFR10) | This unit adds no workflow. New tests run in those of U1 and U2 |

## What Stays Open

- A value that selects the place, and the name of a thing, are shown as typed. When somebody writes a password into one, such as `--server https://user:password@host`, it is shown to them again. Only that person sees it (NFR3).
- When a word is not expected, the first line shows the words before it, cut at 40 columns. A secret in the value of a known option can be among them, as in `terraform destroy -var=password=s3cret web`. It is shown only to the person who typed it, and nothing is stored or sent (NFR3).
- NFR5.8 is the judgement of a reader. A sentence that is understood wrongly twice is not found by any test. The quote and its link stand in each answer so that the person can judge.
- The test for NFR2.11 sees only the place options that the rule knows. A place that comes from a setting or an environment variable is not seen, as in U1.
