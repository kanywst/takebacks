# Code Generation Plan: `u4-release-rules`

## Summary

- Builds: 27 new rules, so that takebacks answers for 32 commands of 11 tools, and two small corrections of the program (`rm -rf build`, and a variable in a quoted option)
- Touches: `internal/rules` (one file for each command), `internal/engine/match.go`, `internal/engine/open.go`, `internal/demo`, the tests of `internal/engine`, `internal/cli` and `cmd/takebacks`, and `docs/sources.md`
- Tests: written before each rule: the whole expected answer for each of about 45 cases, about 12 new tests over all rules, and real trials of 3 undos in throwaway folders
- Comes as: 6 pull requests, built here one after the other and pushed one at a time after the maintainer's go

Built on `functional-spec.md`, `rules.md`, `entities.md`, `contract-summary.md`, `security-design.md`, `unit-of-work.md` and `requirements.md`, and on the other files of this unit: `logical-components.md`, `cicd-pipeline.md`, `security-requirements.md`, `reliability-requirements.md`, `tech-stack-decisions.md` and the three files with the facts. Where two of them differ, the later one holds, and this plan is the last one.

## Where the Code Goes

| Path | What it holds |
| --- | --- |
| `internal/rules/<tool>_<command>.go` | One new rule each. `git stash drop` and `git stash clear` share a file |
| `internal/rules/git.go`, `kubectl.go`, `gcloud.go`, `az.go` | The options that the rules of a tool share |
| `internal/rules/names.go` | The function that gives a rule a second name |
| `internal/rules/shipped.go` | The list of rules |
| `internal/rules/problems.go` | One more check: a tool with a rule of one word has no other rule, and that rule has no option that stands only before the subcommand |
| `internal/engine/match.go`, `internal/engine/open.go` | The two corrections |
| `internal/demo/` | One test rule whose name is one word |
| `internal/cli/release_*_test.go` | The expected answers, one file for each group |
| `docs/sources.md` | The new quotes and the corrections (BR19.7). It is the maintainer's file, and this unit is asked to extend it. Nothing in it is removed except what a page says differently now |

No field of the rule form changes, no dependency is added, and no workflow changes. `README.md`, `docs/brief.md` and `docs/answer.schema.json` stay as they are.

## Small Points From the Reviews, Settled Here

| Point | What is built |
| --- | --- |
| Random names for rules with one case | `openCommands` gets a command for every new rule that shows a command with a name or a value from the input, not only for rules with several cases. The test that asks for every command name in `shippedCommands` also asks this |
| Two first lines that are cut at 40 columns | As in "Two First Lines Made Exact" of `reliability-requirements.md` |
| Losses of the cloud rules | The table in `security-design.md` |
| Two opposite switches | "Two Opposite Switches" in `security-design.md`, which replaces the pass condition of NFR5.12 |
| Quotes read on another day | `onDecember27` stays for quotes read on that day. A quote that is read anew while building gets the day it was read |

## Steps

The rule form is the data model, matching words is the data access, deciding is the business logic, the call is the endpoint. The rules are data, so most steps are one Red and one Green for a group. The frontend does not change, so it has no step.

In each Red step the tests are written first and run, and the output of the failed run is kept for `code-summary.md`. Expected answers come from `rules.md`, the rule sheets and the table of losses, never from the program. After each group all checks of Step 27 but the timing run, so that each branch is complete alone.

### Preparation

- [ ] **Step 1. Project structure and test runner.** Nothing new is needed. The command in `unit-test-instructions.md` runs on the unchanged code and passes. Stories: US2.6, US2.7, US2.8.

### Corrections (Two Branches)

- [ ] **Step 2. Red: a command of one word.** The test rule in `internal/demo`. Options right after the tool, joined letters, `--`, a variable, `sudo`. Two broken catalogues for the new check. (BR19.8) Stories: US2.8 (AC2.8.5).
- [ ] **Step 3. Green and Refactor.** `match.go` and `problems.go`. No earlier test changes. Stories: US2.8.
- [ ] **Step 4. Red: a variable in a quoted option.** The four forms for each of the three kinds of value, as text and as JSON. (BR19.9) Stories: US2.6.
- [ ] **Step 5. Green and Refactor.** `open.go`. Any earlier test that expects the whole word is named in the summary. Stories: US2.6.

### Tests Over All Rules

- [ ] **Step 6. Red.** Each new test of `security-design.md` with the wrong rule or command that it has to refuse: commands that only read, the place stays, opposite switches, commands that do nothing, second names, no line to type in a text, secrets, the collection of quotes, the list of what was tried, and the guards for the lists of tools and commands. (NFR2.10, NFR2.11, NFR3.6, NFR5.9, NFR5.12, NFR6.9, NFR7.5, NFR9.15, NFR9.16) Stories: US2.6, US2.7, US2.8.
- [ ] **Step 7. Green and Refactor.** The tests pass for the five rules of U1, and their missing quotes are added to `docs/sources.md`. The lists get the tools of the first group. Stories: US2.6, US2.7, US2.8. These two steps belong to the branch of the first group.

### Local and Hosting (Third Branch)

