# Code Generation Plan: `u6-more-rules`

## Summary

- Builds: rules for the 11 collected commands that have none yet (`git push --force`, three `aws ec2` commands, four `gcloud` commands, `bq rm`, `az ad app delete`, `railway volume delete`), and `takebacks --list`. After this takebacks answers for 43 commands of 13 tools
- Touches: `internal/rules` (one file for each command, and two new fields of the rule form), `internal/engine/match.go` and `fill.go`, `internal/cli` (`arguments.go`, `run.go`, `messages.go`), `internal/demo`, the tests of these packages and of `cmd/takebacks`, `docs/sources.md` and `README.md`
- Tests: written before each rule: the whole expected answer for each case, just before, at and after each time limit, every shown command pasted into a real `sh` with stand-ins, and one real trial of the undo of `git push --force` in a throwaway folder
- Adds: two fields of the rule form (`SignsNotCovered`, `FirstWord`) and one more source for a place in a command, all from BR26.2 and BR26.3
- Comes as: 5 pull requests, built here one after the other and pushed one at a time after the maintainer's go

Built on `functional-spec.md`, `rules.md`, `entities.md`, `contract-summary.md`, `security-design.md`, `unit-of-work.md` and `requirements.md`, and on the other files of this unit: `logical-components.md`, `cicd-pipeline.md`, `security-requirements.md`, `tech-stack-decisions.md` and `facts-more-rules.md`. Where two of them differ, the later one holds, and this plan is the last one.

## Where the Code Goes

| Path | What it holds |
| --- | --- |
| `internal/rules/git_push.go`, `aws_ec2_delete_volume.go`, `aws_ec2_delete_snapshot.go`, `aws_ec2_deregister_image.go`, `gcloud_iam_service_accounts_delete.go`, `gcloud_storage_rm.go`, `gcloud_kms_keys_versions_destroy.go`, `gcloud_sql_instances_delete.go`, `bq.go`, `az_ad_app_delete.go`, `railway.go` | One new rule each. `railway.go` also has the five second names |
| `internal/rules/form.go` | `ThingSource.SignsNotCovered` (text, BR26.2), `ThingSource.FirstWord` (name of a placeholder, BR26.3), and the value `FirstWord` of `FilledFrom` (BR26.3) |
| `internal/rules/problems.go`, `problems_command.go` | The checks of the new fields, as `security-design.md` lists them |
| `internal/rules/shipped.go` | The list of rules |
| `internal/engine/match.go`, `internal/engine/fill.go` | A name with a sign that is not covered, the first word as the place, and what may be copied from it |
| `internal/cli/arguments.go`, `run.go`, `messages.go` | `--list` and its lines in `--help` |
| `internal/demo/` | One test rule with signs and a first word |
| `internal/cli/release_*_test.go` | The expected answers, one file for each group |
| `docs/sources.md`, `README.md` | The new quotes, the new commands and `--list`. Nothing else in them changes, except what a page says differently now |

No dependency is added and no workflow changes. `docs/brief.md`, `docs/answer.schema.json` and `docs/releases` stay as they are.

## Small Points From the Reviews, Settled Here

| Point | What is built |
| --- | --- |
| The undo of `bq rm` for a table | `bq cp --no_clobber`, and the note as in `security-requirements.md` |
| What a restored dataset loses | The links from linked datasets too (`security-requirements.md`) |
| The older version in `gcloud storage rm` | Described in words, without `gcloud storage cp` |
| Subcommands after a place that is left open | `ls-remote`, `push` and `cp` join the list in `problemOfCommand` (`cicd-pipeline.md`). `show` is in it already |
| Undoing the last group by a revert | The commands stay in `docs/sources.md`, where they were before. The same pull request adds the reason why they have no rule |
| The form of nine quotes | As in `cicd-pipeline.md`. With these nine, all 244 quotes were found by the reader of the quote check on 2026-12-28 |
| `--list` in the random arguments | `FuzzArguments` allows exit code 0 for it as the only argument |

