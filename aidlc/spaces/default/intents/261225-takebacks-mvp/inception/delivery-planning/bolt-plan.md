# Bolt Plan

A Bolt is one build pass over a piece of the work, ending in something that runs. This file says in which order the Bolts come, when each one is done, and what it proves. The answers behind it are Q1 to Q7 in `delivery-planning-questions.md`. The reasons are in `risk-and-sequencing-rationale.md`. What each unit owns is in `unit-of-work.md`, and the parts of the program named here are described in `components.md`.

## The Sequence

| Bolt | Unit | What can be shown afterwards | Needs | Needed for the release |
| --- | --- | --- | --- | --- |
| 1 | U1 `u1-first-answers` | One real command for each of the five answers | Nothing | Yes |
| 2 | U2 `u2-quote-check` | A run that finds every quote on its page, or lists what is wrong | Bolt 1 | Yes |
| 3 | U3 `u3-exact-answers` | Exact answers for variables and several things, as text and as JSON | Bolt 1 | Yes |
| 4 | U4 `u4-release-rules` | At least 25 rules, with all eleven tools covered | Bolt 3, and the first run of the quote check on GitHub | Yes |
| 5 | U5 `u5-release` | A release that a stranger can install and report on | Bolts 2, 3 and 4 | Yes |
| 6 | U6 `u6-more-rules` | The other collected commands, and a list of what is covered | Bolt 4 | No |

One unit is one Bolt (Q3), and they are built one after another (Q4). The order fits the graph in `unit-of-work-dependency.md`.

## How Every Bolt Runs

- Branches are short and start from `main`. Each pull request holds one logical change and is squash-merged.
- Tests come before code, with the expected answer taken from the quoted documentation or the requirement.
- Pushes, pull requests, settings on GitHub and releases wait for the maintainer's go.
- Merging to `main` publishes nothing. Only Bolt 5 leads to a release.

## Done, for Every Bolt

- Every criterion of its stories is met, as `unit-of-work-story-map.md` assigns them.
- The tests pass, with at least 80% of statements covered. `gofmt`, `go vet`, `golangci-lint`, `govulncheck` and `markdownlint-cli2` pass.
- The built program still gives the right answer and exit code for the commands of Bolt 1.
- The verification command has passed, and the maintainer has approved the result.

The verification command runs all tests and checks after each Bolt. There is no code yet, so it is chosen when Bolt 1 has some, and the maintainer approves it before it first runs (Q7). It has to run the tests, the coverage check, the linters, and the built program with one real command for each kind of answer.

## Bolt 1: First Answers

**This is the walking skeleton**, the smallest slice that works from end to end. It proves the whole path: reading a command, finding its rule, deciding the answer, printing it and setting the exit code. It uses CommandLine, CommandReader, RuleCatalogue, AnswerEngine and Presenter. Only QuoteChecker is not in it.

**Done when**, besides the list above:

- The built program gives the answers below, and the maintainer has approved the slice. No other unit starts before that.
- The checks for pull requests run on Linux and macOS.
- The setting that makes a failed check block a merge is written down. It is switched on after the maintainer's go.

**Demo:**

| Command | Answer | Exit code |
| --- | --- | --- |
| `gh repo archive octo/demo` | `YES` | 0 |
| `aws kms schedule-key-deletion` with a 7-day period | `UNTIL` | 0 |
| `aws s3 rm s3://my-bucket/report.csv` | `IF versioning was on for the bucket` | 3 |
| `aws sqs purge-queue` with a queue URL | `NO`, the documentation says so | 4 |
| `docker volume rm pgdata` | `NO`, no way back is mentioned | 4 |
| Any of these with an unknown option | `DON'T KNOW` | 5 |

**What it will tell us:** whether a command can be read safely from plain text, and whether the first line alone answers the question. It fails if any test with an unknown option or a variable gives a better answer than without it, or if the maintainer cannot tell from the first line what to do.

**Settled in its design:** whether `--ran=2h` is accepted, the first lines that no mockup shows, and how a rule covers both a KMS key ID and its ARN.

## Bolt 2: Quote Check

**Done when**, besides the list above:

- Its tests pass against a local test server, without a network.
- A run on the maintainer's machine has read the real pages of the five rules.
- A run on GitHub has read the same pages, after the maintainer's go. If the go is not there yet, Bolt 3 starts and this point stays open. Bolt 4 does not start before it is done (Q5).

**Demo:** a run that finds every quote, and one with a changed quote that fails and names it.

**What it will tell us:** which documentation sites answer GitHub's servers. It fails for a site that refuses GitHub but answers the maintainer's machine. Such a site then needs the way out in `external-dependency-map.md`.

The five rules reach only AWS, GitHub and Docker pages. So that the other sites are known too before Bolt 4, one page of each other site that `docs/sources.md` links to is also fetched once from GitHub. This is a trial, done once and outside the quote check itself. It adds no rule and changes nothing in contract C6.

## Bolt 3: Exact Answers

**Done when**, besides the list above:

- Every part of the rule form works and is shown with test rules, so later rules add data and no logic.
- The answers of Bolt 1 for one thing with a plain name are unchanged.
- The JSON matches C2 in `contract-summary.md`, and its exit codes are the same as for text.

**Demo:** a KMS key deletion with the period in `$DAYS` gives `UNTIL at least 7 days after you run it`. `docker volume rm pgdata cache` gives one answer for both volumes. Both are shown again with `--json`.

**What it will tell us:** whether exact answers are possible without ever promising too much, and whether one rule form can hold every kind of condition. It fails if a rule in Bolt 4 needs new logic.

## Bolt 4: Rules for the Release

**Done when**, besides the list above:

- Together with the five of Bolt 1, there are at least 25 rules that meet the checklist in `stories.md`, with at least one for each of the eleven tools.
- Every undo that is local and free was tried for real in a temporary folder or a throwaway resource.
- The quote check has found every quote.

**Order inside:** local commands and code hosting first, because their undo can be tried, then cloud, then cluster and infrastructure. It goes in as several pull requests, one for each command or for a few commands of the same tool. It can stop after any rule.

**Demo:** the number of rules, and one answer for each tool.

**What it will tell us:** whether enough commands can meet the bar. It fails if fewer than 25 rules pass, or one of the eleven tools has none. Then the maintainer decides between looking for more commands and changing FR7.3. The bar for a rule is not lowered.

## Bolt 5: Release

**Done when**, besides the list above:

- The README, the template for reports and the release workflow are on `main`.
- The workflow refuses a commit without a passing quote check on that commit in the last 24 hours.
- A draft has been built, and its program gave the right answer and exit code for one known command of each kind.
- After the maintainer's go, `v0.1.0` is published and installed once from GitHub Releases and once with `go install`.

**Demo:** installing the tool from nothing and asking about one command.

**What it will tell us:** whether a stranger can install and understand it. Whether anyone uses it shows only later: the 60 days of the stop rule in `requirements.md` start with this release.

## Bolt 6: More Rules

**Done when**, besides the list above:

- `railway volume delete` has a rule.
- Each other command in `docs/sources.md` has a rule, or a written reason why it cannot have one.
- One option lists every command with a rule. This is a Could and may be dropped.

**Demo:** the list, and the answer for `railway volume delete`.

**What it will tell us:** how much of the collected material can become rules. It goes into the next version. If reports about wrong rules come in after Bolt 5, they are fixed and released first.