- [ ] **Step 8. Red.** Expected answers for `git reset`, `git branch`, `git stash drop`, `git stash clear`, `git clean`, `gh repo delete`, `npm unpublish`, `docker compose down` and `rm`, with `--ran` just before, at and after each end, and the usual 30 days of `git reset`. (BR24.1 to BR25.4, NFR4.21, NFR5.10) Stories: US2.8.
- [ ] **Step 9. Green.** The nine rules, their good calls, real values and quotes. Stories: US2.8.
- [ ] **Step 10. Trials.** `git reset --hard` and `git branch -D` with the commands that the built program shows. Program, version and date go into the rules. (BR19.6) Stories: US2.8 (AC2.8.2).
- [ ] **Step 11. Refactor** while the tests stay green, and the checks for this branch.

### Cluster and Infrastructure (Fourth Branch)

- [ ] **Step 12. Red.** Second names, and expected answers for `kubectl delete namespace`, `kubectl delete pvc`, `helm uninstall`, `terraform state rm` and `terraform destroy`. (BR19.2, BR23.1 to BR23.5) Stories: US2.7.
- [ ] **Step 13. Green.** `names.go` and the five rules, with the note about a release that was installed again. Stories: US2.7 (AC2.7.1, AC2.7.2).
- [ ] **Step 14. Trial.** `terraform state rm` with local state, with the commands that the built program shows. Stories: US2.7 (AC2.7.3).
- [ ] **Step 15. Refactor** while the tests stay green, and the checks for this branch.

### AWS (Fifth Branch)

- [ ] **Step 16. Red.** Expected answers for the eight commands, among them all cases of `rds delete-db-instance`, the four rows of opposite switches, and AC2.6.5 and AC2.6.6 word by word. (BR20.1 to BR20.8) Stories: US2.6.
- [ ] **Step 17. Green.** The eight rules. Stories: US2.6 (AC2.6.1, AC2.6.2, AC2.6.3).
- [ ] **Step 18. Refactor** while the tests stay green, and the checks for this branch.

### Google Cloud and Azure (Sixth Branch)

- [ ] **Step 19. Red.** Expected answers for the two `gcloud` and three `az` commands, both ends of the Key Vault rules, and the numbers: at least 25 rules, second names not counted, and each of the eleven tools. (BR21.1 to BR22.3, BR19.1, NFR9.14) Stories: US2.6, US2.8 (AC2.8.4).
- [ ] **Step 20. Green.** The five rules. Stories: US2.6 (AC2.6.1, AC2.6.7).
- [ ] **Step 21. Refactor** while the tests stay green, and the checks for this branch.

### What Holds for the Whole Program

- [ ] **Step 22. The call.** The examples of `functional-spec.md`, all 24 rows, through the built program with their exit codes. Stories: US2.6, US2.7, US2.8.
- [ ] **Step 23. Random input.** Each test runs for 15 seconds with the new commands. Stories: US2.6, US2.7, US2.8.
- [ ] **Step 24. Time.** One command for each name, 5 times each, in `TestSpeedOfAnswers`. Tried once in a throwaway Linux container. (NFR1.9) Stories: US2.8.
- [ ] **Step 25. The collection.** `docs/sources.md` is read once as a whole: every new command has its section, and the corrections at the end of the files with the facts are in. (BR19.7, NFR9.15) Stories: US2.6, US2.7, US2.8.
- [ ] **Step 26. Every claim against its page.** A reader who did not write the rules opens every page and fills in the list of `security-design.md` for each rule. (NFR5.8) A doubt makes the claim smaller, or the rule is left out. Stories: US2.6 (AC2.6.4), US2.7 (AC2.7.4).
- [ ] **Step 27. All checks here.** All tests, coverage of at least 80%, `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2`, the builds for all four targets, and one real run of `quotecheck` over all rules with its time and number of sites (NFR4.22). A target that is missed is reported and never lowered. Stories: all of this unit.
- [ ] **Step 28. Traceability.** Every criterion, quality requirement and business rule of this unit is matched with the file that meets it. Stories: all of this unit.

## Story Coverage

| Criterion | Steps |
| --- | --- |
| AC2.6.1, AC2.6.2, AC2.6.3 Cloud rules | 16, 17, 19, 20 |
| AC2.6.4, AC2.7.4 A quote that does not carry its claim | 26, 27 |
| AC2.6.5, AC2.6.6 RDS and DynamoDB | 16, 17 |
| AC2.6.7 Google Cloud projects | 19, 20 |
| AC2.7.1 to AC2.7.3 Cluster and infrastructure | 12 to 14 |
| AC2.8.1, AC2.8.2, AC2.8.3, AC2.8.6 Local and hosting | 8 to 10 |
| AC2.8.4 At least 25 rules | 19, 20 |
| AC2.8.5 `rm` | 2, 3, 8, 9 |

## If Something Does Not Hold

A quote that is gone, a claim that no page carries, or a trial that brings back less than promised changes the rule or takes it out. It is told to the maintainer in the summary, with what the answer is now. Fewer than 25 rules, or a tool without one, stops the work and is a question for the maintainer.

## What Is Not in This Plan

- Pushing, the pull requests, the quote check on GitHub and the merges. They wait for the maintainer's go.
- The commands under "Left to U6" in `functional-spec.md`, the README and the release (U5).
- Trials that need an account or a cluster.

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