## Steps

The rule form is the data model, matching words is the data access, deciding is the business logic, the call is the endpoint. The rules are data, so most steps are one Red and one Green for a group. The frontend does not change, so it has no step.

In each Red step the tests are written first and run, and the output of the failed run is kept for `code-summary.md`. Expected answers come from `rules.md` and the rule sheets with their later changes, never from the program. After each group all checks of Step 21 but the timing run, so that each branch is complete alone.

### Preparation

- [x] **Step 1. Project structure and test runner.** Nothing new is needed. The command in `unit-test-instructions.md` runs on the unchanged code and passes. Stories: US2.9, US5.4.

### The List (Branch `feat/list-commands`)

- [x] **Step 2. Red.** The exact output against a list by hand, one name on each line, A to Z. `--list` with another argument, twice, and with `=`. No reading of standard input. A failed write. The help text. A good call for each name does not give `no-rule`. (BR26.4, NFR7.7, NFR9.20) Stories: US5.4 (AC5.4.1, AC5.4.2, AC5.4.3).
- [x] **Step 3. Green and Refactor.** `arguments.go`, `run.go`, `messages.go`, the README and the timing test. Stories: US5.4.

### The Two Additions and `git push` (Branch `feat/rule-git-push`)

- [x] **Step 4. Red: signs that are not covered.** The test rule in `internal/demo`, every sign in every position, a sign in a variable and after one, broken rules for the check of the catalogue. (BR26.2, NFR5.14) Stories: US2.9.
- [x] **Step 5. Green and Refactor.** `form.go`, `problems.go`, `match.go`. No earlier test changes. Stories: US2.9.
- [x] **Step 6. Red: a first word that says where.** No word, one, two and three, every option in every position, a variable, a remote with a password, a hostile remote, broken rules. Every mix of filled and open places goes through a real `sh`. (BR26.3, NFR2.12, NFR3.8, NFR6.12) Stories: US2.9.
- [x] **Step 7. Green and Refactor.** `form.go`, `problems_command.go`, `match.go`, `fill.go`. No earlier test changes but those that `security-requirements.md` names. Steps 4 to 7 are the first commit of this branch. Stories: US2.9.
- [x] **Step 8. Red.** Expected answers for `git push`: both outcomes, the examples of `functional-spec.md`, commands that do nothing, commands that only read, no step that forces. (BR30.1, NFR2.13, NFR5.15) Stories: US2.9 (AC2.9.2, AC2.9.3).
- [x] **Step 9. Green.** The rule, its good calls, real values, quotes and the README. Stories: US2.9 (AC2.9.2).
- [x] **Step 10. Trial.** The four parts under "The Trial of `git push`" in `security-design.md`, with the commands that the built program shows. Program, version and date go into the rule. (NFR9.16) Stories: US2.9.

### AWS Recycle Bin (Branch `feat/rules-recycle-bin`)

- [x] **Step 11. Red.** Expected answers for the three commands, with and without the snapshots of an image, `--dry-run`, and each end of the periods. (BR27.1 to BR27.3, NFR5.10) Stories: US2.9 (AC2.9.2).
- [x] **Step 12. Green and Refactor.** The three rules. Stories: US2.9 (AC2.9.2).

### Google Cloud (Branch `feat/rules-more-google-cloud`)

- [x] **Step 13. Red.** Expected answers for the four `gcloud` commands and `bq rm`, each case and each end of a period, names with signs, and the steps that can destroy. (BR28.1 to BR28.5, NFR5.10, NFR5.15) Stories: US2.9 (AC2.9.2).
- [x] **Step 14. Green and Refactor.** The five rules. Stories: US2.9 (AC2.9.2).

### Azure and Railway (Branch `feat/rules-azure-railway`)

