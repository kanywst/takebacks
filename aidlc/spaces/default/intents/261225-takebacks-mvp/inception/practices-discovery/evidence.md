# Evidence

The lead worked alone, because collaborators are switched off for this scope. The project is greenfield, so there are no reverse-engineering artifacts.

## What Was Inspected

| Source | What it shows |
| --- | --- |
| `git log` at commit `8b82862` | Three commits by one author, all straight on `main`, all in English and conventional-commit style |
| Repository files | No Go code, no `go.mod`, no GitHub Actions workflows and no lint settings. `README.md` says there is nothing to install yet |
| `.gitattributes`, `.gitignore` | Only the parts AI-DLC manages. The `audit/` folder is not ignored yet |
| The record folder | Among the files git does not ignore, the computer's name appears only in the name of the audit file |
| GitHub settings, as given in the task brief | Public repository, default branch `main`, no rulesets. Squash and merge commits are both allowed. Not checked again here |
| Local tools | Go 1.27.5 and `golangci-lint` are installed |
| `aidlc/spaces/default/memory/org.md` | Framework defaults for the five areas |
| `aidlc/spaces/default/memory/team.md`, `project.md` | No affirmed content |
| `docs/brief.md` | The five answers and the rule that nothing unknown makes an answer better |
| `scope-document.md`, `intent-backlog.md` | B-1 is the thin version from end to end. The release needs at least 25 fully checked rules |
| `constraint-register.md` | C-01 the tool never runs the command, C-02 unknown parts never improve an answer, C-03 sources for each rule, C-05 Go and one binary, C-06 show whether an undo was tried, C-08 no spending, C-10 one maintainer, C-11 GitHub Actions, C-12 ways to install, C-13 Apache-2.0 |
| `wireframes.md` | Exit code 0 only for `YES` and `UNTIL`, 1 for an internal failure, 2 for wrong usage, and one code above 2 for each other answer |

Two facts about Go were checked in its own documentation. `go test -cover` reports the share of statements. A published module version cannot be changed, even by deleting its tag, and `retract` in `go.mod` warns people away from it.

## Interview Decisions

The maintainer accepted all nine proposals and confirmed the summary. The answers are in `practices-discovery-questions.md`.

| Question | Decision | Compared with the framework default |
| --- | --- | --- |
| Q1 Changes to `main` | Pull request, checks first, squash merge, one logical change each, with the maintainer's go | The same, plus one logical change each and the go |
| Q2 Thin slice first | Yes, with real, fully checked rules for all five kinds of answer | The same |
| Q3 When tests are written | Before the code, with the expected answer from the quoted documentation | Different. The default is after the code |
| Q4 What tests cover | At least 80% of statements, plus two required kinds of test: unknown parts never improve an answer, and exit code 0 only for `YES` and `UNTIL` | Statements and not lines, because Go measures statements. The two kinds of test are extra |
| Q5 Releases | By tag from `v0.1.0`, each with the maintainer's go, after every quote has passed the check. Linux and macOS first | Different. There is no server, so there is no staging |
| Q6 Failed scheduled quote check | The run turns red and nothing else happens | No default |
| Q7 Code style | `gofmt`, `go vet`, `golangci-lint` and `govulncheck` must pass. Standard library first | The default leaves the tools to the project |
| Q8 Markdown | Checked before a merge with settings in the repository, except the files AI-DLC writes | No default |
| Q9 AI-DLC record | `audit/` stays out of git, and the rest is committed | Different. The default commits the audit folder too |

## Rules the Maintainer Stated

The six rules in `discovered-rules.md` come from the maintainer's standing instructions. Q8 added the exception for generated Markdown files. The rule about AI credit names commits, pull requests, issues and comments, so that files describing AI-DLC, which this repository uses openly, are not forbidden.

## Lead's Additions

Nobody asked the maintainer about these details. They are in `team-practices.md` because they follow from an accepted answer or a constraint. The maintainer can object to any of them.

| Area | Addition | Follows from |
| --- | --- | --- |
| Way of working | Branches are short-lived, with no `develop` or release branch | Q1, framework default |
| Way of working | No second reviewer is needed | C-10 |
| Thin slice | It is done when the built binary is right for one real command of each kind and the maintainer has approved it | Q2, framework default |
| Testing | Every rule has a test for each answer it can give | Q3 |
| Testing | Time limits are tested around their end, with a fixed clock | Q3 |
| Testing | Unreadable input never gives exit code 0 | Q4 |
| Testing | A rule with no source link, quote or check date fails the tests | C-03 |
| Testing | Normal tests need no network, credentials or cloud, and check that the command is never run | C-01, C-08 |
| Testing | An undo is tried only on throwaway things, and a stand-in does not count as "tried" | C-06, C-08 |
| Release | Semantic versioning | Q5 |
| Release | A draft with checksums, a check of the built binary before publishing, and one try of both ways to install after it | Q5, C-12 |
| Release | A bad release is marked and retracted in `go.mod`, and its tag is never used again | Q5 |
| Release | A rule that promises too much is fixed before any other work | C-02 |
| Code style | A new dependency needs a licence that fits Apache-2.0 | Q7, C-13 |
| Code style | Go naming, English in code and output, and errors that are never ignored | Q7, framework construction rules |
| Code style | Actions are pinned to a commit hash and get only the permissions they need | C-11 |

## Settled Since the Draft

- The computer's name in the record: `audit/` stays out of git (Q9).
- Markdown in generated files: they are left out of the check (Q8).
- Markdown settings: they will be kept in the repository (Q8).

## Unresolved

1. **`audit/` is not ignored yet.** The decision is made, but `.gitignore` has no line for it. The line has to be added before the record is committed.
2. **Example of `YES`.** The thin slice needs a real command for each of the five answers, and `wireframes.md` says no clear `YES` example has been found. It proposes `gh repo archive`, which is not in the sources yet. Requirements has to settle it.
3. **Quote check from GitHub.** It is not known whether every documentation site answers GitHub's servers. A site that refuses would block every release, because an unreadable page counts as not checked. B-2 finds out, and another way to check that site may be needed.
4. **Checks do not exist yet.** There are no workflows, no lint settings and no ruleset on `main`, so nothing enforces these practices today.
