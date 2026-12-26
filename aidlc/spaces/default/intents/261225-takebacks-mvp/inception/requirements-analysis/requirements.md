# Requirements

Built on `intent-statement.md`, `scope-document.md` and `team-practices.md`, and on `wireframes.md`, which holds the sample outputs.

Origins in brackets: `Q1` to `Q8` are the answers in `requirements-analysis-questions.md`, `C-01` to `C-15` are in `constraint-register.md`, `R-1` to `R-7` and `I-1` to `I-4` are in `raid-log.md`, `Scope` is `scope-document.md`, `Practices` is `team-practices.md`, `Mockups` is `wireframes.md` with its reviews, and `Stories` is a change made while `stories.md` was written. `Lead` marks a detail added here that nobody was asked about. Priorities are Must, Should and Could.

## Intent Analysis

A person who has just run a destructive command, or who is about to approve one for an agent, wants to know three things: can it be undone, how, and until when. The clock may already be running.

The worst outcome is an answer that promises too much: an undo that does not exist, a time limit that is too long, or a condition that is left out. Someone may lose data because they believed it. So one promise stands above every other requirement:

> When takebacks is not certain, it says so. It never gives a better answer than what is certain, and it never shows a command it does not know as safe.

The two main users are the person who ran the command and the person approving an agent. Scripts and agents use the same answers through exit codes and `--json`.

### Terms

| Term | Meaning |
| --- | --- |
| Rule | What takebacks knows about one command, such as `aws kms schedule-key-deletion`. One command counts as one rule, whatever its options |
| Better and worse answers | From best to worst: `YES`, `UNTIL`, `IF`, `DON'T KNOW`, `NO`. A longer time is better than a shorter one. `DON'T KNOW` makes no claim, so it is always allowed when something is not certain |
| Quoted variable | A variable inside double quotes, such as `"$DB"`. The shell keeps it as one word. Without quotes, `$DB` can turn into several words, including options. So can `"$@"`, `"${list[@]}"` and braces such as `{a,b}`, which are treated like a variable without quotes |
| Plain name | A name made only of letters, digits and the signs `.` `_` `-` `/` `:` `@`, that does not start with `-` |

## Functional Requirements

### FR1. Reading the command

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR1.1 | The command is given as one quoted argument, or on standard input when no argument is given and standard input is not a terminal | Must | Mockups |
| FR1.2 | No command, an empty one, or more than one argument is wrong usage, and the message appears at once instead of waiting for input. For more than one argument, it says to put the command in single quotes | Must | Mockups, Lead |
| FR1.3 | The text is split into words by POSIX shell quoting rules. A backslash at the end of a line joins it to the next. Text that cannot be split, such as an unclosed quote, gives `DON'T KNOW` with the reason | Must | C-02, Lead |
| FR1.4 | One run takes one command. A single leading `sudo` without options is accepted and ignored, except before a command that acts on a cloud, a cluster or an online service. There it gives `DON'T KNOW`, because the tool may use another user's settings and act on another account | Must | Q3 |
| FR1.5 | Several commands, pipes, redirects, loops, command substitution, background jobs and variable assignments before the command give `DON'T KNOW`, and the first line names what was found | Must | Q3 |
| FR1.6 | A command given by path, such as `/tmp/rm`, gives `DON'T KNOW`, because it may be another program | Must | C-02, Lead |
| FR1.7 | Input longer than 64 KiB is wrong usage | Must | Lead |
| FR1.8 | takebacks never runs the command or any part of it, and never expands variables, wildcards or `~` | Must | C-01 |
| FR1.9 | An option that takebacks does not know, or one of its own options given twice, is wrong usage. `--help` and `--version` work only as the single argument. On standard input, they are read as a command and give `DON'T KNOW` | Must | Lead |