- [x] **Step 15. Red.** Expected answers for `az ad app delete` and `railway volume delete` with its second names, `--2fa-code` with a made-up value, and the numbers: 43 rules and 52 names. (BR29.1, BR31.1, BR26.1, NFR3.9, NFR9.21) Stories: US2.9 (AC2.9.1, AC2.9.2).
- [x] **Step 16. Green and Refactor.** The two rules and the second names. Stories: US2.9 (AC2.9.1, AC2.9.2).

### What Holds for the Whole Program

- [x] **Step 17. The call.** The examples of `functional-spec.md`, all rows, through the built program with their exit codes. Stories: US2.9, US5.4.
- [x] **Step 18. Random input.** Each test of `internal/cli` runs for 15 seconds with the new commands. (NFR4.23) Stories: US2.9.
- [x] **Step 19. Time.** One command for each name and `--list`, tried once in a throwaway Linux container. (NFR1.10) Stories: US2.9, US5.4.
- [x] **Step 20. Every claim against its page.** A reader who did not write the rules opens every page and fills in the list of `security-design.md` for each rule, with the question what meets the condition and still cannot come back. (NFR5.8, NFR5.16) A doubt makes the claim smaller, or the rule is left out with its reason in `docs/sources.md`. Stories: US2.9 (AC2.9.2).
- [x] **Step 21. All checks here.** All tests here and in a throwaway Linux container (NFR8.8), coverage of at least 80%, `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2`, the builds for all four targets, and one real run of `quotecheck` over all rules with its time and number of sites (NFR4.24). A target that is missed is reported and never lowered. Stories: all of this unit.
- [x] **Step 22. Traceability.** Every criterion, quality requirement and business rule of this unit is matched with the file that meets it. Each earlier test that changed is named in `code-summary.md` (NFR6.11). Stories: all of this unit.

## Story Coverage

| Criterion | Steps |
| --- | --- |
| AC2.9.1 `railway volume delete` | 15, 16 |
| AC2.9.2 A rule, or a written reason, for each collected command | 8 to 16, 20 |
| AC2.9.3 A command without a rule | 2, 8 |
| AC5.4.1, AC5.4.2 The list | 2, 3 |
| AC5.4.3 No connection | 2, 21 |

## If Something Does Not Hold

A quote that is gone, a claim that no page carries, or a trial that brings back less than promised changes the rule or takes it out. It is told to the maintainer in the summary, with what the answer is now. The numbers of rules and names are then lower by it, and `docs/sources.md` says why.

## What Is Not in This Plan

- Pushing, the pull requests, the quote check on GitHub and the merges. They wait for the maintainer's go.
- The first release. It is ready since U5 and also waits for the maintainer's go. It does not need this unit.
- Trials that need an account.

## Testing Contract

