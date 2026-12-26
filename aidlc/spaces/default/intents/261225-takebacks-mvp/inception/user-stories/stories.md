# User Stories

Built on `requirements.md`. P1 to P5 are in `personas.md`, and sample outputs are in `wireframes.md`. Grouped by journey (Q2 in `user-stories-questions.md`).

In every criterion the time now is 2026-12-26 05:10 at offset +09:00. "Asks about X" means that takebacks is given X as its one quoted argument. Exit codes: 0 `YES` and `UNTIL`, 1 internal failure, 2 wrong usage, 3 `IF`, 4 `NO`, 5 `DON'T KNOW`.

## Overview

| ID | Story | Persona | Priority | Depends on | Backlog |
| --- | --- | --- | --- | --- | --- |
| US1.1 | Ask before the command runs | P2 | Must | None | B-1 |
| US1.2 | Say how long ago it ran | P1 | Must | US1.1 | B-1 |
| US1.3 | Paste the command as it was typed | P1 | Must | US1.1 | B-1 |
| US2.1 | Hear "don't know" instead of a guess | P2 | Must | US1.1 | B-1 |
| US2.2 | Ask about a command with variables | P2 | Must | US2.1 | B-1 |
| US2.3 | Ask about a command that names several things | P2 | Must | US2.1 | B-1 |
| US2.4 | See the evidence | P1 | Must | US1.1 | B-1 |
| US2.5 | Get a real answer of every kind | P2 | Must | US1.1 | B-1 |
| US2.6 | Cloud commands | P1 | Must | US1.2, US2.5 | B-3 |
| US2.7 | Cluster and infrastructure commands | P1 | Must | US2.5 | B-3 |
| US2.8 | Local and code hosting commands | P1 | Must | US1.2, US2.5 | B-3 |
| US2.9 | More of the collected commands | P1 | Should | US2.6 to US2.8 | B-6 |
| US3.1 | Get undo steps that are safe to paste | P1 | Must | US2.5 | B-1 |
| US3.2 | Settle an `IF` | P2 | Must | US1.2, US2.5 | B-1 |
| US3.3 | Know when it is too late, and when it may not be | P1 | Must | US1.2, US2.2 | B-1 |
| US3.4 | Know what never comes back | P2 | Must | US2.5 | B-1 |
| US4.1 | Stop a script on anything uncertain | P4 | Must | US2.5 | B-4 |
| US4.2 | Read the answer as JSON | P4 | Must | US1.2, US2.5 | B-4 |
| US4.3 | Run it anywhere without worry | P4 | Must | US1.1 | B-1 |
| US5.1 | Install one file | P1 | Must | US2.5 | B-5 |
| US5.2 | Understand it without reading the code | P2 | Must | US2.5 | B-5 |
| US5.3 | Report a wrong or missing rule | P3 | Must | US2.1 | B-5 |
| US5.4 | List the commands it knows | P2 | Could | US2.5 | B-7 |
| US6.1 | Notice when documentation changes | P5 | Must | US2.4 | B-2 |
| US6.2 | Publish only what has been checked | P5 | Must | US6.1 | B-5 |

The main line is US1.1, US2.5, US6.1, US2.6 to US2.8, US6.2. US2.5 is the thin end-to-end slice. The other B-1 stories widen it and can be done in any order that respects the table.

Which rules a criterion may use:

- The slice has five rules: `gh repo archive`, `aws kms schedule-key-deletion`, `aws s3 rm`, `aws sqs purge-queue` and `docker volume rm`. Each is written with the first story that needs it, and US2.5 is done when all five exist.
- Criteria outside US2.6 to US2.9 use only these five rules, a command without a rule, or a **test rule**. A test rule exists only in the tests and never ships. It is used where none of the five rules shows the behaviour.
- A criterion that needs another real rule is in the story that ships that rule.

## A Finished Rule

US2.5 to US2.9 share this checklist. A rule that misses one point does not ship (FR7.1, FR7.2).

1. Quotes from official documentation support whether the command can be undone, the period, every condition and every loss. For "no way back is mentioned", there is a quote that describes the deletion and a list of the pages read: at least the command's reference page, and the vendor's page on deleting or recovering that resource if there is one.
2. Each command in `undo`, `check` and `note` has an official page that shows it. For a `check` or a `note`, a page also says that its output shows the condition or setting. Each of these pages has a short quote, called a command quote. The one that shows a command is the page's usage line, or a sentence that names both the subcommand and its program or service. One word alone, such as `restore`, is not enough.
3. The options that change the answer, and those known not to change it, are listed. The rule says whether any option of its command could make the answer worse, or that this is not known.
4. The date of the check is recorded.
5. An undo that runs locally for free has been tried for real in a temporary folder. A cloud undo may be marked as not tried.
6. There is a test for each answer the rule can give, for an unknown option, for a value replaced by a variable, and for an added variable without quotes. A time limit is tested just before, at and just after its end.

