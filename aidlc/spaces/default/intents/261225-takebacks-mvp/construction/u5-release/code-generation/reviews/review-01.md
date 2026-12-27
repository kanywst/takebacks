## Review

**Verdict:** NOT-READY
**Reviewer:** aidlc-architecture-reviewer-agent
**Iteration:** 1
**Verdict Dictated:** no

### Findings

| ID | Severity | Location | Finding | Required action | Status |
|---|---|---|---|---|---|
| R-01 | Major | docs/releasing.md line 46, "The dates of the quotes" (with internal/rules/shipped.go lines 47 to 59) | The text says the dates of the quotes stand in the functions that begin with `on`, and that the days in `ReadOn` must stay. This is wrong for `onDecember27`: its date is in the helper `december27()`, and 15 `ReadOn` fields in 5 rule files call the same helper (`aws_logs_delete_log_group.go`, `docker_compose_down.go`, `docker_volume_rm.go`, `git_clean.go`, `kubectl_delete_namespace.go`). A maintainer who moves that date forward, and updates the tests as the step says, also moves every such `ReadOn` day. The release then says pages were read on a day when nobody read them (`pagesRead` in the JSON). | Give `onDecember27` and `ReadOn` separate dates in the code (for example a literal date in `onDecember27`, as `onDecember28` has), or say in step 2 exactly which lines change and that `december27()` is also the `ReadOn` day and must not be changed. | New |
| R-02 | Minor | README.md line 30, "The first release is not out yet", and docs/releasing.md step 2, point 3 | The guide keeps this sentence for trial releases, and the first release is `v0.1.0-rc.1`. Once that is published, both statements are false: the download works for `0.1.0-rc.1`, and `go install ...@latest` gives that published pre-release, not "a version that is not released". | Word the sentence so that it stays true while only trial releases exist, for example that there is no stable version yet and only trial versions can be installed. | New |
| R-03 | Minor | docs/releasing.md line 113, row "`publish.yml`, in `publish`, for another reason" | "If it is public, repeating works at any time" is wrong. GitHub allows a re-run only up to 30 days after the first run. After that, `after` and `installs` cannot be repeated, and a new start of `publish.yml` is refused because the tag exists. | Say that the failed jobs can be repeated for 30 days, and what to look at by hand after that (step 6). | New |
| R-04 | Minor | internal/checks/release_workflow_test.go line 657, case "a file with a path as its name" | The case passes also without the replacement of `/` that it is meant to test. Without it, the file lands in `rebuilt/more`, and `diff` still says "the draft has other files". A name such as `../rebuilt/a.tar.gz`, which overwrites the file that is compared against, is not tried. | Make the case fail without the replacement: check that nothing outside `drafted` was written, or use a changed archive plus an asset named `../rebuilt/a.tar.gz` that would make both sides equal. | New |
| R-05 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u5-release/code-generation/traceability.json, `upstream_ids` and `coverage` (and the table "Small Points From the Review" in code-generation-plan.md) | The plan says the six requirements missing from the pipeline trace are in this one. NFR9.19, one of the six, is not. NFR9.18 is also missing, although the NFR design of this Unit lists both. | Add NFR9.18 (tests in `internal/checks`) and NFR9.19 (`docs/releasing.md`). | New |
| R-06 | Minor | .github/scripts/build-release.sh lines 22 and 23 | If `go.mod` has no `toolchain` line (Go removes it when the `go` line names the same version), `GOTOOLCHAIN` is set to an empty value and the build uses whatever Go is there, without a word. The design says the version of that line is used exactly, and the check of the built program does not look at the Go version. | Stop the script with a message when no version is found, or take it from the `go` line in that case. | New |

### Validation Tool Results

| Tool | Result | Interpretation |
|---|---|---|
| `go test -count=1 ./internal/checks ./internal/cli` | Pass | The tests of the Unit pass. |
| `go test -count=1 -coverpkg=./... -cover ./...` | All packages pass | The total of 97.1% in the summary was not computed again, because that needs a profile file. |
| `gofmt -l .`, `go vet ./...`, `golangci-lint run ./...` | No findings | Agrees with the summary. |
| `shellcheck` on both scripts and the stand-in | No findings | Agrees with the summary. |
| `actionlint` | Only unknown runner labels `ubuntu-26.04` and `ubuntu-26.04-arm` | Agrees with the summary. |
| `govulncheck`, `markdownlint-cli2`, the runs in a Linux container | Not run | They need the network, an install or a container. The claims about them are not confirmed here. |

### Summary

No way was found for an unchecked or wrong file, tag or commit to become public through the two workflows as written, and no broken workflow text was found. The one open Major is in the steps by hand: following the date instruction for a release can publish "read on" days that are not true.
