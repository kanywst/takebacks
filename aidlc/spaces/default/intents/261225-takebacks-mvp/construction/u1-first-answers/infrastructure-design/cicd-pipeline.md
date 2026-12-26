# Pipeline: `u1-first-answers`

One workflow checks each change. It publishes nothing. Built on `security-design.md`, `reliability-design.md`, `performance-design.md`, `scalability-design.md`, `observability-design.md` and `logical-components.md`. Q1 to Q3 are the answers in `infrastructure-design-questions.md`.

## When It Runs

| Trigger | What runs | Why |
| --- | --- | --- |
| A pull request | All jobs, whatever was changed | GitHub would wait for ever for a required check that never starts (Q2) |
| A push to `main` | All jobs. None, when only files under `aidlc/` changed | A merge is checked once more. A push of the record needs no checks (Q2) |
| By hand | All jobs | To check a commit again, for example before a release |

A new push to a pull request stops the run of the older one: all runs of one pull request share a group, and GitHub cancels the older run in it. Every other run has a group of its own, named after the number of the run. So no run on `main` is stopped or replaced while it waits, and each merged commit gets its result.

## Jobs

```mermaid
flowchart LR
    P[Pull request] --> T[tests, Linux and macOS]
    P --> L[linters]
    P --> W[touches-nothing]
    P --> R[random-input]
    P --> S[timing]
    P --> B[build]
    T --> A[all-checks]
    L --> A
    W --> A
    R --> A
    S --> A
    B --> A
    A --> M[Merge allowed]
```

In words: six jobs start at the same time. The seventh waits for all of them, and the merge is allowed only when it passes.

| Job | Runner | What it does | Fails when | Limit |
| --- | --- | --- | --- | --- |
| `tests` | Both | All tests except the marked ones. On Linux it also measures the coverage | A test fails, or fewer than 80% of the statements are covered | 10 minutes |
| `linters` | Linux | `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2` | One of them reports something | 10 minutes |
| `touches-nothing` | Linux | Installs `strace` and runs the marked test that watches the built program | The program does something that is not allowed, or the test did not run | 10 minutes |
| `random-input` | Linux | Four random input tests, one after the other, 15 seconds each | A crash, an input that takes longer than 1 second, or an output that breaks a rule | 10 minutes |
| `timing` | Linux | The marked tests for NFR1.1 to NFR1.4, one after the other | A limit is missed, or a test did not run | 10 minutes |
| `build` | Linux | Builds linux and darwin, each for amd64 and arm64, without C code | One of the four does not build | 10 minutes |
| `all-checks` | Linux | Looks at the results of the six others. It always runs | One result is not `success`, or there is no result | 2 minutes |

The limits stop a job that hangs. They say nothing about how long a job should take.

## How the Marked Tests Cannot Be Left Out

The jobs `touches-nothing` and `timing` name their tests in one place and use this list twice, to run them and to look for them:

```bash
go test -v -count=1 -p 1 -run "^(${NAMES// /|})\$" ./... | tee result.txt
for name in $NAMES; do
  grep -q "^--- PASS: $name " result.txt || { echo "$name did not run"; exit 1; }
done
```

`-p 1` lets Go run the tests of one package after the other. Without it, timed tests from two packages would run beside each other. The marked tests also never ask to run in parallel inside a package.

The job `random-input` has a list with one line for each test: the package, then the name. Go takes only one package and one such test at a time:

```bash
while read -r package name; do
  go test -run '^$' -fuzz "^$name\$" -fuzztime 15s "$package" | tee result.txt
  grep -Eq '^fuzz: elapsed: .* execs: [1-9]' result.txt || { echo "$name did not run"; exit 1; }
done <<< "$FUZZ_TESTS"
```

| Test | Package | Random part in `security-requirements.md` |
| --- | --- | --- |
| `FuzzCommandText` | `./internal/cli` | Command text |
| `FuzzRefusedText` | `./internal/cli` | Refused text |
| `FuzzRan` | `./internal/cli` | `--ran` |
| `FuzzArguments` | `./internal/cli` | Arguments |

All four go through CommandLine, because they check the output and the exit code. When a name fits nothing in the package, Go only prints a warning and passes. The line with `execs` is there only when random input was really tried. Both snippets were tried on 2026-12-27 with small programs: a test that is there passes, and one that is missing or fails makes the step fail.