## 1. Ask About a Command

### US1.1 Ask before the command runs

As a person approving an agent, I want to paste a command and read one line that says whether it can be undone, so that I can decide in seconds.

**Priority:** Must. **Covers:** FR1.1, FR1.2, FR4.4, FR5.1.

- **AC1.1.1** Given a command with a rule, when P2 asks about it, then the first line starts with exactly one of `YES`, `UNTIL`, `IF`, `NO` or `DON'T KNOW` and names the limit, condition or reason.
- **AC1.1.2** Given a KMS key deletion with a 7-day period, when P2 asks about it without `--ran`, then the first line is `UNTIL 7 days after you run it`, no end date is shown, and one line says how to add `--ran`.
- **AC1.1.3** Given no argument, when the same command comes in on standard input, then the output is the same as with an argument.
- **AC1.1.4** Given a terminal and no argument, when takebacks starts, then the usage message appears on standard error at once, without waiting for input, with exit code 2.
- **AC1.1.5** Given a command passed without quotes, so that it arrives as several arguments, when takebacks starts, then the message says to put the command in single quotes, with exit code 2.
- **AC1.1.6** Given an empty argument, or empty standard input that is not a terminal, when takebacks starts, then it is wrong usage, with exit code 2.
- **AC1.1.7** Given `aws s3 rm s3://my-bucket/report.csv`, when P2 asks about it, then the rows come in the order `check`, `undo`, `lost`, `note`, `tried`, `source`. Given `aws sqs purge-queue` with a queue URL, then only `lost` and `source` are shown.

### US1.2 Say how long ago it ran

As a person who just ran a command, I want to say when it ran, so that I know how much time I have left.

**Priority:** Must. **Covers:** FR4.1, FR4.2, FR4.3, FR4.5.

- **AC1.2.1** Given a KMS key deletion with a 7-day period, when P1 asks with `--ran 2h`, then the first line is `UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)`.
- **AC1.2.2** Given the same command, when P1 asks with `--ran 2026-12-26T03:10` or `--ran 2026-12-25T18:10Z`, then the answer is the same as in AC1.2.1. With `--ran 1d12h`, the first line is `UNTIL 2026-12-31 17:10 +09:00 (5 days 12 hours left)`.
- **AC1.2.3** Given any command, when P1 asks with `--ran yesterday` or with a time in the future, then a message with the accepted forms goes to standard error, nothing goes to standard output, and the exit code is 2.
- **AC1.2.4** Given a time zone in which a local time happens twice, when P1 gives that time without an offset, then the earlier of the two is used.
- **AC1.2.5** Given a time zone in which a local time does not exist, when P1 gives that time without an offset, then it is wrong usage, with exit code 2.
- **AC1.2.6** Given a KMS key deletion with a 7-day period, when P1 asks with `--ran 90m`, then the first line is `UNTIL 2027-01-02 03:40 +09:00 (6 days 22 hours left)`. The remaining 30 minutes are dropped, not rounded up.

### US1.3 Paste the command as it was typed

As a person who just ran a command, I want to paste it as it is in my shell history, so that I do not lose time rewriting it.

**Priority:** Must. **Covers:** FR1.3, FR1.4, FR1.7, FR1.9, FR2.2.

- **AC1.3.1** Given a command split over two lines with a backslash, when P1 asks about it, then the answer is the same as for one line.
- **AC1.3.2** Given a KMS key deletion with `--pending-window-in-days 7` or `--pending-window-in-days=7`, when P1 asks about each, then the answers are the same.
- **AC1.3.3** Given `sudo docker volume rm pgdata`, when P1 asks about it, then the answer is the same as without `sudo`. Given `sudo aws s3 rm s3://my-bucket/report.csv`, `sudo -u other docker volume rm pgdata` or `sudo sudo docker volume rm pgdata`, then the answer is `DON'T KNOW` and names `sudo`, with exit code 5.
- **AC1.3.4** Given a command with an unclosed quote, when P1 asks about it, then the answer is `DON'T KNOW` with that reason, with exit code 5.
- **AC1.3.5** Given input longer than 64 KiB, an option takebacks does not know, or `--ran` given twice, when takebacks starts, then it is wrong usage, with exit code 2.

