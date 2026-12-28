# Integration Test Instructions

The parts are tested together by the normal tests. There is no separate framework: Go's `testing` package, and the built program started by the tests.

## Run

```bash
go vet ./...
go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out | tail -n 1
```

The coverage has to be at least 80% of all statements. The file is not committed.

## Where the Units Meet

| Border | Tests |
| --- | --- |
| Text of a command, reader, rules, engine, output (U1, U3, U4, U6) | `./internal/cli`: whole answers as text and as JSON, for each rule and at each end of a time limit |
| Built program and the system | `./cmd/takebacks`: exit codes, streams, a closed pipe, endless input, 20 runs at once |
| Every shipped rule and the engine (U4, U6) | `./internal/engine`: unknown options, variables, opposite switches, placeholders in a real `sh` |
| Rules and the quote check (U2) | `./cmd/quotecheck`, `./internal/quotecheck`, with local sites |
| `takebacks` and `quotecheck` stay apart | `./internal/checks` |
| Workflows, scripts and README (U5) | `./internal/checks`, `./internal/cli` |
| JSON and its schema (C2) | `./internal/present`, `./internal/present/presenttest` |

## The Quote Check

It needs the network and is not a normal test. It asks 13 vendor sites for their pages:

```bash
go run ./cmd/quotecheck
```

It has to end with exit code 0 and `0 missing, 0 not read`. For a branch on GitHub: `gh workflow run quote-check.yml`, with the full commit hash.

## Test Data

Names, accounts and secrets are made up. Files are made only in temporary folders. The command that is asked about is never run. Small programs stand in for the vendors' tools, and such a stand-in never counts as "tried".

## Based On

The `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of all six Units, each in `<unit>/code-generation/`.
