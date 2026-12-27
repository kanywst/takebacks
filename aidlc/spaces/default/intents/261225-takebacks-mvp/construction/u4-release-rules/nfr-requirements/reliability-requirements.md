# Reliability and Performance Requirements: `u4-release-rules`

Built on NFR1, NFR4 and NFR6 to NFR9 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C5 and C6 in `contract-summary.md`. The requirements of the earlier units stay in force.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR1.9 | Every rule answers fast enough | One good call for each command name in the catalogue, second names among them, 5 times each: at least 95 of 100 runs of the built program take 200 ms or less | The timing test of NFR1.1, on the Linux runner, in every pull request |
| NFR4.21 | `rm` is read in all its usual forms | `rm -rf build`, `rm -r -f build`, `rm -fr -- -x`, `sudo rm -rf build`, `rm build -rf`, `rm -rf "$DIR"`, `rm -rf $DIR`, `rm -rf *.log` and `rm -rf "$HOME"/*` give `NO` with exit code 4 | A test for each |
| NFR4.22 | The quote check still ends in time with all rules | A run over all rules takes less than 10 minutes, and no more than 13 sites are asked | The run of NFR5.11. Above one of the two, `scalability-requirements.md` of U2 is looked at again before the merge |
| NFR6.8 | The corrections change nothing else | Every test on `main` before the two corrections passes after them, unchanged. The one exception is a test that expects what BR19.8 or BR19.9 replaces. It is named in the pull request | The checks, and review of the pull request |
| NFR6.9 | A second name gives the same answer | For each second name, the answer is the same as for the first name, apart from the name as typed and the quote for it | A test over all second names, as text and as JSON |
| NFR7.5 | The new texts can be read | Every new note, loss and check question passes NFR7.2. None has a line that a person could type: the name of a tool is never followed by a subcommand that a rule or a command of the catalogue uses. A step may be named in words, such as "run no apply" | A check on every output, and a test over the texts of all rules |
| NFR8.5 | The answers do not depend on the system | All tests of this unit pass on Linux and macOS. The options of `rm` are those of both systems together | The checks of every pull request |
| NFR9.14 | The first release is complete | The catalogue has at least 25 rules, second names not counted, and at least one for each of the eleven tools of FR7.3 | A test with a list of the rules and, for each second name, the first name it belongs to, written by hand. A name that is in neither fails it. The two numbers are asked from the pull request on that reaches them |
| NFR9.15 | The collection for people has every quote | Every quote of every shipped rule stands in `docs/sources.md`, with its page in the same section. Line breaks and spaces do not count | A test that reads the file. It covers the five rules of U1 too. Some of their quotes are missing there today and are added with the test |
| NFR9.16 | "Tried" can be traced | Each rule that says so names a program with its version and a date. The pull request has the commands that were run, and what came back, without paths, names or addresses of the computer | A test for the first part, review for the second |
| NFR9.17 | Each pull request is complete alone | After each group of W13, all checks pass and at least 80% of all statements are covered | The checks of every pull request |

## Tests on `main` That Change

These change because rules are added, not because of the corrections:

| Test | Before | Now |
| --- | --- | --- |
| `TestShippedHasExactlyTheFiveCommands` | Five names | The names after each group, written by hand |
| `TestShippedQuotes`, `TestShippedPagesRead` | Those of five rules | Those of each new rule are added |
| The line ``rm -rf "$HOME"/*`` in `internal/cli/run_test.go` | `no rule for "rm"`, code 5 | `NO`, code 4 |

Any other test that has to change is a finding. It is named in the summary of the code with its reason.

## Which Undos Are Tried

| Rule | Tried | With |
| --- | --- | --- |
| `git reset --hard` | Yes, the steps as shown | `git` on macOS |
| `git branch -D` | Yes, the steps as shown | `git` on macOS |
| `terraform state rm` | Yes, the steps as shown | `terraform` on macOS, with local state |
| All other rules with an undo | No | They need an account, a cluster or a server |

Rules that answer `NO` show no undo, so there is nothing to try. The trials are not part of the normal tests, because the tests never start a tool (NFR2.1). They are repeated by hand when the steps in the rule change.

## Two First Lines Made Exact

The last review of the functional design found two examples that are not cut the way the program does it. A part of the input is shown with at most 40 columns. The answer and the exit code stay. These are the lines the tests expect:

| Command | First line |
| --- | --- |
| `aws ec2 terminate-instances --instance-ids i-1 i-2` | `DON'T KNOW "i-2" is not expected after "aws ec2 terminate-instances --instance-i..."` |
| `aws dynamodb delete-table --table-name arn:aws:dynamodb:eu-west-1:123456789012:table/orders` | `DON'T KNOW "arn:aws:dynamodb:eu-west-1:123456789012:..." is not the kind of name this command needs` |

## If a Rule Fails

| Failure | What happens |
| --- | --- |
| A quote is not found, or does not carry its claim | The claim is made smaller or the rule is left out (BR19.1). The rest of its group goes on |
| A trial brings back less than promised | The rule says what really came back, or it does not ship |
| Fewer than 25 rules or a tool without one | The release is not prepared. A command from "Left to U6" can take the place |

## Does Not Apply

Uptime, failover, backup, retry, load and data growth, for the reasons in U1. There is nothing to monitor beyond the scheduled quote check of U2.