### FR2. Deciding what is certain

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR2.1 | Each rule lists the options that change its answer and the options known not to change it. Any other option gives `DON'T KNOW`, and the first line names the option | Must | C-02, R-3 |
| FR2.2 | Different spellings of the same option, such as `--name x` and `--name=x`, or `-rf` and `-r -f`, give the same answer | Must | Lead |
| FR2.3 | An option given twice, or shortened in a way the rule does not list, gives `DON'T KNOW` | Must | C-02, Lead |
| FR2.4 | When a variable stands where a value could change the answer, the answer is the best one that is true for every value the vendor allows, for example `UNTIL at least 7 days after you run it`. If there is none, or the variable stands for the command itself, it is `DON'T KNOW` | Must | C-02, Mockups |
| FR2.5 | A quoted variable that is the value of an option, or that comes after `--` where the command supports it, does not change the answer when it can only change which thing is affected | Must | C-02, Lead |
| FR2.6 | When a command names several things and they would get different answers, the worst one is shown, and the first line says which thing it is about. Between two time limits, the shorter one is shown | Must | C-02, Lead |
| FR2.7 | A command with no rule gives `DON'T KNOW`. The output says that this does not mean it is safe, and links to where a missing rule can be reported | Must | C-02, Scope |
| FR2.8 | A variable or wildcard without quotes, or a quoted variable that stands alone before `--`, may turn into options. Each rule says whether any option of its command could make the answer worse. If one could, or this is not known, the answer is `DON'T KNOW`. If none could, FR2.4 applies | Must | C-02, Lead |
| FR2.9 | A word that the rule does not expect, such as an extra name or subcommand, gives `DON'T KNOW`, and the first line names it | Must | C-02, Lead |

### FR3. The five answers

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR3.1 | `YES`: everything the command took away comes back, nothing else has to be true, and there is no fixed end | Must | Mockups |
| FR3.2 | `UNTIL`: the same as `YES`, but only until a time | Must | Mockups |
| FR3.3 | `IF`: it can be undone only when something else is true. That is an earlier setup, or something that is or may be lost for good while the rest comes back. The first line names it. When both apply, the setup goes in the first line and the loss under `lost` | Must | Mockups |
| FR3.4 | An `IF` with a known time limit shows the limit in the first line, after the condition | Must | Mockups |
| FR3.5 | An undo that only someone else can do, such as AWS Support, is `IF`, and the first line says who | Must | Q2 |
| FR3.6 | `NO` has four forms, and the first line tells them apart: the documentation says it cannot be undone, the documentation mentions no way back, the documentation mentions only a chance to recover some of it, as for `rm`, or the time to undo it is over. The third form shows the quote about that chance and gives no undo steps | Must | C-04, Mockups, Stories |
| FR3.7 | `DON'T KNOW`: nothing better is certain. The first line gives the reason | Must | C-02 |
| FR3.8 | A `lost` row never appears under `YES` or `UNTIL` | Must | Mockups |

### FR4. Time

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR4.1 | `--ran` says when the command ran. It takes how long ago (`30m`, `2h`, `8d`, `1d12h`, with a day of 24 hours) or a date and time (`2026-12-26T03:10`, with an optional offset or `Z`). Without an offset, it is local time | Must | Scope, Mockups |
| FR4.2 | A `--ran` value that cannot be read, is in the future, or names a local time that does not exist is wrong usage. The message shows the accepted forms. When a local time happens twice, the earlier one is used, because it leaves less time | Must | Mockups, Lead |
| FR4.3 | With `--ran`, a time limit is shown as a date and time in the user's local time with the offset, followed by the time left, for example `UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)` | Must | Q1 |
| FR4.4 | Without `--ran`, a time limit is shown as a length, never as a date, and one line says how to add `--ran` | Must | Mockups |
| FR4.5 | The time left is shown in its two largest units and rounded down | Must | Lead |
| FR4.6 | When the period is known, the answer at its exact end and after it is `NO`, with the time it ended and without undo steps | Must | Mockups |
| FR4.7 | When only the shortest period is known, the answer at its end and after it is `DON'T KNOW`, and the undo steps are still shown. It becomes `NO` at the end of the longest documented period. If no longest period is documented, it stays `DON'T KNOW` | Must | Mockups |
| FR4.8 | When a setting that takebacks cannot see may change the period, an `UNTIL` shows the shortest period the documentation allows. If there is no shortest period, or the setting can switch the protection off, the answer is `IF` | Must | R-1, R-2 |
| FR4.9 | When a setting or an automatic process can end the undo early, such as an S3 lifecycle rule that deletes old versions, the answer is never `YES` or `UNTIL`. It is `IF`, with a `note` that names it and a command that shows it. When there is no other condition, the first line names it | Must | Mockups |
| FR4.10 | A limit that is the shortest possible one is marked "at least", with and without `--ran`, for example `UNTIL at least 2027-01-02 03:10 +09:00` | Must | Mockups, Lead |

