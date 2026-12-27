# Unit Test Instructions: `u4-release-rules`

## Setup

- Go 1.27.5, as `go.mod` names it. Nothing else has to be installed. The tests use only Go's standard library.
- The tests need no network, no account and no cloud. They never start the command that is asked about.
- Some tests start `sh`, which Linux and macOS have.

## Running the Tests of This Unit

```bash
go test -count=1 ./cmd/takebacks ./internal/checks ./internal/cli ./internal/demo ./internal/engine ./internal/rules
```

This is the command for every Red and Green step. It runs on the code as it is today. A single step may run one package of the list. After each Refactor step, `go test -count=1 ./...` runs all tests.

## Tests That Run Only When Asked

This one needs Linux. Without the variable it is left out and says so.

```bash
TAKEBACKS_RUNNER_TESTS=1 go test -v -count=1 -p 1 -run '^TestSpeedOfAnswers$' ./cmd/takebacks
```

On another system it runs in a throwaway Linux container with the same Go version. Times measured there are only a hint. The runner on GitHub decides.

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
| Rules | The quotes, the pages read, the new check of the catalogue, second names, the number of rules, commands that only read, texts without a line to type, the collection in `docs/sources.md` |
| Engine | The two corrections, good calls and real values of each rule, the place in each command, opposite switches, commands that do nothing, commands in a real `sh` |
| Call | The whole expected answer for each case, at each end of a limit, the examples of the design, options for secrets, random names and values |
| Built program | The time of one command for each name |

## Stand-Ins

| Instead of | The tests use |
| --- | --- |
| The time | A fixed one, as in the tests of the earlier units |
| The eleven tools and `demo` | Small programs in a new folder, which write down what they were given |
| A tool whose whole command name is one word | A test rule in `internal/demo`, until the rule for `rm` is there |

A stand-in never counts as "tried" for an undo step.

## Test Data

- Expected answers are written into the tests by hand, from `rules.md`, the rule sheets in `functional-spec.md` and the table of losses in `security-design.md`. They are never copied from the output of the program.
- Quotes in `TestShippedQuotes` are copied from the files with the facts, not from the rules.
- Values that look like secrets are made up.
- Files are made only in temporary folders of the tests.

## Runs Outside the Tests

- The trials of three undos (Steps 10 and 14). They start `git` and `terraform` in a new temporary folder with an empty environment, as "Trials" in `security-design.md` says. They are run by hand and are no tests.
- `quotecheck` looks up all quotes on the real pages (Step 27). When a page has changed, the rule follows it or is left out, and the maintainer is told.
