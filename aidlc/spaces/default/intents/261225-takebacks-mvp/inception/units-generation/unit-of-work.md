# Units of Work

Built on `components.md`, `decisions.md`, `requirements.md` and `stories.md`. Q1 to Q5 are the answers in `units-generation-questions.md`. Which unit needs which is in `unit-of-work-dependency.md`, and which story goes where is in `unit-of-work-story-map.md`.

The work is cut by what the tool can do afterwards (Q1). Each unit ends with something that can be shown with a built program.

## Overview

| Unit ID | Directory | What can be shown when it is done | Kind | Size | Needed for the release |
| --- | --- | --- | --- | --- | --- |
| U1 | `u1-first-answers` | One real command for each of the five answers, with the right exit code | service | L | Yes |
| U2 | `u2-quote-check` | A run that finds every quote on its page, or lists what is wrong | service | S | Yes |
| U3 | `u3-exact-answers` | Exact answers for variables, several things and harder conditions, as text and as JSON | service | L | Yes |
| U4 | `u4-release-rules` | At least 25 rules, with all eleven tools covered | library | XL | Yes |
| U5 | `u5-release` | A release that a stranger can install, understand and report on | packaging | M | Yes |
| U6 | `u6-more-rules` | The other collected commands, and a list of what is covered | library | L | No |

`service` here means a program that runs. Nothing is a server. Sizes compare the units with each other and are not a number of days.

## Deployment Model

There is one Go module in one repository, and one released program, `takebacks` (Q5). No unit is released on its own.

| Unit | Model |
| --- | --- |
| U1, U3 | Shared: both build the same `takebacks` program |
| U2 | Standalone: a second program in the same module, run only by GitHub Actions and the maintainer. It is never released (ADR-004) |
| U4, U6 | Embedded: the rules are compiled into `takebacks`, and the quote check reads the same ones |
| U5 | Standalone: files that build and describe the release |

## Which Component Is Touched by Which Unit

The six components are parts of the code, not units. "New" means the unit creates it, "more" means it adds to it.

| Component | U1 | U2 | U3 | U4 | U5 | U6 |
| --- | --- | --- | --- | --- | --- | --- |
| CommandLine | New | | More: `--json` | | | More: the list |
| CommandReader | New | | | | | |
| RuleCatalogue | New: form, completeness check, five rules | | More: the parts of the form that U1 does not use | More: rules | | More: rules |
| AnswerEngine | New | | More | | | |
| Presenter | New: text | | More: JSON, several results | | | More: the list |
| QuoteChecker | | New | | | | |

## U1 `u1-first-answers`

The thin slice from end to end. A command goes in, and a real answer comes out.

**Owns and delivers:**

- The five rules of US2.5, fully checked: `gh repo archive`, `aws kms schedule-key-deletion`, `aws s3 rm`, `aws sqs purge-queue` and `docker volume rm`. It also adds `gh repo archive` and `gh repo unarchive` to `docs/sources.md`.
- The parts of the rule form that these five need, and those that the criteria of U1 show with a test rule: an undo that was tried, with its date and tool version (AC2.4.3), and an option that selects the place but cannot be carried over (AC3.1.4). Also the check that a rule is complete, and one function that lists every quote in the catalogue with its page.
- Input as an argument or on standard input, `--ran`, `--help` and `--version`, and every message for wrong usage and internal failures.
- Reading the whole shell syntax of `components.md`, so also marking variables, wildcards and quoting, and naming what cannot be read. The test with random input belongs here.
- The text output for one result: the first line, all rows, the notice, the link for reports, 80 columns, and colour only in a terminal.
- Undo steps, checks and notes with plain names and place options filled in.
- Exit codes 0 to 5.
- The checks for pull requests, on Linux and macOS: tests, coverage, `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2` and the timing test. CI Pipeline later checks this file and adds what is missing.
- The setting on GitHub that requires these checks on `main`, so that a failed one blocks the merge (AC5.1.4). It is written down with the workflow, and switched on only after the maintainer's go.

**Boundary.** U1 gives an exact answer only for one thing with a plain name. These give `DON'T KNOW` with the part that caused it, until U3 makes them exact:

- a variable, wildcard, list or brace anywhere in the command
- more than one thing
- a name that cannot be pasted safely, such as `x;reboot`
- an option before the subcommand, such as `aws --region eu-west-1 s3 rm`

This is less than the tool will know later, but never a wrong promise.

**Constraints:**

- Item 6 of the checklist in `stories.md` asks for tests with variables for every rule. In U1 these tests expect `DON'T KNOW`, and so do the tests for the other cases listed under Boundary. U3 changes the expected answers of the cases in that list on purpose, and no others. Where the finished tool also says `DON'T KNOW`, as in AC2.2.3, they stay.
- KMS multi-Region keys can start their waiting period later (mockup finding R-04), and a key can be named by its ARN (design finding R-24). The KMS rule ships only when neither can make `NO` come too early or the time too long. If U1 cannot tell such a key apart, it says `DON'T KNOW`.
- The undo of the five rules is tried only where it is local and free. None of them is.
- U1 is done when the built program gives the right answer and exit code for each command in AC2.5.1 to AC2.5.5 and the maintainer has approved it. No other rule is written before that.