### FR5. The output for people

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR5.1 | The first line answers the question by itself. The rows below it come in this order, and empty ones are left out: `check`, `undo`, `lost`, `note`, `tried`, `source` | Must | Mockups |
| FR5.2 | `check` gives commands that only read. Without `--ran`, it shows what to run before the command and what to run after it. With `--ran`, it shows only the second. A command shown in a `note` also only reads, and FR5.5, FR5.13 and FR7.1 apply to it as to a `check` | Must | Mockups, Stories |
| FR5.3 | When nothing can settle the condition, or a check shows only today's setting, the output says so | Must | Mockups |
| FR5.4 | `undo` gives the steps in order, including steps that follow the first one, such as enabling a KMS key again | Must | Brief |
| FR5.5 | Only plain names are copied from the input into the commands in `check`, `undo` and `note`. Anything else becomes a placeholder such as `<bucket>` | Must | Q4 |
| FR5.6 | `source` shows a quote for each claim the answer rests on: that it can or cannot be undone, the period, each condition and each loss. Each has its page and says which claim it supports. The only exception is FR5.7 | Must | C-03, Scope, Mockups |
| FR5.7 | For "the documentation mentions no way back", `source` shows a quote that describes the deletion and lists the pages that were read. It does not claim that the documentation says "no" | Must | C-04, Mockups |
| FR5.8 | `tried` says whether the undo was tried for real, and if so when and with which tool version | Must | C-06 |
| FR5.9 | Every output that shows a source or undo steps, including such a `DON'T KNOW`, ends with "Information from vendor documentation, not a guarantee." | Must | C-15, Mockups |
| FR5.10 | When a quote was last checked more than 180 days ago, a `note` says that the answer may be out of date. The answer and the exit code stay the same | Must | Q8 |
| FR5.11 | Answers go to standard output. Wrong usage and internal failures go to standard error, with nothing on standard output | Must | Mockups |
| FR5.12 | Control characters from the input are never printed as they are | Must | Lead |
| FR5.13 | Every option in the input that selects where the command acts, such as the account, region, project, cluster, namespace, repository or folder, appears in each command in `check`, `undo` and `note`, as in FR5.5. Examples are `--profile`, `--region`, `--project`, `--context`, `-n` and `git -C`. If a rule cannot carry one over, the answer is `DON'T KNOW` | Must | C-02, Lead |

### FR6. The output for scripts and agents

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR6.1 | Exit codes are 0 for `YES` and `UNTIL`, 1 for an internal failure, 2 for wrong usage, 3 for `IF`, 4 for `NO` and 5 for `DON'T KNOW`. They are the same with and without `--json` | Must | Q6 |
| FR6.2 | `--json` prints one JSON object with the same facts as the text: the answer, the reason, the condition, the end time with its offset, the seconds left, checks before and after, undo steps, losses, notes, whether the undo was tried, every quote with its page, date and claim, every command quote (FR7.1) with its page, date and the command it shows, and the notice | Must | Scope, Mockups |
| FR6.3 | `reason` tells apart every case that the first line tells apart in words | Must | Mockups |
| FR6.4 | A value that is unknown, one that does not apply, and "not tried" are three different things in the JSON | Must | Mockups |
| FR6.5 | The JSON carries a format version. A change that could break a script raises it and is named in the release notes | Must | Scope, Lead |

### FR7. The rules and their evidence

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR7.1 | A rule ships only when it is fully checked: quotes from official documentation support whether the command can be undone, the period, every condition and every loss; the options that change the answer are listed; the date is recorded; and an undo that runs locally for free has been tried for real. Each command in `undo`, `check` and `note` also has an official page that shows it, and for a `check` or a `note`, a page that says its output shows the condition or setting. Each of these pages has a short quote too, called a command quote. The one that shows a command is the page's usage line, or a sentence that names both the subcommand and its program or service. One word alone, such as `restore`, is not enough. A command quote appears only in the JSON, not in `source`, and FR5.10 applies to it. The weekly check in FR8.1 looks for these quotes like any other | Must | Scope, C-07, Mockups |
| FR7.2 | A "no way back is mentioned" rule is fully checked when it has a quote that describes the deletion, a list of the pages read, and the date. The pages are at least the command's reference page, and the vendor's page on deleting or recovering that resource if there is one. This is a change to the scope document, approved with the mockups | Must | Mockups |
| FR7.3 | The first release has at least 25 fully checked rules, with at least one for each of AWS, Google Cloud, Azure, kubectl, Helm, Terraform, git, GitHub, Docker, npm and `rm` | Must | Scope |
| FR7.4 | The rules of the first slice cover all five answers. `gh repo archive` is the example of `YES` and is added to `docs/sources.md` | Must | Q5, Practices |
| FR7.5 | A rule for a cloud command may ship with its undo marked as not tried | Must | C-06 |
| FR7.6 | `railway volume delete` is covered | Should | Scope |
| FR7.7 | The other commands in `docs/sources.md` are covered, as far as their rules are fully checked | Should | Scope |

