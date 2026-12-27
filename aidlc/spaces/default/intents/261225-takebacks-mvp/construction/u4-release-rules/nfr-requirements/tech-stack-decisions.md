# Tech Stack Decisions: `u4-release-rules`

Built on `requirements.md`, `functional-spec.md`, `rules.md` and C5 in `contract-summary.md`. The decisions of the earlier units stay. There is no new library, service or workflow.

## Decisions

| # | Topic | Decision | Reason | Not chosen |
| --- | --- | --- | --- | --- |
| T15 | Form of the new rules | Go values, one file for each command, as the five rules of U1. Options that several rules of a tool share are written once, as in `aws.go` | The compiler and the completeness check find mistakes. A reviewer sees a rule in one place | YAML or JSON files: a reader for them, a second check of the form, and nothing gained while one person writes the rules |
| T16 | Second names | A function in Go that takes a rule and gives a copy with another name. The quote for the name is a claim of its own in each outcome, with the heading "the name of the command", as "the repository without a name" is in `gh repo archive` | The data cannot drift apart (BR19.2) | A field for more names in the form: it would change C5 for two commands |
| T17 | Trials | Small shell scripts, run by hand and not committed. The commands and the result stand in the pull request | They run three times in all, and a committed script that deletes things is a danger of its own | Trials in the checks: they need `terraform` there, and NFR2.1 keeps the tests from starting tools |
| T18 | Versions for the trials | The ones on the maintainer's computer on the day, today `git` 2.98.0 and `terraform` 1.17.3 | The rule names the version, so a reader knows what was tried | A range of versions: the documentation is the source, and the trial only confirms it |
| T19 | Reading `docs/sources.md` in a test | Plain text search, after putting all spaces and line breaks together | The quotes stand there letter for letter | A Markdown reader: a dependency for one test |

## When to Look Again

- If other people start to send rules, T15 is looked at again. A data file is easier to write for someone who does not know Go.
- If a new major version of `git` or `terraform` changes one of the tried commands, the trial is repeated.
