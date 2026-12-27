# Unit Test Instructions: `u3-exact-answers`

## Setup

- Go 1.27.5, as `go.mod` names it. Nothing else has to be installed. The tests use only Go's standard library.
- The tests need no network, no account and no cloud. They never start the command that is asked about.
- Some tests start `sh`, which Linux and macOS have.

## Running the Tests of This Unit

```bash
go test -count=1 ./cmd/quotecheck ./cmd/takebacks ./internal/checks ./internal/cli ./internal/demo ./internal/engine ./internal/present ./internal/present/presenttest ./internal/quotecheck/text ./internal/rules ./internal/safe
```

This is the command for every Red and Green step from Step 3 on. `internal/present/presenttest` gets a small first test in Step 2, so that the command works from the beginning. A single step runs one package of the list. After each Refactor step, `go test -count=1 ./...` runs all tests.

## Tests That Run Only When Asked

They need Linux. Without the variable they are left out and say so.

```bash
TAKEBACKS_RUNNER_TESTS=1 go test -v -count=1 -p 1 -run '^(TestSpeedOfAnswers|TestSpeedOfManyThings|TestSpeedOfLongRows|TestTimeGrowsWithThings|TestTouchesNothing)$' ./cmd/takebacks ./internal/cli
```

`TestTouchesNothing` also needs `strace`. On another system they run in a throwaway Linux container with the same Go version. Times measured there are only a hint. The runner on GitHub decides.

## Random Input

Go takes one of these tests at a time:

```bash
go test -run '^$' -fuzz '^FuzzNamesAndValues$' -fuzztime 15s -fuzzminimizetime 10x ./internal/cli
go test -run '^$' -fuzz '^FuzzCommandText$' -fuzztime 15s -fuzzminimizetime 10x ./internal/cli
```

An input that fails is kept under `internal/cli/testdata/fuzz/` and then runs with the normal tests on both systems.

## Coverage

At least 80% of all statements in the module (NFR9.1). Build and Test checks this on the full set of tests, with every package counted:

```bash
go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
```

The share is the last line of `go tool cover -func=coverage.out`. The file is not committed.

## Volume

Five to eight tests for each component, most of them tables with many cases.

| Component | What its tests are about |
| --- | --- |
| Rules | One broken rule for each constraint, the list of cases, the changed fields of the shipped rules |
| Engine, matching | Each kind of open word in each place, options before the subcommand, names that cannot be read to the end |
| Engine, deciding | Possible outcomes, limits at their ends, the test that nothing helps, real values |
| Engine, filling | Placeholders, groups, order, losses, notes, commands in a real `sh` |
| Text and JSON | Every new first line, headings, every field, the schema, the same facts in both |
| Call | `--json` in every place, exit codes and streams in both forms, a crash |
| Test rules | Each one is complete, and together they use every part of the form |
| Whole code | Who may use which package, the names in the workflow |

## Stand-Ins

| Instead of | The tests use |
| --- | --- |
| The time | A fixed one, 2026-12-26 05:10 +09:00 |
| The tools `aws`, `docker`, `gh` and `demo` | Small programs in a new folder, which write down what they were given |
| Rules for what no shipped rule shows | The rules of `internal/demo` |
| An engine or an output that fails | A function that the test hands in |

A stand-in never counts as "tried" for an undo step.

## Test Data

- Expected answers, texts and JSON fields are written into the tests by hand, from `functional-spec.md`, `rules.md` and C2 in `contract-summary.md`. They are never copied from the output of the program.
- The real values for open words are written by hand too. They do not come from the function that lists the cases.
- Files are made only in temporary folders of the tests.
- Samples that break a rule on purpose are under `internal/checks/testdata/`. Go does not build that folder.

## Runs Outside the Tests

Both use the network, both happen once at the end of the work, and neither is a test:

- The JSON of the tests is checked with Python's `jsonschema` 4.26.0 (Step 31).
- `quotecheck` looks up all quotes on the real pages (Step 32). When a page has changed, the maintainer is told, and nothing is changed to make it pass.
