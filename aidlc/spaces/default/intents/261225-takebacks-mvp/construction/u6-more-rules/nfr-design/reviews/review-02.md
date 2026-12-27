## Review

**Verdict:** READY
**Reviewer:** aidlc-architecture-reviewer-agent
**Date:** 2026-12-27T21:15:08Z
**Iteration:** 2
**Verdict Dictated:** no

### Findings

| ID | Severity | Location | Finding | Required action | Status |
|---|---|---|---|---|---|
| R-01 | Major | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > Tests, "Shown commands", and Lists by Hand That Grow, "Commands and hostile names in the same file" | NFR6.12 asks that each command of the new rules, with each combination of filled and open places, goes through a real `sh`. The design pastes "one command of each new rule that shows a name", and every combination for the undo of `git push` only. The existing paste tests run only the commands of the calls listed by hand, so other cases (`bq rm` of a table and of a dataset, `deregister-image` with its snapshots, `sql instances delete` with and without a backup) and the filled and open forms of `<table>@<time-before>` can ship without ever reaching a shell. The one test that makes every mix, `TestEveryTemplateWithEveryMixOfNames` in `internal/engine/paste_test.go`, does not paste them. It also fills each non-pattern place through `values[place.Source]`, so a first-word place (no source) always stays `<remote>` and a filled or hostile remote is never tried there. | State one test that pastes every template of the new rules with every mix of filled and open places into `sh`, for example by pasting what the every-mix test builds. Say that this test sets the first word for placeholders filled from it, and that the hostile names include a hostile remote. | Resolved (reviewer) |
| R-02 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > Signs That Are Not Covered (BR26.2) | Only the certain start of a name is searched, so a sign typed in plain sight after a variable passes: `git push -f origin "$B:main"` and `gcloud storage rm "gs://photos/$X*"` are not refused with `case-not-covered`. The answer stays true under the table "Names With Signs That Are Not Covered", and no undo step copies the name, but the design does not say that a visible sign can pass. The "hidden sign" test never has a sign after the variable. | Either search every plain piece of the word for the signs, or state this limit and add such a name to the hidden-sign test with its expected answer. | Resolved (reviewer) |
| R-03 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > Tests, "The place" | NFR2.12 asks for each option before, between and after the words. The design says "an option in each gap", which one option per gap would satisfy. | Say that every option of `git push`, the ones before the subcommand included, is tried in every position where it may stand. | Resolved (reviewer) |
| R-04 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > Tests | The earlier requirement that each new rule with a period is tested one second before, at and after its end (NFR5.10, also a team practice) is in no row of the design. No test over the catalogue does it for new rules, and most of the 11 rules have a period. "The way of U4 stays" only implies it. | Add a row: for each new rule with a period, hand-written answers just before, at and after the end with a fixed clock, both ends where the period is a range. | Resolved (reviewer) |
| R-05 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > The List (BR26.4) | The text is said to come from "the catalogue that the call has anyway". `readCall` has no catalogue: `internal/cli/run.go` asks `s.rules()` only when there is no fixed text. `run.go` has to change, or `--list` bypasses the catalogue that tests replace, and `logical-components.md` names only `arguments.go` and `messages.go`. | Say that `readCall` marks the request as a list and `run.go` builds the text from `s.rules()`, and add `run.go` to the component table. | Resolved (reviewer) |
| R-06 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > Lists by Hand That Grow | A blank line cuts the last row ("The rules that were tried") off the table, so it renders as plain text with pipes. The traceability for NFR9.16 rests on this row. | Remove the blank line. | Resolved (reviewer) |
| R-07 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u6-more-rules/nfr-design/security-design.md > Tests, "Shown commands" | `problemOfCommand` in `internal/cli/fuzz_test.go` also keeps a list of the rule words that may follow a placeholder (`restore`, `describe`, `reflog`, `show` and others). `git push` and `bq rm` take a place option before the subcommand, so an unfilled one gives `git -C <folder> ls-remote <remote>`, `git -C <folder> push ...` and `bq --location <location> cp ...`. The check refuses these as "a name follows a placeholder", because `ls-remote`, `push` and `cp` are not in the list. The row says that the check gets the three new forms "and nothing more". | Say that the list also gets `ls-remote`, `push` and `cp`, each as a word of a rule after a place option, and give the test of the check one command for them. | New |

> R-01 Reviewer note: The row "Every mix goes through a shell" pastes what the every-mix test builds into a real `sh`, sets the first word, and its hostile names reach the remote. The templates of the 11 new rules stay within 9 places by the option lists in the rule sheets and in the code (the most is 8, for `gcloud kms keys versions restore`), and the test asks for that.

> R-02 Reviewer note: The design now says that a sign after a variable in quotes is not looked for and why, and the hidden-sign test has `"$B:main"` and `"gs://photos/$X*"` with their expected answers.

> R-03 Reviewer note: The test of the place now has every option that the rule knows in every position where it may stand, those before the subcommand too.

> R-04 Reviewer note: The row "The end of a period" has one second before, at and after the end with a fixed clock, and both ends of a range.

> R-05 Reviewer note: `readCall` only notes the request, `internal/cli/run.go` builds the text from `s.rules()`, and the component table names `run.go`.

> R-06 Reviewer note: The blank line is gone, and the row "The rules that were tried" is part of the table.

### Summary

All six findings of the first review are closed, and no way was found for a part of the input to reach a shown command where it should not. One small gap is left in the check of shown commands, which a developer would meet as a failing test. No tests were run, because this review covers a design.
