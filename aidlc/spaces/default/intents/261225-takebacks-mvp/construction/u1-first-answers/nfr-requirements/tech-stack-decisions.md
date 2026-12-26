# Tech Stack Decisions: `u1-first-answers`

Built on `requirements.md`, `functional-spec.md`, `rules.md` and the contracts C1 and C7 in `contract-summary.md`. The language, the linters and the place of the checks were settled in the team's practices. The rest is settled here. Q1 to Q3 are the answers in `nfr-requirements-questions.md`.

## Decisions

| # | Topic | Decision | Reason | Not chosen |
| --- | --- | --- | --- | --- |
| T1 | Language | Go, at least version 1.27 (Q1) | One file to install, for four targets, without C code. One version to test. By default, a Go from 1.21 on fetches 1.27 by itself for `go install` | 1.26 as well: twice the checks for few people |
| T2 | Libraries in the program | Only Go's standard library | Nothing foreign to trust or to follow. NFR2.1 is easier to prove | A library for options: it would not read the unquoted command the way BR1.3 needs. `mvdan.cc/sh`: Q2 of the functional design |
| T3 | Rules | Data written in Go, compiled in | No file to find or to read at run time. A forgotten field is found by the tests | Files in YAML or JSON: they need a reader, and a mistake shows only when they are read |
| T4 | Terminal check | The kind of the output file, as the standard library shows it | No library needed | A terminal library: one more dependency for one question |
| T5 | Tests | Go's own test tools, with its own random input testing | Nothing to install. Inputs that failed are kept in the repository | A test library: shorter lines, but one more dependency |
| T6 | Proof that nothing is touched | The list of packages that Go prints and a check of our own code with Go's type checker, both on Linux and macOS, and `strace` on the Linux runner (Q3) | The first two cover what the program could do, the last one what it does | Only one of them |
| T7 | Checks | GitHub Actions on `ubuntu` and `macos` runners | The code is on GitHub, and both systems are there | None |
| T8 | Linters | `gofmt`, `go vet`, `golangci-lint`, `govulncheck` and `markdownlint-cli2`, each at a fixed version | Settled in the team's practices. A fixed version means that a check fails because of our change and not because of theirs | The newest version each time |

T5 and T6 need programs that are not part of takebacks. They run only in the checks and are never shipped.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR9.4 | No library sneaks in | The module lists no dependency for the program | A test on both systems |
| NFR9.5 | The code is clean | All linters of T8 pass without exceptions for single lines, unless the reason stands next to it | The checks of every pull request |

## Versions

Read on go.dev on 2026-12-27: the newest Go is 1.27.5, and 1.26.12 is the older one that is still kept up. The checks use one exact Go version, which stands in the module file and is raised by a pull request. Exact versions of the linters and the hashes of the GitHub Actions are looked up when the workflow is written, and are kept in the repository.

## When to Look Again

- A new Go version comes out twice a year. The smallest version is raised when the old one gets no more security fixes.
- A dependency is added only with a reason in the pull request and a licence that fits Apache-2.0.