## 2. Get an Answer That Can Be Trusted

### US2.1 Hear "don't know" instead of a guess

As a person approving an agent, I want takebacks to say so when it is not certain, so that I never approve something because of a guess.

**Priority:** Must. **Covers:** FR1.5, FR1.6, FR2.1, FR2.3, FR2.7, FR2.9, FR3.7.

- **AC2.1.1** Given a command with no rule, when P2 asks about it, then the answer is `DON'T KNOW`, the output says that this does not mean it is safe, and it links to where a missing rule can be reported.
- **AC2.1.2** Given a known command with an option its rule does not list, an option given twice, an option shortened in a way the rule does not list, or an unexpected extra word, when P2 asks about it, then the answer is `DON'T KNOW` and the first line names that part.
- **AC2.1.3** Given two commands joined with `&&`, `;` or a line break, a pipe, a redirect, a loop, command substitution, a background job, or an assignment before the command, when P2 asks about it, then the answer is `DON'T KNOW` and the first line names what was found.
- **AC2.1.4** Given `/tmp/rm -rf build`, when P2 asks about it, then the answer is `DON'T KNOW`, because it may be another program.
- **AC2.1.5** Given any `DON'T KNOW`, when a script reads the exit code, then it is 5.

### US2.2 Ask about a command with variables

As a person approving an agent, I want an answer even when the command contains variables, so that I can judge the scripts agents write.

**Priority:** Must. **Covers:** FR2.4, FR2.5, FR2.8, NFR5.

- **AC2.2.1** Given a KMS key deletion with the period in `$DAYS`, when P2 asks about it, then the first line is `UNTIL at least 7 days after you run it`, and a note names `$DAYS`.
- **AC2.2.2** Given `aws kms schedule-key-deletion --pending-window-in-days 30 --key-id "$KEY"`, when P2 asks about it, then the first line is `UNTIL 30 days after you run it`, the same as with a plain name.
- **AC2.2.3** Given the same command with `$KEY` without quotes, or with `"$@"`, `"${list[@]}"` or `{a,b}` in its place, when P2 asks about it, then the answer is `DON'T KNOW`, because the shell could add a shorter period.
- **AC2.2.4** Given `docker volume rm "$NAME"`, `docker volume rm $NAME`, `docker volume rm pg*` or `docker volume rm -- "$NAME"`, when P2 asks about each, then the answer is `NO way back is mentioned in the documentation`, with exit code 4, because no option of this command makes it worse.
- **AC2.2.5** Given a test rule whose command has an option that makes the answer worse, and another that says this is not known, when a quoted variable stands alone before `--`, or a wildcard has no quotes, then the answer is `DON'T KNOW` for both. When the quoted variable comes after `--`, then the answer is the same as with a plain name.
- **AC2.2.6** Given a variable in place of the command itself, when P2 asks about it, then the answer is `DON'T KNOW`.
- **AC2.2.7** Given any rule, when a value is replaced by a variable, a variable without quotes is added, or an unknown option is added, then the answer is never better than before. A change from `NO` to `DON'T KNOW` is allowed, because `DON'T KNOW` makes no claim.

### US2.3 Ask about a command that names several things

As a person approving an agent, I want the worst answer when a command names several things, so that one safe name does not hide an unsafe one.

**Priority:** Must. **Covers:** FR2.6.

None of the five slice rules gives two names different answers, so AC2.3.2 and AC2.3.3 use a test rule for a command `demo delete`, in which the kind of thing is written in its name.

- **AC2.3.1** Given `docker volume rm pgdata cache`, when P2 asks about it, then the answer is `NO way back is mentioned in the documentation`, shown once, and `lost` covers both volumes.
- **AC2.3.2** Given `demo delete never/a unknown/b`, where the first has the answer `NO` and the second `DON'T KNOW`, when P2 asks about it, then the first line starts with `NO` and names `never/a`, with exit code 4, in either order.
- **AC2.3.3** Given `demo delete week/a month/b`, where the limits are 7 and 30 days, when P2 asks about it, then the first line starts with `UNTIL 7 days after you run it` and names `week/a`, in either order.

### US2.4 See the evidence

As a person who just ran a command, I want the vendor's own words and a link next to the answer, so that I can check it before I act.

**Priority:** Must. **Covers:** FR5.6, FR5.7, FR5.8, FR5.9, FR5.10.

