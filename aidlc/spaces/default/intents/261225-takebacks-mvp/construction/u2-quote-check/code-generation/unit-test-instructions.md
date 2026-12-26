# Unit Test Instructions: `u2-quote-check`

## Setup

- Go 1.27.5, as `go.mod` names it. Nothing else has to be installed. The tests use only Go's standard library.
- The tests need no network, no account and no cloud. All sites in them are on the same computer or in memory.

## Running the Tests of This Unit

```bash
go test -count=1 ./cmd/quotecheck ./internal/checks ./internal/quotecheck ./internal/quotecheck/fetch ./internal/quotecheck/text
```

This is the command for every Red and Green step. It works from Step 2 on, when the first small test is there. A single step runs one package of the list. The names of the packages are written out, so that other units do not get into it.

The tests of `takebacks` have to stay green too. After each Refactor step, `go test -count=1 ./...` runs all of them.

## Tests That Run Only When Asked

They need Linux. Without the variable they are left out and say so.

```bash
TAKEBACKS_RUNNER_TESTS=1 go test -v -count=1 -p 1 -run '^(TestSpeedOfLargePages|TestMemoryOfARun)$' ./cmd/quotecheck ./internal/quotecheck/text
```

On another system they run in a throwaway Linux container with the same Go version. Times measured there are only a hint. The runner on GitHub decides.

## Random Input

Go takes one of these tests at a time:

```bash
go test -run '^$' -fuzz '^FuzzPage$' -fuzztime 15s -fuzzminimizetime 10x ./internal/quotecheck/text
go test -run '^$' -fuzz '^FuzzSeen$' -fuzztime 15s -fuzzminimizetime 10x ./internal/quotecheck/text
go test -run '^$' -fuzz '^FuzzUnseen$' -fuzztime 15s -fuzzminimizetime 10x ./internal/quotecheck/text
```

An input that fails is kept under `internal/quotecheck/text/testdata/fuzz/` and then runs with the normal tests on both systems.

## Coverage

At least 80% of all statements in the module (NFR9.6). Build and Test checks this on the full set of tests, with every package counted:

```bash
go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
```

The share is the last line of `go tool cover -func=coverage.out`. The file is not committed.

## Volume

Five to eight tests for each component, most of them tables with many cases.

| Component | What its tests are about |
| --- | --- |
| Text | What a reader sees and does not see, references, the plain form, whole quotes |
| Fetch | Every problem, tries and waits, moves, headers, certificates, size |
| Check | Putting together, results, sites side by side, the 20 minutes, exit codes |
| Report | Every line, order, totals, text from outside |
| Start | The built program with an argument, a closed pipe, a full device, a crash |
| Whole code | What each package may use, the border to `takebacks`, both workflow files |

## Stand-Ins

| Instead of | The tests use |
| --- | --- |
| The documentation sites | Local sites with `net/http/httptest`. The tests hand in a way to connect that leads every known name to them, and fail for any other name |
| Certificates of the sites | Some made at the start of the tests by an issuer that only the tests know |
| Waiting | The clock of `testing/synctest`, with connections in memory (`net.Pipe`) |
| The shipped rules | Made-up quotes and pages, where a case needs them |
| A process that ends by itself | The test program, started once more with a variable that says which case to play |

## Test Data

- Expected texts and lines are written into the tests by hand, from `functional-spec.md` and `rules.md`. They are never copied from the output of the program.
- Pages in the tests are made up. No page of a vendor is kept in the repository, except the short quotes that the rules have.
- Files are made only in temporary folders of the tests.
- Samples that break a rule on purpose are under `internal/checks/testdata/`. Go does not build that folder.

## The One Run With the Network

At the end of Step 24, and never as a test:

```bash
go build -o "$(mktemp -d)/quotecheck" ./cmd/quotecheck
```

The built program is then started without arguments. It has to end with `quotes: 29 found, 0 missing, 0 not read; pages read: 2 there, 0 not read` and exit code 0. If a page has changed since 2026-12-27, the report says which one, and the maintainer is told. Nothing is changed to make it pass.