```json
{
  "version": 1,
  "methodology": "tdd",
  "source": "team",
  "ordering": "For each rule or behaviour, write a failing test first, with the expected answer taken from the quoted documentation or the requirement, then write the code or rule that makes it pass.",
  "scope": "mvp",
  "test_strategy": "standard",
  "project_type": "greenfield",
  "applicable_notes": [
    {
      "layer": "org",
      "text": "We treat tests as a first-class deliverable in every Bolt. The specific\nmethodology (TDD, BDD, ATDD, or classic test-after) is affirmed at\npractices-discovery and recorded in `team.md` under this heading with explicit\n`Methodology` and `Ordering` fields; Code Generation resolves those fields\nindependently from coverage, tooling, and scope notes.\n\nWhen no posture has been affirmed, our default per scope is:\n- **Methodology**: test-after\n- **Ordering**: implement each applicable testable layer, then write and run\n  that layer's tests.\n- `mvp`, `enterprise`, `feature`, `infra` add an 80% line-coverage\n  floor and CI execution before merge.\n- `bugfix`, `security-patch` add a targeted regression for the specific\n  bug/vulnerability and require the existing suite to remain green.\n- `express` uses the Minimal strategy: requirement-driven unit tests (one per\n  requirement, with a happy-path floor per component); existing tests remain\n  green.\n- `poc`, `refactor`, `workshop`, `classic` add no extra new-test floor and require the\n  existing suite to remain green.\n\nThe active `Test Strategy` still applies in every scope and determines test\nvolume/types. Scope floors are additive; they never reduce or replace the\nselected strategy.\n\nBuild and Test verifies defined coverage floors and affirmed quality targets;\nthey may not be weakened to make a step pass.\n\nAffirm a stricter posture in `team.md` if the team commits to one."
    },
    {
      "layer": "team",
      "text": "- **Methodology**: tdd\n- **Ordering**: For each rule or behaviour, write a failing test first, with the expected answer taken from the quoted documentation or the requirement, then write the code or rule that makes it pass.\n- **Methodology evidence**: The maintainer chose tests before code. An expected answer that comes from the source cannot simply repeat what the code does.\n- Coverage is at least 80% of statements, which is what Go measures.\n- An unknown option or variable never improves an answer. Every rule is tested for this.\n- Exit code 0 is given only for `YES` and `UNTIL`. Tests check that every other answer, wrong usage, unreadable input and an internal failure give another code.\n- Every rule has a test for each answer it can give. Time limits are tested just before, at and just after the end, with a fixed clock.\n- A rule with no source link, exact quote or check date fails the tests.\n- The normal tests need no network, credentials or cloud, and check that the tool never runs the command it is given. The quote check, which fetches the documentation pages, is separate and scheduled.\n- An undo is tried only in a temporary folder or a throwaway resource, never on real data. A test with a stand-in does not count as \"tried\"."
    }
  ],
  "obligations": {
    "strategy": "standard",
    "strategy_volume": [
      "Five to eight tests per component.",
      "Unit tests plus integration tests for key boundaries.",
      "Add E2E, performance, or security tests when requirements demand them."
    ],
    "scope_floor": [
      "Meet an 80% line-coverage floor.",
      "Run the selected tests in CI before merge."
    ],
    "combination_rule": "Apply every selected-strategy obligation and every scope-floor obligation; neither replaces the other, and a targeted scope regression may add the narrowest necessary test type beyond the strategy default."
  },
  "plan_profile": {
    "methodology": "tdd",
    "runner_step": "Bootstrap the minimal test runner/configuration and record the exact unit-scoped command.",
    "runner_ready_before_first_test": true,
    "testable_layers": [
      "Data model / database behavior",
      "Repository / data access",
      "Business logic",
      "API / endpoint",
      "Frontend behavior"
    ],
    "steps": [
      "Project structure and production configuration skeleton.",
      "Bootstrap the minimal test runner/configuration and record the exact unit-scoped command.",
      "Data model / database behavior - Red: write the failing tests and record the failing command output.",
      "Data model / database behavior - Green: implement only enough behavior to pass.",
      "Data model / database behavior - Refactor: improve the implementation while tests stay green.",
      "Repository / data access - Red: write the failing tests and record the failing command output.",
      "Repository / data access - Green: implement only enough behavior to pass.",
      "Repository / data access - Refactor: improve the implementation while tests stay green.",
      "Business logic - Red: write the failing tests and record the failing command output.",
      "Business logic - Green: implement only enough behavior to pass.",
      "Business logic - Refactor: improve the implementation while tests stay green.",
      "API / endpoint - Red: write the failing tests and record the failing command output.",
      "API / endpoint - Green: implement only enough behavior to pass.",
      "API / endpoint - Refactor: improve the implementation while tests stay green.",
      "Frontend behavior - Red: write the failing tests and record the failing command output.",
      "Frontend behavior - Green: implement only enough behavior to pass.",
      "Frontend behavior - Refactor: improve the implementation while tests stay green.",
      "Environment/build configuration.",
      "Documentation and traceability."
    ]
  },
  "input_sha256": "sha256:2a88519890f482174be50517ae74bad6f88b915aac8fe8798cf419f9cb30d552",
  "contract_sha256": "sha256:7ec4cf41cf5b9c487c275977ca741828b3298fbf5c225f095d73438e3bddb593"
}
```