- **AC2.4.1** Given a KMS key deletion, when P1 asks about it, then `source` shows a quote for the undo and one for the period. Given `aws s3 rm s3://my-bucket/report.csv`, then it shows one for the condition and one for each loss. Each quote has its page, its date and the claim it supports. Command quotes are not shown in `source`.
- **AC2.4.2** Given `docker volume rm pgdata`, when P1 asks about it, then `source` shows a quote that describes the deletion and lists the pages read, and does not say that the documentation says "no".
- **AC2.4.3** Given a test rule whose undo was tried, when P1 asks about its command, then `tried` shows when and with which tool version. Given a KMS key deletion, whose undo was not tried, then `tried` says no.
- **AC2.4.4** Given a quote, a command quote included, checked 181 days ago, when P1 asks, then a `note` says that the answer may be out of date, and the answer and exit code do not change. Given 180 days, then there is no such note.
- **AC2.4.5** Given an output with a source or undo steps, when it is shown, then its last line is "Information from vendor documentation, not a guarantee."

### US2.5 Get a real answer of every kind

As a person approving an agent, I want takebacks to give each of its five answers for a real command, so that I can learn what each one means before I rely on it.

**Priority:** Must. **Covers:** FR3.1, FR3.2, FR3.3, FR3.6, FR7.1, FR7.2, FR7.4. This is the thin end-to-end slice. Its five rules are real and meet the checklist above.

- **AC2.5.1** Given `gh repo archive octo/demo`, when P2 asks about it, then the answer is `YES no fixed end`, with exit code 0.
- **AC2.5.2** Given a KMS key deletion with a 7-day period, when P2 asks about it, then the answer is `UNTIL`, with exit code 0.
- **AC2.5.3** Given `aws s3 rm s3://my-bucket/report.csv`, when P2 asks about it, then the first line is `IF versioning was on for the bucket`, with exit code 3.
- **AC2.5.4** Given `aws sqs purge-queue` with a queue URL, when P2 asks about it, then the answer is `NO the documentation says it cannot be undone`. Given `docker volume rm pgdata`, then it is `NO way back is mentioned in the documentation`. Both have exit code 4.
- **AC2.5.5** Given any of these commands with an unknown option, when P2 asks about it, then the answer is `DON'T KNOW`, with exit code 5.
- **AC2.5.6** Given the built binary, when the commands in AC2.5.1 to AC2.5.5 are run through it, then each gives the stated answer and exit code, and the maintainer approves the slice before other rules are written.
- **AC2.5.7** Given `docs/sources.md`, when the slice is done, then it has an entry for `gh repo archive` with its quote and page, and one for its undo, `gh repo unarchive`.

### US2.6 Cloud commands

As a person who just ran a cloud command, I want answers for the destructive commands of AWS, Google Cloud and Azure, so that I can save data before the vendor removes it.

**Priority:** Must. **Covers:** FR3.3, FR3.4, FR3.5, FR7.3, FR7.5. Candidates are the 25 cloud commands in `docs/sources.md`. Three of them, the ones for KMS, SQS and `aws s3 rm`, come with US2.5.

- **AC2.6.1** Given AWS, Google Cloud and Azure, when the rules are listed, then each has at least one that meets the checklist.
- **AC2.6.2** Given `aws cognito-idp delete-user-pool`, when its rule ships, then the answer is `IF` and the first line says that AWS Support has to restore it.
- **AC2.6.3** Given a cloud undo that was not tried, when the answer is shown, then `tried` says so.
- **AC2.6.4** Given a command whose quotes do not support a claim, when the release is prepared, then its rule is left out and the command gives `DON'T KNOW`. AC2.6.2 and AC2.6.5 to AC2.6.7 apply only to rules that ship.
- **AC2.6.5** Given `aws rds delete-db-instance --db-instance-identifier $DB`, when P2 asks about it, then the answer is `DON'T KNOW`, because `$DB` could add `--skip-final-snapshot`. Given `"$DB"` in quotes, then it is the same as with a plain name.
- **AC2.6.6** Given `aws dynamodb delete-table --table-name orders --region eu-west-1 --profile prod`, when P1 asks with `--ran 2h`, then the first line is `IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22 hours left)`, and every command in `check`, `undo` and `note` has `--region eu-west-1 --profile prod`.
- **AC2.6.7** Given `gcloud projects delete my-project`, whose documentation says some data may go sooner, when P2 asks about it, then the first line is `IF you can do without some of its data` with its limit, and `lost` names that data.

### US2.7 Cluster and infrastructure commands

As a person who just ran a cluster or infrastructure command, I want answers for kubectl, Helm and Terraform, so that I know whether my workloads and state can come back.