### FR8. The quote check

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR8.1 | A scheduled job on GitHub Actions fetches every source page once a week and looks for every quote. Letter case counts. HTML tags, line breaks, repeated spaces and typographic quote marks do not | Must | Scope, C-11, Lead |
| FR8.2 | Each quote gets one of three results: found, missing, or page not read. "Not read" is never shown as found | Must | R-5 |
| FR8.3 | A page is tried up to 3 times, with a limit of 30 seconds each. An error status, or a page without readable text, counts as not read | Must | Lead |
| FR8.4 | The run fails when any quote is missing or any page was not read, and its log lists each one. It opens no issue and changes nothing | Must | Practices |
| FR8.5 | A release needs a run on the exact commit being released, not more than 24 hours before it is published, in which every quote was found | Must | Practices, Lead |
| FR8.6 | The date shown with a quote is the one recorded in the repository: the last day the maintainer confirmed that the quote was on its page, by reading it or from a passing run. The dates are brought up to date in a pull request before a release, so that both ways to install show the same dates | Must | C-03, Lead |

### FR9. Getting and understanding the tool

| ID | Requirement | Priority | Origin |
| --- | --- | --- | --- |
| FR9.1 | People install a single binary from GitHub Releases, or with `go install` | Must | C-05, C-12 |
| FR9.2 | `--help` shows how to use it and the exit codes. `--version` shows the version | Must | Lead |
| FR9.3 | The README shows how to install it, one example of each answer, what is not covered, the notice, and how to report a wrong or missing rule | Must | Scope |
| FR9.4 | takebacks can list the commands it has rules for | Could | Scope |

## Non-Functional Requirements

| ID | Requirement | How it is checked | Origin |
| --- | --- | --- | --- |
| NFR1 | **Speed**: an answer comes within 200 ms in at least 95 of 100 runs | Timed on the Linux runner of GitHub Actions | Lead |
| NFR2 | **Offline and harmless**: it opens no network connection, starts no other program and reads no credentials | A test that fails if any of these is attempted | C-01 |
| NFR3 | **Privacy**: it stores nothing, logs nothing and sends nothing about the command | The same test, and a check that no file is written | C-01, Lead |
| NFR4 | **Robust input**: no input makes it crash, and input it cannot read never gives exit code 0 | 60 seconds of random input in each run of the checks | Practices, Lead |
| NFR5 | **No accidental promise**: adding an unknown option to a command, replacing a value with a variable, or adding a variable without quotes, never gives a better answer. A change from `NO` to `DON'T KNOW` is allowed, because `DON'T KNOW` makes no claim | A test for every rule | C-02, Practices |
| NFR6 | **Repeatable**: the same input, time, time zone and version give the same output | Tests with a fixed clock | Practices |
| NFR7 | **Accessible**: the meaning never depends on colour or symbols. Colour appears only in a terminal and never when `NO_COLOR` is set. Lines fit in 80 columns, except commands and links | Tests on the text with and without a terminal | Mockups |
| NFR8 | **Platforms**: Linux and macOS, on amd64 and arm64 | The tests run on both systems. Each binary is started once before a release | Practices |
| NFR9 | **Maintainable**: at least 80% of statements are covered by tests | Measured in the checks before every merge | Practices |
| NFR10 | **Trustworthy releases**: binaries come with checksums, GitHub Actions are pinned to a commit hash, and each workflow has only the permissions it needs | Review of each workflow, and a check of the checksums after a release | Practices |

Uptime and scaling targets do not apply, because there is no server.

## Acceptance Examples

The time now is 2026-12-26 05:10 at offset +09:00.

