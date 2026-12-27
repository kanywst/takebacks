# Logical Components: `u4-release-rules`

Where the design applies. Built on `security-requirements.md`, `reliability-requirements.md`, `tech-stack-decisions.md`, `functional-spec.md`, and C4 to C6 in `contract-summary.md`.

## Components in the Program

No component is added, and the arrows between them stay.

| Component | Place in the code | What this unit adds |
| --- | --- | --- |
| RuleCatalogue | `internal/rules` | 27 rules and their second names, shared options for each tool, one more check of the catalogue (BR19.8) |
| AnswerEngine | `internal/engine` | The two corrections, in `match.go` and `open.go` |
| All others | | Nothing |

## Files of the Rules

| File | Has |
| --- | --- |
| One for each command, such as `git_branch.go` | The rule. `git stash drop` and `git stash clear` share one, because their data differs in three places only |
| `aws.go`, and new ones for `git`, `kubectl`, `gcloud` and `az` | The options that all rules of the tool share |
| `names.go` | The function that gives a rule a second name (T16) |
| `shipped.go` | The list |

A second name is made from the finished rule. The function changes the command name and adds the claim with the quote for the name to each outcome. Nothing else can differ. The heading of that claim is "the name of the command", so the answer shows the quote with its page, and the quote check reads it like any other.

The options shared by a tool keep one position each. The check of the catalogue already refuses two rules of a tool that disagree on an option.

## Components Around the Program

| Component | Place | What changes |
| --- | --- | --- |
| Test rules | `internal/demo` | One rule whose name is one word |
| Good calls, real values, tests over all rules | Test files of `engine` | Entries for each new rule, and the new tests of `security-design.md` |
| Expected answers | Test files of `cli` | New, one file for each group |
| Quotes, texts, number of rules, collection | Test files of `rules` | New entries and tests |
| Timing | `cmd/takebacks/speed_test.go` | One command for each name |
| Collection for people | `docs/sources.md` | The new quotes, and the corrections of BR19.7 |
| Quote check | `cmd/quotecheck` | Nothing. It reads the rules from the catalogue |

## Tests That Change

This adds to the table in `reliability-requirements.md`:

| Test | Before | Now |
| --- | --- | --- |
| `TestOnlyTheOptionsOfEveryAWSCommandStandAnywhere` | Only `aws` has options that stand anywhere, and no option stands only before the subcommand | A list by hand of both kinds for each tool: `git` and `terraform` have some before, `kubectl` has `-n` anywhere |

## What a Failure Reaches

| Where it fails | What happens | What it never does |
| --- | --- | --- |
| A rule differs from its sheet | The test with the expected answer fails, and names the row | Reach a person |
| A quote is not on its page | The quote check on the branch is red | Get merged |
| A page changes later | The scheduled quote check is red, and the rule is corrected first | Change an answer by itself |
| One new rule is wrong | Only its command gives a wrong answer. It is corrected in a new version | Touch other rules, except those that share its options |
| Shared options are wrong | All rules of that tool are touched. That is why the place test asks every rule | |
| One of the two corrections is wrong | The tests of U1 and U3 fail, because no answer of theirs may change | |

## Infrastructure

None, as in U1.
