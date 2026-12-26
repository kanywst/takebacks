# Unit Test Instructions: `u1-first-answers`

## Setup

- Go 1.27.5, as `go.mod` names it. Nothing else has to be installed. The tests use only Go's standard library.
- The tests need no network, no account and no cloud. They need a POSIX `sh`, which Linux and macOS have.

## Running the Tests of This Unit

```bash
go test -count=1 ./cmd/takebacks ./internal/checks ./internal/cli ./internal/engine ./internal/plain ./internal/present ./internal/rules ./internal/safe ./internal/shell
```

This is the command for every Red and Green step. It works from Step 2 on, when the first small test is there. A single step runs one package of the list. The names of the packages are written out, so that later units do not get into it.

## Tests That Run Only When Asked

They need Linux, and the first one needs `strace`. Without the variable they are left out and say so.

```bash
TAKEBACKS_RUNNER_TESTS=1 go test -v -count=1 -p 1 -run '^(TestTouchesNothing|TestSpeedOfAnswers|TestSpeedOfLongText|TestTimeGrowsWithLength|TestSpeedOfManyRules)$' ./cmd/takebacks ./internal/engine ./internal/rules ./internal/shell
```

On another system they run in a throwaway Linux container with the same Go version. Times measured there are only a hint. The runner on GitHub decides.

## Random Input

Go takes one of these tests at a time:

```bash
go test -run '^$' -fuzz '^FuzzCommandText$' -fuzztime 15s ./internal/cli
go test -run '^$' -fuzz '^FuzzRefusedText$' -fuzztime 15s ./internal/cli
go test -run '^$' -fuzz '^FuzzRan$' -fuzztime 15s ./internal/cli
go test -run '^$' -fuzz '^FuzzArguments$' -fuzztime 15s ./internal/cli
```

An input that fails is kept under `internal/cli/testdata/fuzz/` and then runs with the normal tests on both systems.

## Coverage

At least 80% of all statements in the module (NFR9.1). Build and Test checks this on the full set of tests, with every package counted:

```bash
go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
```

The share is the last line of `go tool cover -func=coverage.out`. The file is not committed.

## Volume

Five to eight tests for each component, most of them tables with many cases. More where a requirement asks for it: every reason for a `DON'T KNOW`, every wrong usage and every rule has its own cases.

| Component | What its tests are about |
| --- | --- |
| Reader | Quoting, what a shell could change, what is refused, comparison with `sh` |
| Catalogue | Complete rules, the lists of quotes and pages, the five rules word for word |
| Engine | Matching, deciding, time, finished commands, nothing makes an answer better |
| Output | First lines, whole outputs, width, safe text, colour |
| Call | Arguments, standard input, `--ran`, messages, exit codes, crash |
| Built program | The demo table, streams, a closed pipe, endless input, 20 runs at once |
| Whole code | What it may use, which part uses which, the workflow file |

## Stand-Ins

| Instead of | The tests use |
| --- | --- |
| The clock and the time zone | Fixed values that are handed over |
| The terminal | A value that says whether there is one |
| Shipped rules, where none shows a case | Made-up rules such as `demo delete`, handed over as a catalogue of their own |
| `aws`, `gh` and `docker` | Small programs in a new folder that only print their arguments. The real tools are never started |
| A crash or an output that fails | A part that fails on purpose |

A stand-in never counts as "tried" in a rule.

## Test Data

- Expected answers, first lines and quotes are written into the tests by hand, from `functional-spec.md`, `mockups.md` and the vendor's pages. They are never copied from the output of the program.
- Names in the tests are made up, such as `octo/demo` and `my-bucket`. There are no real accounts, keys or addresses.
- Files are made only in temporary folders of the tests.
- Samples that break a rule on purpose are under `internal/checks/testdata/`. Go does not build that folder.
