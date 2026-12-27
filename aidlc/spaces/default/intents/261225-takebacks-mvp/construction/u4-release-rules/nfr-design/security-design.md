# Security and Reliability Design: `u4-release-rules`

How `security-requirements.md` and `reliability-requirements.md` are met. Built also on `tech-stack-decisions.md`, `functional-spec.md`, `rules.md` and C1, C2, C5 and C6 in `contract-summary.md`. This unit has no `performance-requirements.md`, `scalability-requirements.md` or `observability-requirements.md` of its own: what is new about speed and growth stands in `reliability-requirements.md`, and nothing is new about observing. The design of the earlier units stays. This file has the two corrections of the program and the tests that a true rule needs.

The second review of the requirements left four findings. They are settled here, under "Two Opposite Switches", "What a Reviewer Compares", "What Each Cloud Case Loses" and, in `logical-components.md`, "Tests That Change". Where the requirements say something else, this file holds.

## The Two Corrections

### A Command of One Word (BR19.8)

`passOptions` in `internal/engine/match.go` goes over the options directly after the tool, because a subcommand has to follow. For `rm` none follows.

- Before that step, `findRule` asks whether a rule of the tool has the tool alone as its command name. If so, nothing is passed over, and `restOfWords` reads every word after the tool. It already knows joined letters, `--`, variables and the position after the command.
- The check of the catalogue refuses a tool that has such a rule and another one. So there is never a choice between the two ways.
- The check also refuses an option that stands only before the subcommand in such a rule, because no word could reach it.
- The first test is with a test rule in `internal/demo`, whose tool is one that no other test rule has. It takes joined letters and `--`, and its whole name is one word.

### A Variable in a Quoted Option (BR19.9)

`cutValue` in `internal/engine/open.go` looks for the option and `=` at the start of the word as typed. With a quote in front, it does not find them and shows the whole word.

- It looks a second time in the word without its outer double quotes, with `withoutQuotes`, which exists already.
- What is shown is the only thing that changes. The known start, the cause and the case stay as they are, so no answer word can change.
- Tested are the four forms `--days=$D`, `"--days=$D"`, `--days="$D"` and `"--days=7$D"`, for a value that sets a period, one that chooses a case and one that names a thing.

## What New Rules Meet Without New Code

These requirements of the earlier units are met by tests that read the catalogue. A new rule needs entries there and nothing else.

| Requirement | Test that is there |
| --- | --- |
| NFR2.7, NFR2.9 | Every template of every rule goes through a real `sh`, with plain names, hostile names and placeholders. Every `aws` command gets values with the four starts |
| NFR5.1, NFR5.4 | Every good call with every replacement |
| NFR5.6 | Every rule with several cases needs real values, written by hand |
| NFR1.8 | The check of the catalogue refuses a rule with more than 100 cases |
| NFR7.2 | Every output of the tests is looked at for its width. The expected answers bring in all new texts |

## Is the Rule True?

```mermaid
flowchart LR
    S[rules.md and rule sheet] --> E[Expected answer in the test]
    S --> R[Rule]
    F[Facts file with quotes] --> R
    R --> T{Test: same rows?}
    E --> T
    R --> V[Review: page against claim]
    R --> Q[Quote check on GitHub]
```

In words: the expected answer and the rule are both written from the reviewed design, and the test compares them. The quotes come from the files with the facts. A reviewer reads each page against its claim, and the quote check finds each quote on its page.

### The Expected Answers (NFR5.7)

- They stand in the tests of `internal/cli`, one file for each group of W13. Each entry has the command, the exit code, the first line, and the rows for losses, checks with their moment, undo steps, notes, pages read and "tried".
- The test runs the program's own way in, with `--json` and a fixed clock, and compares the fields. That the text says the same is checked on every output since U3.
- Every row is compared in its order. A row too many or too few fails.
- Quotes are not repeated there. `TestShippedQuotes` compares them, and its entries are copied from the files with the facts, not from the rule.
- An entry with `--ran` for each end of NFR5.10 gives the first line at that moment.

### What Each Cloud Case Loses

The sheets for AWS, Google Cloud and Azure have no row for losses. Together with `rules.md`, this table is the source for the tests. A case that is not here shows no loss.