## U2 `u2-quote-check`

**Owns and delivers:**

- The program that fetches every page once, looks for every quote, reports found, missing or not read, and fails when anything is not found (ADR-004).
- Whether each page listed under "pages read" can still be reached (design finding R-23). A page that cannot is reported as not read.
- The GitHub Actions workflow that runs it once a week, by hand, or on a given commit. U5 uses the last one.

**Boundary.** It asks RuleCatalogue for the list of quotes and pages and knows nothing about answers. It changes no file, opens no issue, and is not part of `takebacks`.

**Constraints:**

- Its normal tests use a local test server, so they need no network. Only the scheduled run reads real pages.
- The backlog puts it early for a reason: it shows whether the documentation sites answer GitHub's servers. If one refuses, U4 needs another way to check the rules that use it. That is a reason for Delivery Planning, not a need of the code.
- The first run on GitHub needs a push, so it needs the maintainer's go.

## U3 `u3-exact-answers`

**Owns and delivers:**

- Exact answers for variables, wildcards and lists, with the shortest or worst case that is still certain.
- One result for each thing, their order, merging, and the output with a heading for each.
- All other kinds of condition and period in the rule form: someone else has to restore it, a process may end it early, a part is always lost, a shortest and longest period, a usual period that is only a default, a time that may be over.
- Options before the subcommand, and placeholders for names that cannot be pasted.
- `--json` with every fact, its format version, and exit codes that are the same as for text.

**Boundary.** After U3 every part of the rule form in `components.md` works and is shown with test rules, so U4 and U6 add data and no logic. U3 adds no shipped rule.

**Constraints:**

- Everything here lowers or keeps an answer only in AnswerEngine (ADR-003).
- The JSON follows the contract from Contract Design. It becomes a promise to scripts with the first release, not before.
- The five rules of U1 keep their answers for one thing with a plain name. Their tests stay as they are, apart from the cases listed under Boundary in U1.

## U4 `u4-release-rules`

**Owns and delivers:**

- The rules of US2.6 (cloud), US2.7 (cluster and infrastructure) and US2.8 (local and code hosting), until there are at least 25 with those of U1, and at least one for each of the eleven tools.
- For each rule: its quotes with pages and dates, its options, its tests for every answer, and a real try of the undo when it is local and free.
- The quotes that are still missing in `docs/sources.md`.

**Boundary.** One file per command (ADR-002) and its tests. A command whose quotes do not support a claim is left out and keeps giving `DON'T KNOW`.

**Constraints:**

- It is the largest unit, but it can stop after any rule. It goes in as several pull requests, one for each command or for a few commands of the same tool.
- If a rule needs a kind of fact that the form does not have, the form is changed in a pull request of its own, with a test rule first.
- An undo is tried only in a temporary folder or a throwaway resource.
- `git reset --hard` still needs a quote for the undo itself (mockup finding R-12).

## U5 `u5-release`

**Owns and delivers:**

- The README: how to install, one example of each answer, what is not covered, the notice, and how to report a wrong or missing rule.
- The template for reports, which asks for three things only.
- The release workflow: builds for Linux and macOS on amd64 and arm64, checksums, and a draft. It refuses a commit without a passing quote check on that commit in the last 24 hours.
- The test of the built program before publishing, with one known command for each kind of answer.
- The steps for publishing, for trying both ways to install, and for replacing a bad release.

**Boundary.** It changes no answer. Publishing itself, the tag and the settings on GitHub wait for the maintainer's go.

**Constraints:** every action pinned to a full commit hash, and only the permissions each workflow needs.

## U6 `u6-more-rules`

**Owns and delivers:**

- A rule for `railway volume delete` and for each command in `docs/sources.md` that U4 leaves without one, or a written reason why it cannot have one.
- An option that lists every command with a rule.

**Boundary.** It does not hold up the release. If the release comes first, U6 goes into the next version.

**Constraints:** the same as for U4. The list is a Could and may be dropped without touching the rules.

## Alternatives Rejected

| Alternative | Why not |
| --- | --- |
| One unit for each component | Nothing could be shown before the fourth unit, and the first one could not run at all |
| Nine or more units, with rules split by vendor | Each unit brings its own design papers and approvals. The rules of all vendors have the same form, so those papers would say the same thing |
| Everything of B-1 in the first unit | The first proof that the idea works would come after the hardest cases, not before them |

## Security

- U1 and U3 take text from anyone. They run nothing, open no connection and write no file, and tests check this (NFR2, NFR3).
- U1 and U3 print commands that a person pastes into a shell. Only plain names are filled in, and control characters are never printed.
- U2 is the only code that uses the network. It treats pages as plain text and is never released.
- U5 decides what people install. Checksums, pinned actions and small permissions protect that path.
