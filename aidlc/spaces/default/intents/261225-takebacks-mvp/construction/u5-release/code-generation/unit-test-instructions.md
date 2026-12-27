# Unit Test Instructions: `u5-release`

## Setup

- Go 1.27.5, as `go.mod` names it. The tests use only Go's standard library.
- The tests of the shell steps need `bash` and `jq`. The runners on GitHub and macOS have both. When `jq` is missing, the tests fail and say so.
- The tests need no network and no account. The only `gh` that they can reach is a stand-in.

## Running the Tests of This Unit

```bash
go test -count=1 ./internal/checks ./internal/cli
```

This is the command for the Red and Green steps in Go. It runs on the code as it is today.

## The Scripts

They need the `tar` of Linux. The job `build` in `checks.yml` runs them for each pull request. On a Mac, the same is done in a throwaway container with the image `golang:1.27.5`. The build script takes the last commit, not the changed files.

## Coverage

At least 80% of all statements in the module (NFR9.1). Build and Test checks this on the full set of tests. This unit adds no code to the program, so its own tests have no share to reach.

## Volume

| Component | What its tests are about |
| --- | --- |
| Every workflow | Versions, rights, time limits, the three exceptions |
| The two new workflows | Their text, and broken samples |
| The shell steps | About 35 cases with the stand-in |
| The scripts | Same bytes twice, five answers, refusal of a wrong version and a wrong answer |
| README and form | Examples, one for each answer, the parts that have to be there, three fields |

## Stand-Ins

`internal/checks/testdata/gh/gh` stands in for GitHub's program. It answers from files that a test writes, and fails when it has no answer. So a test shows what the step does with an answer, and not that GitHub gives it.

## Test Data

Expected lines come from the requirements and the mockups, never from the output of the program. The examples of the README are compared with the program, and the answers in them with the stories.