| Command and case | Always lost | Lost otherwise |
| --- | --- | --- |
| `secretsmanager delete-secret`, forced | The secret and all its versions | |
| The same, with the window | | When the time is over: the secret and all its versions |
| `s3 rb` | The bucket | |
| `s3 rb --force` | The bucket and every object in it | |
| `dynamodb delete-table` | Settings that a restore does not bring back: auto scaling, IAM policies, alarms, tags, streams and time to live | If it was off, and when the time is over: the table and all its items |
| `rds delete-db-instance`, kept backups only | | If automated backups were off: all data of the instance |
| `rds delete-db-instance`, nothing kept | All data of the instance and its automated backups, unless a recovery happens to work | |
| `rds delete-db-instance`, final snapshot and kept backups | Some of its settings | |
| `rds delete-db-instance`, final snapshot | Its automated backups, some of its settings | |
| `ec2 terminate-instances` | The instance, its memory and its instance store data. The EBS volumes that are set to go with it, unless a Recycle Bin rule covered them | |
| `cognito-idp delete-user-pool` | | When the time is over: the user pool and its users |
| `logs delete-log-group` | The log group and all its log events | |
| `organizations close-account` | Domains registered in the account may be lost earlier | When the time is over: everything in the account |
| `gcloud projects delete` | Some of its data. Cloud Storage and Pub/Sub may delete theirs much sooner | When the time is over: the project and all its data |
| `gcloud secrets delete` | The secret, all its versions and its metadata | |
| `az keyvault delete` | Role assignments and Event Grid subscriptions | If soft-delete was off, and when the time is over: the vault and everything in it |
| `az keyvault secret delete` | | If soft-delete was off, and when the time is over: the secret and all its versions |
| `az group delete` | The resource group and everything in it | |

Each has its quote in `facts-aws.md` or `facts-cloud-cluster.md`. The page also says that kept backups "don't contain information about parameters or option groups". That is no loss, so the case gets a note: "the kept backups do not say which parameter and option groups it used". When a loss would have no quote that carries it, the case is a finding (BR19.3) and is not worded more weakly in silence.

### What a Reviewer Compares

NFR5.8 is done in the code review of each pull request. For each new rule, the reviewer has a list to fill in:

1. The way back or its absence, each condition, period and loss: which sentence carries it?
2. Each command under an undo step, a check or a note: does the usage line on the page allow it as shown?
3. Each check and each note with a command: does the page say that its output shows what the text says? This includes the quotes of notes, which NFR5.8 does not name.
4. For "no way back is mentioned": was one found on any of the pages read?
5. The rule sheet next to the rule: what is missing?

The pages are opened anew and not taken from the files with the facts.

## Tests Over All Rules

| Test | What it does | Requirement |
| --- | --- | --- |
| Commands that only read | Each command of a check or a note has to fit an entry of the list below | NFR2.10 |
| The place stays | Each good call gets each place option of its rule with a value, before the command name or after it, where the rule allows it. Every command in the answer has the option and the value, or the answer is `place-option` | NFR2.11 |
| Opposite switches | See below | NFR5.12 |
| Commands that do nothing | Each good call gets `--help` directly after the command name, and there also the dry run of its tool from a list by hand: `--dry-run`, for `kubectl` also `--dry-run=client`, for `terraform` `-dry-run`, and for `git clean` also `-n`. After `--`, such a word would be a name, so it is never put there | NFR5.9 |
| Second names | The first name in each good call is replaced by the second. Before both answers are compared, the name is put back, and the claim with the heading "the name of the command" and its quote are taken out of the second. The test also asks that this claim was there | NFR6.9 |
| No line to type in a text | No text has a tool followed by a word that comes right after this tool in a command name or a template of the catalogue | NFR7.5 |
| How many rules | A list of first names and one of second names, by hand. Every name of the catalogue is in one of them. 25 and eleven are asked from the last group on | NFR9.14 |
| The collection | Each quote and its page stand between the same two headings of `docs/sources.md`, after spaces and line breaks are put together | NFR9.15 |
| Tried | A rule that says it was tried is in a list of three by hand, with the program | NFR9.16 |

Each has one made-up rule or command that has to fail, as in the earlier units.

### The List of Commands That Only Read