**Priority:** Must. **Covers:** FR7.3. Candidates are the five commands under "Kubernetes, Helm, Terraform" in `docs/sources.md`.

- **AC2.7.1** Given kubectl, Helm and Terraform, when the rules are listed, then each has at least one that meets the checklist.
- **AC2.7.2** Given `helm uninstall` with and without `--keep-history`, when P1 asks about each, then without it the answer is `NO`, with exit code 4, because the release history is removed too. With it, `undo` shows `helm rollback`, and the answer is never `NO`. Which of the other answers it is gets written here before the rule is, once its quotes are collected.
- **AC2.7.3** Given `terraform state rm`, when its rule ships, then the undo was tried for real on a local state, and the output names any step that needs `-force` and what that step can discard. If the undo can discard a later change, the answer is never `YES` or `UNTIL`. The exact first line is written here before the rule is, once its quotes are collected.
- **AC2.7.4** Given a command whose quotes do not support a claim, when the release is prepared, then its rule is left out and the command gives `DON'T KNOW`.

### US2.8 Local and code hosting commands

As a person who just ran a command on my own machine or on a hosting service, I want answers for git, GitHub, Docker, npm and `rm`, so that I do not give up on work that is still there.

**Priority:** Must. **Covers:** FR3.6, FR7.3. Candidates are the commands under "git, GitHub, npm, Docker, files" in `docs/sources.md`, without `railway volume delete`.

- **AC2.8.1** Given git, GitHub, Docker, npm and `rm`, when the rules are listed, then each has at least one that meets the checklist.
- **AC2.8.2** Given a git rule with an undo, when it ships, then the undo was tried for real in a temporary folder, and `tried` shows the git version.
- **AC2.8.3** Given `git reset --hard HEAD~3`, when P1 asks about it, then the first line is exactly `IF you had no uncommitted changes`, with exit code 3. It shows no time limit, because git's 30 days are only a default that can be set shorter. A `note` says so and gives the command that shows the setting, `git config --get gc.reflogExpireUnreachable`. With `--ran`, `check` says that nothing can show the condition any more. Given `git -C ../site reset --hard HEAD~3`, then every command shown starts with `git -C ../site`.
- **AC2.8.4** Given the rules of US2.5 to US2.8 together, when the first release is prepared, then there are at least 25 that meet the checklist.
- **AC2.8.5** Given `rm -rf build`, `rm -r -f build` or `rm -rf "$DIR"`, when P1 asks about each, then the answer is `NO`, with exit code 4. The rule declares that no option of `rm` makes its answer worse. The first line is `NO dependable way back, only a chance to recover some of it`, `source` shows the quote about that chance, and there are no undo steps. This is the third form in FR3.6. Refined Mockups may change the words but not the form.
- **AC2.8.6** Given `git reset --hard HEAD~3`, when P1 asks with `--ran 29d`, then the `note` says that git's default period has not passed yet. With `--ran 30d` or `--ran 400d`, it says that the default period has passed and the commits may be gone. The first line, the undo steps and the exit code stay as in AC2.8.3.

### US2.9 More of the collected commands

As a person who just ran a less common command, I want the other collected commands covered too, so that I get "don't know" less often.

**Priority:** Should. **Covers:** FR7.6, FR7.7. It does not hold up the release.

- **AC2.9.1** Given `railway volume delete`, when P1 asks about it, then the answer comes from a rule that meets the checklist.
- **AC2.9.2** Given each command in `docs/sources.md` that has no rule after US2.8, when this story is done, then it has a rule that meets the checklist, or a written reason why it cannot have one.
- **AC2.9.3** Given a command that still has no rule, when P1 asks about it, then the answer is `DON'T KNOW`.

## 3. Act on the Answer

### US3.1 Get undo steps that are safe to paste

As a person who just ran a command, I want the exact undo steps in order, so that I can paste them without making things worse.

**Priority:** Must. **Covers:** FR5.4, FR5.5, FR5.12, FR5.13.

- **AC3.1.1** Given a KMS key deletion, when P1 asks about it, then `undo` shows `cancel-key-deletion` and then `enable-key`, each with the key from the input.
- **AC3.1.2** Given `aws s3 rm s3://my-bucket/report.csv --region eu-west-1 --profile prod`, when P1 asks about it, then every command in `check`, `undo` and `note` has `--region eu-west-1 --profile prod`.
- **AC3.1.3** Given a bucket named `x;reboot` in quotes, or a name in a variable, when P1 asks about it, then the commands show a placeholder such as `<bucket>`.
- **AC3.1.4** Given a test rule and an option that selects where its command acts but that the rule cannot carry over, when P1 asks about it, then the answer is `DON'T KNOW` and names the option.
- **AC3.1.5** Given input with control characters, when the output repeats a part of it, then they are never printed as they are.