| # | Given | When | Then |
| --- | --- | --- | --- |
| 1 | A KMS key deletion with a 7-day period, run 2 hours ago | It is checked with `--ran 2h` | `UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)`, both undo steps, exit code 0 |
| 2 | The same command, run 8 days ago | It is checked with `--ran 8d` | `NO`, the time it ended, no undo steps, exit code 4 |
| 3 | The same command, run exactly 7 days ago | It is checked with `--ran 7d` | `NO`, exit code 4 |
| 4 | The same command with the period in `$DAYS` | It is checked without `--ran` | `UNTIL at least 7 days after you run it`, exit code 0 |
| 5 | The same command as in 4, run 8 days ago | It is checked with `--ran 8d` | `DON'T KNOW`, undo steps, quotes and the notice, exit code 5 |
| 6 | `aws s3 rm s3://my-bucket/report.csv` | It is checked | `IF versioning was on for the bucket`, checks for before and after, a note on lifecycle rules, exit code 3 |
| 7 | The same command with an option the rule does not list | It is checked | `DON'T KNOW`, the option is named, exit code 5 |
| 8 | `git reset --hard HEAD~3` | It is checked | `IF you had no uncommitted changes`, exit code 3 |
| 9 | `docker volume rm pgdata` | It is checked | `NO way back is mentioned in the documentation`, the pages read, exit code 4 |
| 10 | `gh repo archive octo/demo` | It is checked | `YES no fixed end`, exit code 0 |
| 11 | Two commands joined with `&&` | They are checked | `DON'T KNOW`, the reason, exit code 5, and nothing is run |
| 12 | A bucket named `x;reboot` in quotes | The command is checked | The undo steps show `<bucket>`, not the name |
| 13 | `--ran yesterday` | Any command is checked | A message with the accepted forms on standard error, nothing on standard output, exit code 2 |
| 14 | `aws dynamodb delete-table --table-name orders --region eu-west-1 --profile prod` | It is checked | Every check and undo command has `--region eu-west-1 --profile prod` |
| 15 | `aws rds delete-db-instance --db-instance-identifier $DB` | It is checked | `DON'T KNOW`, because `$DB` could add `--skip-final-snapshot`, exit code 5 |
| 16 | The same command with `"$DB"` in quotes | It is checked | The same answer as with a plain name, and a placeholder in the undo steps |
| 17 | A command that names two things, one with `NO` and one with `DON'T KNOW` | It is checked | `NO`, naming the first thing, exit code 4 |
| 18 | No argument, in a terminal | takebacks starts | The usage message at once, exit code 2 |
| 19 | A documentation page answers with an error three times | The quote check runs | The page is listed as not read and the run fails |

## Success and Stop Rule

| Measure | Target | When and how |
| --- | --- | --- |
| Reports of a wrong or missing rule from someone other than the maintainer | At least 1 | Within 60 days of the first release, counted in GitHub issues and pull requests |
| Published rules that promise too much: an undo that does not exist, a time limit that is too long, or a missing condition | 0 | From reports, failed quote checks and undos tried for real, counted on day 60 |

If there is no such report on day 60 and fewer than 5 stars come from other accounts, the work stops (Q7). If there are 5 stars or more but no report, it does not stop by itself, and the maintainer decides what comes next.

## Constraints

- Written in Go and shipped as one binary (C-05).
- No spending, no deadline and one maintainer (C-08, C-09, C-10).
- Tests, releases and the scheduled check run on GitHub Actions in the existing public repository (C-11).
- The code is under Apache-2.0. Quotes stay short and link to their source (C-13, C-14).
- Pushes, pull requests and releases wait for the maintainer's go (Practices).

## Assumptions

| Assumption | Reason |
| --- | --- |
| People type commands for a POSIX shell | The first platforms are Linux and macOS. PowerShell quoting comes with Windows |
| `--help`, `--dry-run` and similar options may give `DON'T KNOW` | They change nothing, so calling them unknown is safe. A rule may list them later |
| The clock of the computer is right | takebacks makes no network calls, so it cannot check. The date it shows lets a person notice |
| Checks and undos are run in the same shell as the command | Settings such as `AWS_PROFILE` or the current Kubernetes context are not in the text, so takebacks cannot carry them over |
| Aliases and wrapper scripts are not seen | Only the text is read, so an alias looks like the command it is named after |
| Vendor documentation is right about periods and conditions | Local undos are tried for real. Cloud ones are marked as not tried (A-3 in the RAID log) |
| Short quotes with a link are acceptable to the documentation owners | Checked against each site's terms when its rules are written (A-1 in the RAID log) |

## Out of Scope

- Blocking commands, running the undo, reading cloud state or using credentials.
- SQL, and calls made through an SDK or `curl`.
- Integrations with individual agent tools.
- A Homebrew tap, Windows binaries and output in other languages.
- Trying cloud undo commands for real.
- Checking several commands in one run.

## Open Questions

| Question | Settled in |
| --- | --- |
| Which documentation sites answer GitHub's servers? FR8.5 blocks a release while one refuses | B-2, before most rules are written |
| What is the answer for `terraform state rm`? Its undo needed `-force` when tried on 2026-12-26 | When its rule is checked |
| Several quotes are still missing, for example the period for `gcloud projects delete`, the settings a restored DynamoDB table loses, and the changes `git reset --hard` discards | When each rule is written |
| How long do quotes stay useful as evidence when the text around them changes? The check sees only the quote | After the first months of the scheduled check |
