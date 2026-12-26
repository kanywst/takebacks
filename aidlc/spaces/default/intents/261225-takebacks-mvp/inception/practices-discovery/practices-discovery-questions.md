# Practices Discovery Questions

## Q1. [Release engineer] How changes reach `main`

- A. By pull request, with the checks passing first, squash-merged into one commit. One pull request is one logical change, and each needs the maintainer's go
- B. By pushing straight to `main`, with the checks running afterwards
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. By pull request, with the checks passing first, squash-merged (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Release engineer] Build a thin end-to-end slice first?

A walking skeleton is a minimal version that runs the whole way through, built first to prove the pieces connect before the real features go in.

- A. Yes: item B-1, with real, fully checked rules for all five kinds of answer
- B. No
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Yes, with real, fully checked rules for all five kinds of answer (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Quality engineer] When tests are written

- A. Before the code. The expected answer comes from the quoted documentation, not from what the code happens to do
- B. After the code, layer by layer
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Before the code, with the expected answer taken from the quoted documentation (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Quality engineer] What the tests must cover

- A. At least 80% of statements, plus two required kinds of test: an unknown option or variable never improves an answer, and exit code 0 is given only for `YES` and `UNTIL`
- B. At least 80% of statements only
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. At least 80% of statements, plus the two required kinds of test (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Release engineer] Releases

- A. By version tag from `v0.1.0`, when there is something worth shipping, each with the maintainer's go. Every quote must pass the check first, and a page that could not be read counts as not checked. A bad release is replaced by a new version, not deleted. Binaries for Linux and macOS (amd64 and arm64), Windows later
- B. The same, but an unreadable page only gives a warning
- C. Automatically on every merge
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. By version tag from `v0.1.0`, each with the maintainer's go, after every quote has passed the check (**Mode:** chat; the proposal shown was accepted with "done")

## Q6. [Release engineer] When the scheduled quote check fails

- A. The run turns red and nothing else happens
- B. It opens an issue by itself
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The run turns red and nothing else happens (**Mode:** chat; the proposal shown was accepted with "done")

## Q7. [Developer] Code style

- A. `gofmt`, `go vet`, `golangci-lint` and `govulncheck` must pass before a merge. The standard library comes first, and another dependency needs a reason
- B. `gofmt` and `go vet` only
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. All four must pass before a merge, and the standard library comes first (**Mode:** chat; the proposal shown was accepted with "done")

## Q8. [Developer] Markdown checks

AI-DLC writes some files itself, such as `aidlc-state.md` and the audit log. They do not pass the check, and hand edits to them would not last.

- A. Check Markdown before a merge with settings kept in the repository, and leave out only the files AI-DLC writes
- B. Do not check Markdown in the repository
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Check Markdown before a merge, and leave out only the files AI-DLC writes (**Mode:** chat; the proposal shown was accepted with "done")

## Q9. [Security engineer] The AI-DLC record and the computer name

The audit log's file name contains the name of the computer. The repository is public.

- A. Leave the `audit/` folder out of git, and commit the rest of the record
- B. Commit nothing of the record
- C. Commit all of it, with the computer name
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Leave the `audit/` folder out of git, and commit the rest of the record (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- Changes reach `main` by pull request, after the checks pass, squash-merged. One pull request is one logical change, and each needs the maintainer's go.
- A thin end-to-end slice comes first, with real, fully checked rules for all five kinds of answer.
- Tests come before the code. Coverage is at least 80% of statements. Unknown options and variables never improve an answer, and exit code 0 is given only for `YES` and `UNTIL`.
- Releases go by tag from `v0.1.0`, each with the maintainer's go, and only after every quote has passed the check. An unreadable page counts as not checked. A bad release is replaced, not deleted. Binaries are for Linux and macOS first.
- A failed scheduled quote check only turns red.
- `gofmt`, `go vet`, `golangci-lint` and `govulncheck` must pass. The standard library comes first.
- Markdown is checked before a merge, except for the files AI-DLC writes.
- The `audit/` folder stays out of git. The rest of the record is committed.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