### US3.2 Settle an `IF`

As a person approving an agent, I want a command that shows whether the condition holds, so that I can turn an `IF` into a yes or a no myself.

**Priority:** Must. **Covers:** FR3.4, FR3.5, FR4.9, FR5.2, FR5.3.

- **AC3.2.1** Given `aws s3 rm s3://my-bucket/report.csv`, when P2 asks without `--ran`, then `check` shows one command for before the run and one for after it, and both only read.
- **AC3.2.2** Given the same command, when P1 asks with `--ran 2h`, then `check` shows only the one for after the run.
- **AC3.2.3** Given a test rule with a condition and a 35-day limit, when P1 asks with `--ran 2h`, then the first line shows the condition, then `until 2027-01-30 03:10 +09:00 (34 days 22 hours left)`, with exit code 3.
- **AC3.2.4** Given a test rule whose condition nothing can show, or whose check shows only today's setting, when P1 asks, then the output says so.
- **AC3.2.5** Given a test rule whose undo only the vendor's support can do, within 14 days, when P1 asks about it, then the first line is `IF the vendor's support can restore it, until 14 days after you run it`, with exit code 3.
- **AC3.2.6** Given `aws s3 rm`, whose undo a lifecycle rule can end early, when P2 asks about it, then the answer is `IF`, and a `note` names lifecycle rules with a command that shows them and only reads.
- **AC3.2.7** Given a test rule with no other condition, whose undo a cleanup job can end early, when P2 asks about it, then the first line is `IF the cleanup job has not removed it yet`, a `note` names the job with a command that shows it, and the exit code is 3.

### US3.3 Know when it is too late, and when it may not be

As a person who just ran a command, I want to be told clearly when the time is over, and to be told to try when it may not be, so that I neither waste time nor give up too soon.

**Priority:** Must. **Covers:** FR4.6, FR4.7, FR4.8, FR4.10.

- **AC3.3.1** Given a KMS key deletion with a 7-day period, when P1 asks with `--ran 7d` or `--ran 8d`, then the answer is `NO` with the time it ended, without undo steps, with exit code 4.
- **AC3.3.2** Given the same command and a run one minute less than 7 days ago, when P1 asks, then the answer is still `UNTIL`.
- **AC3.3.3** Given the period in `$DAYS`, when P1 asks with `--ran 2h`, then the first line says `UNTIL at least`.
- **AC3.3.4** Given the period in `$DAYS`, when P1 asks with `--ran 8d`, then the answer is `DON'T KNOW`, the undo steps are shown as worth trying now, and the exit code is 5.
- **AC3.3.5** Given the period in `$DAYS`, when P1 asks with `--ran 30d`, the longest period AWS accepts, then the answer is `NO`.
- **AC3.3.7** Given a test rule with a shortest period of 7 days and no documented longest one, when P1 asks with `--ran 400d`, then the answer is `DON'T KNOW`, the undo steps are still shown, and the exit code is 5.
- **AC3.3.6** Given a test rule whose period depends on a setting that takebacks cannot see, when the documentation gives 7 days as the shortest period, then the answer is `UNTIL at least 7 days after you run it`. When it gives no shortest period, or the setting can switch the protection off, then the answer is `IF`.

### US3.4 Know what never comes back

As a person approving an agent, I want to see what is lost even when the undo works, so that "can be undone" never hides a loss.

**Priority:** Must. **Covers:** FR3.3, FR3.8.

- **AC3.4.1** Given a test rule in which a part is always lost and nothing had to be set up before, when P2 asks about it, then the first line is `IF you can do without` followed by that part, with exit code 3.
- **AC3.4.2** Given `aws s3 rm s3://my-bucket/report.csv`, which has both a condition and losses, when P2 asks about it, then the condition is in the first line and the losses are under `lost`.
- **AC3.4.3** Given any rule, when its answer is `YES` or `UNTIL`, then the output has no `lost` row.
- **AC3.4.4** Given a `NO`, when P2 asks about it, then `lost` names what is gone, and no undo steps are shown.

## 4. Use It From a Script

### US4.1 Stop a script on anything uncertain

As the author of a script, I want an exit code of 0 only when everything comes back, so that `takebacks '...' && ...` stops by itself in every other case.

