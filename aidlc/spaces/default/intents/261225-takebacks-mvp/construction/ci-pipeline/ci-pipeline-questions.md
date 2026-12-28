# CI Pipeline Questions

No question was asked. Everything that this step has to know was decided and built earlier.

| Question | Answer | Decided in |
| --- | --- | --- |
| Which CI tool | GitHub Actions | `u1-first-answers`, `infrastructure-design/` |
| Which branches | Short branches from `main`, squash-merged by pull request | `team.md`, "Way of Working" |
| What has to pass before a merge | One job, `all-checks`, which needs every other job | `u1-first-answers`, `nfr-design/nfr-design-questions.md`, Q3 |
| Where built files are kept | GitHub Releases, and Go's module proxy for `go install`. No other store | `team.md`, "Deployment", and `u5-release`, `infrastructure-design/` |

## Based On

The `code-summary.md` of each Unit, `build-and-test-summary.md` and `test-results.md` (the step's input `build-test-results`).
