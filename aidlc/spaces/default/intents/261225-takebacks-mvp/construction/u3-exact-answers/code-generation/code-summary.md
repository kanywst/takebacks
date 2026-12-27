# Code Summary: U3 Exact Answers

All 33 steps of `code-generation-plan.md` are done. `takebacks` now answers commands with variables, wildcards and several things, knows the harder conditions and limits, and writes the same answer as JSON with `--json`.

## Files

| Place | What it holds |
| --- | --- |
| `internal/rules/` | The rest of the rule form and its checks, the list of cases of a rule, the changes to the five shipped rules, one new quote |
| `internal/engine/` | Open words, names, possible outcomes, limits, groups, placeholders. One file for each step |
| `internal/present/` | New first lines, headings, the JSON |
| `internal/present/presenttest/` | New, for tests: the check of the schema, and the check that text and JSON agree |
| `internal/safe/` | A second function, which hides signs in the finished JSON |
| `internal/cli/` | `--json` in the call, the help and the usage texts |
| `internal/demo/` | New, for tests: the made-up rules in two catalogues |
| `docs/answer.schema.json` | New: the schema of the JSON |
| `internal/checks/` | Changed: one list of allowed code for each package, who may use the packages for tests, a new sample |
| `cmd/takebacks/` | Tests only |
| `cmd/quotecheck/`, `internal/quotecheck/text/` | The points that the review of U2 left |
| `.github/workflows/checks.yml` | Changed: one random input test, three timing tests. No new job |

`go.mod`, `README.md`, `docs/brief.md`, `docs/sources.md` and the start of `takebacks` are unchanged.

## Test Coverage

| Check | Result |
| --- | --- |
| All tests on macOS (arm64), and all tests in a Linux container (arm64) | Pass |
| Statements covered in the whole module | 96.8%, the limit is 80% |
| `gofmt`, `go vet`, `golangci-lint` 2.16.0, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 | No findings |
| Builds of both programs for the four targets | Pass |
| `FuzzNamesAndValues` and `FuzzCommandText`, 15 seconds each | Pass, after one fix (see Decisions) |
| The five commands, as text and as JSON, limit 200 ms | 0.5 and 0.6 ms in the middle, in the container |
| About 16,000 names, limit 200 ms | 21 ms as text, 20 ms as JSON |
| Long rows and 100 cases, limit 150 ms | 15 to 33 ms |
| 16 times the text, limit 32 times the time | 8 to 19 times |
| The watched runs with `strace` 6.13 | Pass, eleven runs |
| `quotecheck` on the real pages | 30 quotes found, 2 pages there, exit code 0 |

**The schema with another program (T11).** Python's `jsonschema` 4.26.0, with the checks for dates, moments and links switched on, accepted all 283 JSON files that the tests make, and refused all nine objects that must not fit.

## Tests Before the Code

| Step | What the failed run said |
| --- | --- |
| 1 | `undefined: shippedCall`; `"a<iframe>no</iframe>b": got "a no b", want "ab"` |
| 3 | `casesRule().Questions undefined` |
| 7 | `m.things[0].parts undefined` |
| 10 | `--key-id "$KEY": got 0 "case-not-covered" ... want 3 "time-limit"` |
| 12 | `docker volume rm c a b: got "case-not-covered", losses []` |
| 14 | `demo delete week/a --place $X: got 3 "time-limit" ... another answer`. This was a real gap |
| 17 | `demo delete never/a unknown/b: got NO ... / want ... (never/a)` |
| 19 | `undefined: JSON` |
| 22 | `s.text undefined` |
| 25 | `["encoding/json" "encoding/json.Encoder.Encode" ...]` |
| 26 | `no test rule uses FilledFrom: Person` |
| 30 | `marked tests: the workflow names [...], the code has [... "TestSpeedOfManyThings" ...]` |

The tests of step 15 with a real `sh` were green at once, because step 13 had already built what they look at.

## Tests of U1 That Changed

Those that `reliability-requirements.md` names, each with its rule. One more, which it does not name: in `TestTheAnswerFollowsFromTheOutcome` the loss of a test rule is now "its history" and no longer "you can do without its history". BR15.1 adds these words itself, so the rule would have said them twice. The first line stays the same.

## Tests Not Executed

- The workflow on GitHub, because nothing is pushed yet. So no time was measured on GitHub's runner, and `strace` 6.19 was not used.
- Nothing ran on amd64. It was only built.

## Decisions

- **A variable without quotes as the value of an option can also name more things.** `demo delete week/a --place $X` is `DON'T KNOW`, because `$X` could hold `x never/a`. No shipped rule takes an option with a value and more things.
- **An open value whose known start fits no allowed value** gives `value-not-accepted`.
- **Two `NO` answers are not compared by their limits** in the test that nothing helps. BR15.5 takes the longest period there, so it can be longer without promising anything.
- **`gh repo archive "$REPO"`** stays `YES`, as approved. If `$REPO` holds `--yes`, the current repository is archived. It can still be brought back, but its name is then not in the variable. The placeholder `<repository>` makes the person look for the name.
- **A long open word in a note** is cut like a long name. Random input found a line of 4,396 columns.
- **`--json=x` and `--json` given twice** are wrong usage: `--json takes no value` and `--json is given twice`. No document had the words.
- **The part for an empty word** is an empty text in the JSON and not `null`.
- **The undo of the test rule `demo wipe`** got a place that only the person can fill, because no other test rule showed one.

## Deviations from the Plan

- Steps 7 to 18 are one commit, because matching, deciding and the text did not stay green apart. Step 25 went in with step 19 to 21.
- The comparison of text and JSON leaves out commands with bytes that are not UTF-8. The JSON has U+FFFD there and the text its own sign. The schema and the hidden signs are still checked.
- The number of cases of a rule counts one open part of a name, as the table in `scalability-design.md` does.

## For Later Work

- U4 and U6 add rules only as files. A new rule with several cases needs its real values in `real_values_test.go`, and the tests fail without them.