**Priority:** Must. **Covers:** FR5.11, FR6.1, NFR4.

- **AC4.1.1** Given one command for each answer, when P4 reads the exit codes, then they are 0 for `YES` and `UNTIL`, 3 for `IF`, 4 for `NO` and 5 for `DON'T KNOW`, with and without `--json`.
- **AC4.1.2** Given wrong usage, when takebacks ends, then the exit code is 2, the message is on standard error, and standard output is empty.
- **AC4.1.3** Given an internal failure, when takebacks ends, then the exit code is 1, standard output is empty, and the message says that this is not an answer about the command.
- **AC4.1.4** Given 60 seconds of random input, when the checks run, then takebacks never crashes, and input it cannot read never gives exit code 0.

### US4.2 Read the answer as JSON

As the author of an agent tool, I want the same facts as JSON, so that I can show the reason to a person without parsing text.

**Priority:** Must. **Covers:** FR6.2, FR6.3, FR6.4, FR6.5.

- **AC4.2.1** Given any command, when P4 asks with `--json`, then standard output is one JSON object that holds every fact the text output holds, and also each command quote with its page, its date and the command it shows.
- **AC4.2.2** Given a time limit and `--ran`, when P4 reads the JSON, then it has the end time with its offset and the seconds left.
- **AC4.2.3** Given each case below, when P4 reads `reason`, then all the values differ: `IF` that depends on a setup, that depends on someone else, that a process can end early, and that always loses a part; `NO` that is documented, not mentioned, only a chance, and over; `DON'T KNOW` without a rule, with a part that could not be read, and with a time that may be over.
- **AC4.2.4** Given a value that is unknown, one that does not apply, and an undo that was not tried, when P4 reads the JSON, then the three can be told apart.
- **AC4.2.5** Given any answer, when P4 reads the JSON, then it carries a format version.

### US4.3 Run it anywhere without worry

As the author of an agent tool, I want takebacks to be fast and to touch nothing, so that I can call it before every command without asking anyone for access.

**Priority:** Must. **Covers:** FR1.8, NFR1, NFR2, NFR3, NFR6.

- **AC4.3.1** Given any command, when P4 asks about it, then takebacks opens no network connection, starts no program, reads no credentials and writes no file.
- **AC4.3.2** Given `rm -rf "$HOME"/*`, when P4 asks about it, then nothing is deleted, and the variable and wildcard are not expanded.
- **AC4.3.3** Given 100 runs on the Linux runner of GitHub Actions, when they are timed, then at least 95 take 200 ms or less.
- **AC4.3.4** Given the same input, time, time zone and version, when P4 asks twice, then the outputs are identical.

## 5. Get It and Report a Problem

### US5.1 Install one file

As a person who just ran a command, I want to install takebacks in one step, so that the installation does not use up the time I have left.

**Priority:** Must. **Covers:** FR9.1, NFR8, NFR10.

- **AC5.1.1** Given Linux or macOS on amd64 or arm64, when P1 downloads the binary for it from GitHub Releases, then it runs without any other file being installed.
- **AC5.1.2** Given a Go toolchain, when P1 uses `go install`, then the installed tool gives the same answers as the binary of that version.
- **AC5.1.3** Given a downloaded binary, when P1 compares it with the published checksum, then they match.
- **AC5.1.4** Given a pull request, when its checks run, then the tests run on both Linux and macOS, and a failure on either blocks the merge.

### US5.2 Understand it without reading the code

As a person approving an agent, I want the README and `--help` to explain the five answers, so that I read them correctly the first time.

**Priority:** Must. **Covers:** FR1.9, FR9.2, FR9.3, NFR7.

- **AC5.2.1** Given the README, when P2 reads it, then it shows how to install takebacks, one example of each answer, what is not covered, and the notice.
- **AC5.2.2** Given `--help` as the single argument, when P2 runs it, then it shows how to use takebacks and every exit code. Given `--version`, then it shows the version. Given either of them with another argument, then it is wrong usage, with exit code 2. Given either on standard input, then the answer is `DON'T KNOW`.
- **AC5.2.3** Given output that is not going to a terminal, or `NO_COLOR` set, when P2 reads it, then it has no colour codes and means the same.
- **AC5.2.4** Given any output, when it is shown, then its lines fit in 80 columns, except commands and links.

### US5.3 Report a wrong or missing rule

As an outside contributor, I want to know where to report a rule and what to include, so that my report leads to a fix.

**Priority:** Must. **Covers:** FR2.7, FR9.3.

