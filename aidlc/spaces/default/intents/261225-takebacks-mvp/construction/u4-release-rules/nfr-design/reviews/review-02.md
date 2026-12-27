## Review

**Verdict:** READY
**Reviewer:** aidlc-architecture-reviewer-agent
**Iteration:** 2
**Verdict Dictated:** no

### Findings

| ID | Severity | Location | Finding | Required action | Status |
|---|---|---|---|---|---|
| R-01 | Major | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/security-design.md > Tests Over All Rules, row "Commands that only read" | The test allows after a list entry "only placeholders, options that the entry allows", and refused words are forbidden. Approved commands of the rule sheets have other plain words and would fail: `git config --get gc.pruneExpire`, `git config --get gc.reflogExpireUnreachable`, `kubectl get pv`, `gh repo view <repository> --json isFork`, `gh repo view <repository> --json forkCount`, `aws dynamodb list-backups --backup-type SYSTEM` and `aws rds describe-db-snapshots --snapshot-type manual`. NFR2.10 asks only for the start and the refused words, so the design is stricter than the requirement and gives no list that lets these pass. Whoever writes the test has to loosen a safety test without guidance. | Say how these words are allowed. For example, a list entry is a whole prefix (`git config --get gc.pruneExpire`, `kubectl get pv`), and each entry names the options it allows together with their allowed values (`--json isFork`, `--json forkCount`, `--backup-type SYSTEM`, `--snapshot-type manual`). Check the list against every command row of the sheets and of the five rules of U1. | Resolved (reviewer) |
| R-02 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/security-design.md > Tests Over All Rules, row "Commands that do nothing" | The list of dry runs is `--dry-run`, `--dry-run=client` and `-n`. The dry run of `terraform state rm` is `-dry-run` with one dash (`facts-cloud-cluster.md` and the sheet, "Left out"). It is never typed, so the test cannot fail for that rule if `-dry-run` is later listed as harmless, and NFR5.9 is not met for it. The row also does not say where the word is added: after `--`, as in a good call of `rm`, `--help` is a path and the answer is `NO`. | Add `-dry-run` for `terraform`, and say that the word is added directly after the command name, before any `--`. | Resolved (reviewer) |
| R-03 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/security-design.md > Tests Over All Rules, row "Second names", and logical-components.md > Files of the Rules | A second name adds a claim with the quote for the name to each outcome, so its answer has one source more than the first name. "Both answers are compared after the name is put back" would fail for every second name. NFR6.9 excepts the quote, but the design does not say that the test takes it out. The form also has no claim kind for a name (`internal/rules/form.go`), and a claim without a kind is refused by `internal/rules/problems_outcome.go`. | Say that the test removes the source headed "the name of the command" (and only that one) before it compares, checks that it is there for the second name, and say which claim kind `names.go` gives it. | Unresolved |
| R-04 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/security-design.md > What Each Cloud Case Loses, row "`rds delete-db-instance`, kept backups only" | "The parameter and option groups it used" are listed as lost. The quote says only that retained automated backups "don't contain information about parameters or option groups". It does not say that the groups are deleted or lost; they are resources apart from the instance. The row claims more than its quote carries. | Word the loss as the quote does, for example "the record of which parameter and option groups it used", or drop it. | Resolved (reviewer) |
| R-05 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/traceability.json > coverage (NFR2.7, NFR2.9, NFR7.2, NFR1.8) | The targets name content that the files do not have. `security-design.md` says nothing about the tests with a real `sh` or about the check of the width, and `logical-components.md` says nothing about the check that counts cases. | Add one line for each to the design, saying that the existing test takes in the new rules, or point the targets to the design of the earlier unit that holds it. | Resolved (reviewer) |
| R-06 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/security-design.md > Trials | The script starts with `env -i` and "the three settings it needs", one of them a made-up name for `git`. With an empty environment and a new `HOME`, `git commit` also needs an address. The requirements ask for a name and an address at `example.com`, and the design says that it holds where the two differ. | Name the address at `example.com` too. | Resolved (reviewer) |
| R-07 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/construction/u4-release-rules/nfr-design/security-design.md > What New Rules Meet Without New Code, row "NFR2.7, NFR2.9" | The row says that every template of every rule goes through a real `sh`, that every `aws` command gets values with the four starts, and that a new rule needs no new test code. The code does not do this. Only `TestEveryTemplateWithEveryMixOfNames` reads the catalogue, and it starts no shell. The tests with a real `sh` and with the four starts in `internal/engine/paste_test.go` use lists written by hand (`gh`, `aws kms`, `aws s3`, demo rules). Their stand-ins are only `aws`, `gh`, `docker` and `demo`. `isCommandOrLink` in `internal/cli/run_test.go` knows the same four, so `checkCommands` passes over the command lines of `git`, `kubectl`, `helm`, `terraform`, `gcloud` and `az` without failing. Someone who follows the row adds nothing, and no test says so. The risk is limited, because the catalogue check allows only plain words and placeholders in a command, and the filling code is shared by all rules. | Say that these tests take their commands from hand lists. Name what U4 adds: a stand-in for each new tool, a placeholder call for each new template that has a placeholder (or a test that makes them from the good calls), values with the four starts for the new `aws` rules, and the new tool names in `isCommandOrLink`. | New |

> R-01 Reviewer note: The list now holds whole starts with what may follow each. Every check and note command in the four rule sheets fits an entry, and the commands of the five rules of U1 are taken as they are.

> R-02 Reviewer note: `-dry-run` is listed for `terraform`, and the added word goes directly after the command name, never after `--`.

> R-03 Reviewer note: The comparison now takes out the name claim and checks that it was there. The claim kind that `names.go` gives this claim is still not said in `security-design.md` or `logical-components.md`. It matters, because a condition or loss kind would change the answer, and a claim without a kind is refused.

> R-04 Reviewer note: The parameter and option groups are no longer listed as lost. A note says what the quote says.

> R-05 Reviewer note: The design now has a line for NFR2.7, NFR2.9, NFR1.8 and NFR7.2. What the line for NFR2.7 and NFR2.9 says about the existing tests is wrong, and is reported below.

> R-06 Reviewer note: The trials name a name and an address at `example.com` in the four variables.

### Validation Tool Results

| Tool | Result | Interpretation |
|---|---|---|
| `go test -count=1 ./...` | PASS, all packages with tests | The tree without the new rules is green. It says nothing about the designed tests, which do not exist yet. |
| Check by hand of the list of commands that only read against the check and note commands of `functional-spec.md` | All fit | R-01 is resolved. |

### Summary

No Critical or Major finding is open, and the list of commands that only read now fits the approved rule sheets. Two Minor points remain: the claim kind of the second name (R-03), and a row that says existing tests cover new rules for safe pasting and the `aws` value starts when they use hand lists.