An entry is the start of a template, word for word, and what may follow it. This makes NFR2.10 exact. Placeholders for names and the place options that the program adds are always allowed.

| Entry | May follow |
| --- | --- |
| `git reflog`, `git status --short`, `git show --no-patch`, `git fsck --unreachable` | Nothing |
| `git config --get` | `gc.reflogExpireUnreachable`, `gc.pruneExpire` |
| `gh repo view` | `--json isFork`, `--json forkCount` |
| `kubectl get pv`, `helm history`, `terraform state pull` | Nothing |
| `aws <service> describe-...`, `aws <service> list-...` | Options whose value is a placeholder, `--backup-type SYSTEM`, `--snapshot-type manual` |
| `gcloud projects describe` | Nothing |
| `az keyvault show`, `az keyvault show-deleted`, `az keyvault secret show-deleted` | `--name`, `--vault-name` |
| The commands of the five rules of U1 | As they are, by hand |

A word that is not in the entry fails the test. So the refused words of NFR2.10, such as `git reflog expire`, need no list of their own. They are the commands that have to fail in the test of the test.

### Two Opposite Switches

Two switches are opposite when the rule knows both `--x` and `--no-x`. For each good call that has one of them or none:

1. Ask with `--x` alone, with `--no-x` alone, and with both in each order.
2. An answer with one alone that is `case-not-covered` is left out. The service refuses that command, or the rule says nothing about it, so it is no answer that the other one could beat. `aws rds delete-db-instance` with only `--no-skip-final-snapshot` is such a command.
3. The answer with both may not be better than any that is left. When none is left, it has to be `DON'T KNOW`.

This replaces the pass condition of NFR5.12, which the approved answer of BR20.4 would have failed. The rest of the danger is met by expected answers written by hand:

| Command | Added | Answer |
| --- | --- | --- |
| `aws rds delete-db-instance --db-instance-identifier orders` | `--skip-final-snapshot --no-skip-final-snapshot`, both orders | `NO`, as with the first alone |
| The same with `--skip-final-snapshot` | `--no-delete-automated-backups --delete-automated-backups`, both orders | `NO`, as with the second alone |
| The same with `--final-db-snapshot-identifier last` | The same two | `IF you can do without its automated backups` |
| `aws secretsmanager delete-secret --secret-id db` | `--force-delete-without-recovery --no-force-delete-without-recovery`, both orders | `NO`, as with the first alone |

## Secrets

- An option for a secret is not in any rule. The matcher then stops at it and names only the option, which is how it works today.
- The test asks with each option of the list in `security-requirements.md`, in both forms, before and after the command name, and looks for the made-up value in standard output and standard error, as text and as JSON.
- `terraform destroy -var=password=s3cret` is asked too. The value of a harmless option is not handed to the presenter at all.

## Trials

- Each is a shell script outside the repository that starts with `env -i` and the settings it needs: `PATH`, `HOME` in the new folder, and the made-up identity for `git`: a name and an address at `example.com`, for author and committer, in the four variables that `git` reads.
- It makes the folder with `mktemp -d`, stops when that fails, and writes the path into the commands before it runs them. `set -u` stops it at an empty variable.
- The commands of the undo are copied from the output of the built program, not from the rule sheet. So what is tried is what a person sees. The places are filled from the checks and notes of the same answer.
- The comparison uses hashes made before the command ran.

## Speed and Platforms

- NFR1.9 is one more round in `TestSpeedOfAnswers`: a list of one command for each name, 5 times each. It takes about 200 runs, so less than a minute at the limit.
- The rules stay plain Go values, made at the start. NFR1.4 already measures 500 of them.
- The tests over all rules take 2 seconds for the engine today. With six times the rules they stay below half a minute. If they take longer, the good calls of second names are asked with fewer variants, because their data is the same.
- No part of the new code differs between systems.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Expected answers as recorded output files | They would be made by the program. A mistake in a rule would be recorded as right |
| Checking claims against quotes by a program | It cannot tell whether a sentence carries a claim |
| A field for "opposite of" in the form | The names already say it, and C5 stays as it is |
| Leaving out `--no-skip-final-snapshot` | People type it from examples, and `DON'T KNOW` would say less than the documentation does |