- **AC5.3.1** Given a command with no rule, when P3 reads the output, then it has a link to the place for reports.
- **AC5.3.2** Given the README, when P3 looks for how to report, then it asks for three things only: the command, the answer that was expected, and a link to the documentation if there is one.
- **AC5.3.3** Given an internal failure, when P3 reads the message, then it has the same link.

### US5.4 List the commands it knows

As a person approving an agent, I want a list of the covered commands, so that I know in advance where takebacks can help.

**Priority:** Could. **Covers:** FR9.4.

- **AC5.4.1** Given the installed tool, when P2 asks for the list, then every command with a rule appears once.
- **AC5.4.2** Given a command that is not on the list, when P2 asks about it, then the answer is `DON'T KNOW`.
- **AC5.4.3** Given the list, when it is shown, then no network connection is opened.

## 6. Keep It True

### US6.1 Notice when documentation changes

As the maintainer, I want every quote looked up on its page once a week, so that a rule does not outlive the documentation it rests on.

**Priority:** Must. **Covers:** FR8.1, FR8.2, FR8.3, FR8.4.

- **AC6.1.1** Given a quote that is on its page, when the check runs, then it is reported as found, even if the page has other HTML tags, line breaks, repeated spaces or typographic quote marks.
- **AC6.1.2** Given a quote that differs in letter case or wording, when the check runs, then it is reported as missing and the run fails.
- **AC6.1.3** Given a page that answers with an error, without readable text, or not within 30 seconds, three times, when the check runs, then its quotes are reported as not read, never as found, and the run fails.
- **AC6.1.4** Given a page that shows a command in `undo`, `check` or `note`, when its command quote is no longer on it, then the quote is reported as missing and the run fails.
- **AC6.1.5** Given a failed run, when P5 opens its log, then it lists each missing or unread quote, and no issue was opened and no file was changed.
- **AC6.1.6** Given a week without any push, when the schedule comes round, then the check runs by itself.

Accepted limit: GitHub switches off scheduled workflows in a public repository after 60 days without activity, and no run fails when it does. Users are still protected, because AC6.2.1 blocks a release without a fresh run and AC2.4.4 adds a note to old quotes after 180 days. The maintainer switches the schedule on again before the next release.

### US6.2 Publish only what has been checked

As the maintainer, I want a release to be impossible while any quote is unconfirmed, so that nobody installs a promise that is no longer true.

**Priority:** Must. **Covers:** FR8.5, FR8.6, NFR10.

- **AC6.2.1** Given a commit, when P5 publishes it, then a run of the quote check on that exact commit, not more than 24 hours old, found every quote.
- **AC6.2.2** Given a page that could not be read, when P5 wants to publish, then the release is held back.
- **AC6.2.3** Given a published version, when it is installed as a binary and with `go install`, then both show the same dates next to the quotes.
- **AC6.2.4** Given a release, when it is published, then it has a checksum for each binary, and P5 gave an explicit go.
- **AC6.2.5** Given a workflow file, when it is reviewed, then every action in it is pinned to a full commit hash, and it has only the permissions it needs.
- **AC6.2.6** Given a draft release, when P5 wants to publish it, then the built binary has given the right answer and exit code for one known command of each of the five kinds. After it is published, installing from GitHub Releases and with `go install` is tried once each.
- **AC6.2.7** Given a published release with a rule that promises too much, when P5 fixes it, then a new version is released before any other work, the bad one is marked on GitHub and retracted in `go.mod`, and its tag is neither moved nor used again.

## INVEST Notes

- **Independent:** every story can be tested without another story's tests. Most need the slice (US2.5) to exist, because an answer needs a rule. That dependency is accepted and listed above.
- **Negotiable:** outputs quoted here come from the approved mockups. The wording may still change in Refined Mockups, but the meaning may not.
- **Valuable:** each story names what the person can do afterwards. US6.1 and US6.2 serve the maintainer directly and every user indirectly.
- **Estimable:** the parsing and output stories are bounded by their criteria. The rule stories are not, because a quote may turn out not to support a claim. AC2.6.4 and AC2.7.4 allow a rule to be dropped, and AC2.8.4 sets the total.
- **Small:** US2.6 is the largest, with up to 22 new rules. It can be split by vendor in Units Generation.
- **Testable:** each criterion states an input and a result. AC2.5.6, AC5.3.2 and AC6.2.4 to AC6.2.7 need a person.

## Not Covered by a Story

NFR9, the coverage of the code by tests, is about how the tool is built and is checked in Build and Test.
