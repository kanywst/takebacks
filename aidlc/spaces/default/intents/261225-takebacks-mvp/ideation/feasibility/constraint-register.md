# Constraint Register

Sources: "Brief" is `docs/brief.md`, "Intent" is `intent-statement.md`, and Q1 to Q6 are the answers in `feasibility-questions.md`. Brief constraints not yet confirmed at an approval are marked "proposed".

## Technical

| ID | Constraint | Status | Source |
| --- | --- | --- | --- |
| C-01 | The tool never runs the command it is asked about, never calls a cloud and needs no credentials | Proposed | Brief |
| C-02 | An unknown command, an unknown option or a variable that could change the answer never gives a better answer than what is certain | Proposed | Brief |
| C-03 | Each rule has a source link, an exact quote and the date it was checked | Proposed | Brief |
| C-04 | When documentation describes a deletion and mentions no way back, the output says so and does not claim that the documentation says "no" | Proposed | Brief |
| C-05 | Written in Go and shipped as one binary | Confirmed | Q3 |
| C-06 | Each rule shows whether its undo was tried for real | Confirmed | Q2 |
| C-07 | A command whose rule is not fully checked is left out of the release | Confirmed | Intent |

## Organizational

| ID | Constraint | Status | Source |
| --- | --- | --- | --- |
| C-08 | No spending: free tools and hosting only | Confirmed | Q1 |
| C-09 | No deadline | Confirmed | Q1 |
| C-10 | One maintainer decides and does the work | Confirmed | Intent |
| C-11 | Tests, releases and the scheduled job run on GitHub Actions in the existing public repository | Confirmed | Q4 |
| C-12 | Install from GitHub Releases or `go install`. A Homebrew tap is not part of the first version | Confirmed | Q4 |

## Regulatory and Legal

| ID | Constraint | Status | Source |
| --- | --- | --- | --- |
| C-13 | The code is under the Apache-2.0 licence already in the repository | Confirmed | Q5 |
| C-14 | Quotes from vendor documentation stay short and link to their source | Confirmed | Q5 |
| C-15 | The tool carries a notice that its answer is information and not a guarantee | Confirmed | Q5 |
