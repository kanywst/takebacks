# Security Test Instructions

There is no server, no login and no stored data. What can go wrong is that the program touches something, shows a command that does harm when pasted, or repeats a secret.

## With the Normal Tests

`go test -count=1 ./...` covers these:

| Risk | Tests |
| --- | --- |
| The program could open a connection or start a program | `internal/checks/code_test.go`, which reads all code that is built in |
| A name in the input gets into a shown command as code | `internal/engine/paste_test.go`, with a real `sh` |
| Control characters reach the terminal | `internal/safe/safe_test.go`, `internal/present` |
| A secret is repeated | `internal/cli/all_rules_test.go`, `first_word_test.go`, `password_test.go` |
| A workflow gets more rights than it needs, or an action is not pinned | `internal/checks/*workflow_test.go` |

## Watching the System

On Linux with `strace`. The test records what the built program asks the system for, and fails for a connection, another program or a file opened for writing:

```bash
TAKEBACKS_RUNNER_TESTS=1 go test -v -count=1 -p 1 -run '^TestTouchesNothing$' ./cmd/takebacks
```

## Random Input

One at a time. `FuzzCommandText`, `FuzzNamesAndValues`, `FuzzRefusedText`, `FuzzRan` and `FuzzArguments` are in `./internal/cli`, and `FuzzPage`, `FuzzSeen` and `FuzzUnseen` in `./internal/quotecheck/text`:

```bash
go test -run '^$' -fuzz '^FuzzCommandText$' -fuzztime 15s -fuzzminimizetime 10x ./internal/cli
```

An input that fails is kept in `testdata/fuzz/` and then runs with the normal tests.

## Known Weaknesses and Personal Data

```bash
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
kwangmyong scan --history .
```

The second one runs before each push. `.claude/tools/aidlc-lib.ts` gives one warning about a placeholder, which is harmless.

## Based On

The `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of all six Units, each in `<unit>/code-generation/`.