- All steps use `bash` by name. Only then does GitHub switch on `pipefail`, and without it a failed `go test` would be hidden by `tee`.
- An ordinary test compares these names, and those of the random input tests, with the marked tests in the code (`security-design.md`). For random input it compares the package too.
- A step that fails must fail its job. So `continue-on-error` appears nowhere, and only two conditions are allowed: the one that lets `all-checks` always run, and the one of the step that prints a failed random input. The test that reads the workflow file refuses anything else. This is one more row for its table in `security-design.md`. The job `tests` needs no condition for the coverage: its command measures it on both systems, and compares it with the limit only when the variable `RUNNER_OS`, which GitHub sets, says Linux.

## Fixed Versions

| Tool | Version | Named in |
| --- | --- | --- |
| Go | 1.27.5 | The line `toolchain go1.27.5` in `go.mod`, which `actions/setup-go` reads first |
| `actions/checkout` | v7.0.1, `3d3c42e5aac5ba805825da76410c181273ba90b1` | The workflow |
| `actions/setup-go` | v7.1.0, `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | The workflow |
| `actions/setup-node` | v7.2.0, `8fccf151e3ba8038c300f83b40c8fd1e94f9c5ce` | The workflow |
| `golangci/golangci-lint-action` | v10.0.0, `7ea8a6a1a5d2fe712d3dd4b2c555144a110eb5b6` | The workflow |
| `golangci-lint` | 2.16.0 | The workflow |
| `govulncheck` | 1.11.0 | The workflow |
| Node | 26.15.1 | The workflow |
| `markdownlint-cli2` | 0.25.0 | The workflow |
| `strace` | 6.19+ds-0ubuntu5 | The workflow |

Looked up on 2026-12-27. The version stands as a comment behind each hash.

- `go.mod` also has the line `go 1.27.0`. That is the smallest version for people who use `go install` (T1 in `tech-stack-decisions.md`), and it does not rise with the version of the checks. The test that reads `go.mod` looks for the exact version in the `toolchain` line. The variable `GOTOOLCHAIN` is not set in the workflow, because the action would then read the other line.
- `strace` comes from the main part of Ubuntu 26.04, for amd64 and arm64 in the same version.
- `markdownlint-cli2` is fixed, but the packages that it needs are not, because `npx` chooses them. The scripts that packages may run while they are installed are switched off. What is left can only make the check of the Markdown files wrong, because the job may only read and has no secrets.
- Versions are raised by hand, in a pull request: before each release, and when `govulncheck` or a change of the runner images asks for it (Q3).

## Security

| Point | Choice |
| --- | --- |
| Rights | `contents: read`, once at the top of the file. No job has rights of its own |
| Secrets | None |
| The token that `checkout` leaves behind | It is not kept (`persist-credentials: false`) |
| Pull requests from forks | They run under `pull_request`, with read-only rights. `pull_request_target` is not used |
| Text from a pull request, such as its title or branch name | It is never used in a command. The only value that a command gets from GitHub is the list of results, through an environment variable |
| Stored results | Switched off in the actions for Go, Node and `golangci-lint`, because they store by default |

## Release, Rollback and Promotion

| Point | Answer |
| --- | --- |
| Deployment strategy | None. Merging publishes nothing. U5 brings the release |
| Promotion between environments | None. There is one branch and no environment |
| Undoing a merged change | A new pull request that reverts it. It goes through the same checks |
| Undoing a change of the workflow | The same. If the workflow is so broken that nothing can pass, the maintainer uses the exception (Q1) and says why in the pull request |
| Undoing a ruleset | The maintainer switches it off in the settings. No file changes |

## The Same Checks on a Developer's Computer

`go test ./...` runs everything except the marked tests and needs only Go. The marked ones need the variable, and Linux with `strace`. The linters run with the versions of the table. The command that proves U1 as a whole is chosen when the code is there and goes to the maintainer for approval.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| One job for everything | Slower, and the timing would run beside other work |
| Naming each job in the ruleset | Each new job would need a change of the settings (Q3 of the NFR design) |
| Leaving out jobs in a pull request that changes only texts | GitHub counts a job that is left out as passed. That is the hole that `all-checks` closes |
| Storing results between runs | It saves seconds and adds a way for foreign results to get in |
