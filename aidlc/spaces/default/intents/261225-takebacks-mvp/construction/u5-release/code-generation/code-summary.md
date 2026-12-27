# Code Summary: `u5-release`

All 14 steps of `code-generation-plan.md` are done. There are two workflows for a release, two scripts, a README with tested examples and a form for reports. Nothing was released, no tag was made and no setting on GitHub was changed. The program and its answers are the same as before.

## Files

| Place | What it holds |
| --- | --- |
| `.github/scripts/build-release.sh`, `.github/scripts/try-release.sh` | Build the four archives with the same bytes every time, and try a program with one command for each answer |
| `.github/workflows/release.yml`, `.github/workflows/publish.yml` | As in `cicd-pipeline.md`, with the settled points of the plan |
| `.github/workflows/checks.yml` | Changed: other workflows can call it, its group uses `github.run_id`, and `build` builds a release twice, compares and tries it |
| `internal/checks/release_workflow_test.go` | The text of both workflows, broken samples, and 61 cases for the shell steps |
| `internal/checks/release_script_test.go` | The trial script against programs that answer wrongly |
| `internal/checks/testdata/gh/gh` | The stand-in for GitHub's program |
| `internal/checks/workflow_test.go`, `internal/checks/quote_workflow_test.go` | Changed: four files in the folder, three exceptions with file and job, and two new rules |
| `README.md` | Rewritten and longer, as the plan says |
| `.github/ISSUE_TEMPLATE/rule.yml` | Three fields, only the link may be empty |
| `internal/cli/readme_test.go` | Examples, parts and list of commands of the README, and the form |
| `docs/releasing.md`, `docs/releases/v0.1.0-rc.1.md` | The steps by hand, and the notes for the trial release |

`internal/rules/shipped.go` has one changed line: the date of a quote no longer comes from the function that also gives the day on which a page was read. The output is the same. `go.mod`, `docs/brief.md`, `docs/sources.md` and the other code of `takebacks` are unchanged.

## Test Coverage

| Check | Result |
| --- | --- |
| All tests on macOS (arm64) | Pass |
| The tests of this unit in a Linux container (arm64) | Pass |
| Statements covered in the whole module | 97.1%, the limit is 80% |
| `gofmt`, `go vet`, `golangci-lint`, `govulncheck` 1.11.0, `markdownlint-cli2` 0.25.0 | No findings |
| `shellcheck` on both scripts and the stand-in | No findings |
| `actionlint` | No findings, except that it does not know `ubuntu-26.04` and `ubuntu-26.04-arm` |
| The new step of `checks.yml` in a Linux container (arm64) | The same bytes twice, all five answers, no tag in the repository it started from |
| The archive for `linux/amd64`, in an emulated container | Unpacked and tried: all five answers |
| The install commands of the README in a Linux container, with archives built there | `OK`. A changed archive gives `FAILED` and is not unpacked |
| The shell steps, broken on purpose in 9 ways | Each is found by the step tests alone |

## Tests Before the Code

Each Red step failed before its files existed:

| Step | What the failed run said |
| --- | --- |
| 2 | In the container: `.github/scripts/build-release.sh: No such file or directory`. In Go: `other triggers: "...workflow_dispatch:"` |
| 5 | `the folder has ["checks.yml" "quote-check.yml"], and there are rules for ["checks.yml" "publish.yml" "quote-check.yml" "release.yml"]` |
| 6 | All 61 cases: `open .../publish.yml` or `.../release.yml`: `no such file or directory` |
| 9 | `no example of YES no fixed end` and the same for the other four, `missing: the download`, `the list of commands is not the list of the rules` |
| 10 | Run together with step 9. Its own failing line was cut off in the output and is not kept |

## Tests Not Executed

- Neither new workflow has run on GitHub. What cannot be known before the first release: the real answers of GitHub to making and publishing a draft, the lock, and `go install` of a published version.
- The archives for macOS were built and not tried. `release.yml` tries them on GitHub's Macs before there is a draft.
- The form was compared with GitHub's description of the syntax. It has not been shown by GitHub yet.
- Bringing the dates of the quotes up to date, as `docs/releasing.md` describes it, has not been done yet. It comes with the first release.

## Decisions

- **Two new rules for every workflow:** no `${{ }}` inside a command, and a job that may write uses no action except the one that fetches files, no Go and none of our scripts.
- **More cases than planned:** 61 and not about 35. Added are answers on a second page, a file name with a path in it, a release with another number, and the step that makes the draft. Each case also counts the changes that were sent to GitHub.
- **Examples in the README are cut before the date of each quote**, so that new dates do not break them. `...` marks the cut.
- **The list of commands in the README** is compared with the rules of the program.
- **The README says that there is no finished version yet**, in words that stay true while only trial versions are out. `docs/releasing.md` says to take the paragraph out for `v0.1.0`.

## Deviations From the Plan

- `internal/checks/release_script_test.go` is an extra file. With it, a trial script that forgives a wrong answer is found by `go test` on both systems, and not only on Linux.

## Repairs After the First Review

| Finding | Repair |
| --- | --- |
| R-01: moving the dates of the quotes would also move the days on which pages were read | The two come from separate places in `internal/rules/shipped.go` now. `docs/releasing.md` names what to change and what to leave |
| R-02: a sentence in the README would be false after the first trial version | Reworded |
| R-03: a run can be repeated for 30 days only | `docs/releasing.md` says so, and what to do after that |
| R-04: a case passed also without the protection that it is about | The new case has an archive that would replace the rebuilt one. Without the protection, the step published it, and the test failed |
| R-05: two requirements were not in the trace table | Added |
| R-06: without a `toolchain` line, any Go could build the release | The script stops with a message |
