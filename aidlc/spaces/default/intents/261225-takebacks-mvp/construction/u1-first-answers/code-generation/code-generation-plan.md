# Code Generation Plan: `u1-first-answers`

## Summary

- Builds: the first working `takebacks` program, with five real rules, all five answers, and the checks for pull requests
- Touches: `go.mod`, `cmd/takebacks/`, `internal/`, `.github/workflows/checks.yml`, two linter settings, and new quotes in `docs/sources.md`
- Tests: about 90 tests written before the code, plus 4 with random input, 4 for speed and 1 that watches the built program

Built on `functional-spec.md`, `rules.md`, `entities.md`, `contract-summary.md`, `performance-design.md`, `security-design.md`, `infrastructure-specification.md`, `unit-of-work.md` and `requirements.md`, and on the other design files of this unit: `reliability-design.md`, `scalability-design.md`, `observability-design.md`, `logical-components.md` and `cicd-pipeline.md`. The exact texts of the output are in `mockups.md` and `interaction-spec.md`. Where they differ from `functional-spec.md`, that one holds.

## Where the Code Goes

| Path | What it holds |
| --- | --- |
| `go.mod` | Module `github.com/kanywst/takebacks`, `go 1.27.0`, `toolchain go1.27.5`, no dependency |
| `cmd/takebacks/main.go` | The start: a few lines that hand everything over and end with the exit code |
| `internal/cli/` | The call, `--ran`, limits for the input, messages, exit codes, the place where a crash is caught |
| `internal/shell/` | The reader of the command text |
| `internal/rules/` | The form of a rule, the completeness check, the lists of quotes and pages, one file for each of the five rules |
| `internal/engine/` | Matching, deciding, time, finished commands |
| `internal/plain/` | The type for a plain name |
| `internal/present/` | The text output |
| `internal/safe/` | The type for a text that may be printed |
| `internal/checks/` | Only tests: what the code may use, which part may use which, and what the workflow file may say |
| `.github/workflows/checks.yml` | The seven jobs of `cicd-pipeline.md` |
| `.golangci.yml` | Settings of `golangci-lint`, with `nolintlint` |
| `.markdownlint-cli2.jsonc` | Settings for Markdown. Only the files that AI-DLC brings or writes (`aidlc/`, `.claude/`) are left out |

One file of the maintainer is changed: `docs/sources.md` gets `gh repo archive` and `gh repo unarchive` with their quotes (BR8.5). `README.md`, `docs/brief.md`, `LICENSE`, `.gitignore` and `.gitattributes` stay as they are.

The code is written on a branch of its own, `feat/first-answers`. A push and the pull request wait for the maintainer's go.

## Steps

The layers of the Testing Contract are read for a program without database or server: the form of a rule is the data model, the shipped catalogue is the data access, reading and deciding is the business logic, the call is the endpoint, and the text output is the frontend.

In each Red step the tests are written first and run, and the output of the failed run is kept for `code-summary.md`. The expected values come from the documents above, never from the code.

### Preparation

- [x] **Step 1. Project structure.** `go.mod`, the folders, and a start that ends with exit code 1 and says that it is not an answer. Stories: all.
- [x] **Step 2. Test runner.** The command in `unit-test-instructions.md` runs with one small test. Stories: all.

### Data Model: the Form of a Rule

- [x] **Step 3. Red.** Tests for `internal/rules`: every kind of missing or contradictory field gives a problem (BR8.1), a rule that fills every place has every quote and page in the lists (BR8.2), and the order of `All` and `ForTool` is fixed. Stories: US2.4.
- [x] **Step 4. Green.** The types of contract C3 with the changes in `entities.md`, `New`, `All`, `ForTool`, `Problems`, `Quotes` and `PagesRead`. No type or field beyond `entities.md`. Stories: US2.4.
- [x] **Step 5. Refactor** while the tests stay green.

### Data Access: the Five Shipped Rules

- [x] **Step 6. Red.** Tests for `Shipped`: exactly the five commands (BR8.3), no problems, each quote, page and date as in "The Five Rules" of `functional-spec.md`, and the new quotes also in `docs/sources.md` (BR8.5). Stories: US2.4, US2.5.
- [x] **Step 7. Green.** One file for each rule (BR11.1 to BR11.5), and the two entries in `docs/sources.md`. Every quote is looked up on its page once more before it is written down. Stories: US2.5.
- [x] **Step 8. Refactor** while the tests stay green.

### Business Logic: Reading, Matching, Deciding

- [x] **Step 9. Red.** Tests for `internal/shell`: every line of BR3.1 to BR3.4, and the comparison with a real `sh` (BR3.5). Stories: US1.3, US2.1.
- [x] **Step 10. Green.** The reader: one pass, a counter for nested signs, no calls of itself. Stories: US1.3, US2.1, US4.3.
- [x] **Step 11. Red.** Tests for `internal/plain` and `internal/engine`: matching (BR4.1 to BR4.12), deciding (BR5.1 to BR5.6), time one minute before, at and after the end (BR6.1, BR6.2, BR6.4), and finished commands with hostile names in a closed-in `sh` (BR7.1 to BR7.4). Test rules show what no shipped rule shows. Stories: US1.1, US1.2, US2.1, US3.1 to US3.4.
- [x] **Step 12. Red.** One test over the whole catalogue: an unknown option, a variable and a variable without quotes at every position never give a better answer or a longer limit (BR5.3, BR8.4). A rule without a good call for each of its outcomes fails. Stories: US2.1, US2.5.
- [x] **Step 13. Green.** `Name`, `Ask` and everything behind it. Stories: as in Steps 11 and 12.
- [x] **Step 14. Refactor** while the tests stay green.

### Frontend: the Text Output

- [x] **Step 15. Red.** Tests for `internal/safe` and `internal/present`: every first line, the full output of the mockups that U1 covers with the changes of `functional-spec.md`, rounding (BR6.3), 80 columns, safe text and cutting (BR9.3, BR9.4), lines at the end, colour. One check looks at every output for forbidden characters. Stories: US1.1, US2.4, US3.2, US3.4, US5.2, US5.3.
- [x] **Step 16. Green.** `Text` and the output. Stories: as in Step 15.
- [x] **Step 17. Refactor** while the tests stay green.

### Endpoint: the Call

- [x] **Step 18. Red.** Tests for `internal/cli` and the built program: arguments, standard input, every wrong usage and their order (BR1.1 to BR1.7), `--ran` (BR2.1 to BR2.4), exit codes (BR1.8), a crash on purpose, an output that fails, a closed pipe, the limit of the input measured with a file and with an endless pipe, a folder that cannot be written to, 20 runs at once, help and version, and the demo table of `bolt-plan.md`. Stories: US1.1, US1.2, US1.3, US4.1, US4.3, US5.2, US5.3.
- [x] **Step 19. Green.** The call and the start. Stories: as in Step 18.
- [x] **Step 20. Refactor** while the tests stay green.

### What Holds for the Whole Program

- [x] **Step 21. What the code may use.** Tests in `internal/checks`: the list of allowed packages and functions for all four targets, the packages of the built program, which part uses which, the use of the clock, no dependency in `go.mod`. Each one also has to find a small sample that breaks it. Stories: US4.3.
- [x] **Step 22. Random input.** `FuzzCommandText`, `FuzzRefusedText`, `FuzzRan` and `FuzzArguments` in `internal/cli`, each with a watchdog of 1 second. Each runs for 15 seconds here as well. Stories: US4.1.
- [x] **Step 23. Watching and speed.** `TestTouchesNothing` with `strace`, and `TestSpeedOfAnswers`, `TestSpeedOfLongText`, `TestTimeGrowsWithLength` and `TestSpeedOfManyRules`. They run when `TAKEBACKS_RUNNER_TESTS` is set. Here they are tried once in a throwaway Linux container. Stories: US4.3.

### Environment and Documentation

- [x] **Step 24. The workflow.** First the test that reads `checks.yml`, `go.mod`, `.golangci.yml` and the Markdown files, with a sample for each row of its table that has to fail. Then the workflow with its seven jobs and fixed versions, and the settings of the two linters. Stories: US5.1 (AC5.1.4).
- [x] **Step 25. All checks here.** All tests, coverage of at least 80%, `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2`, the four builds, and the demo table with the built program. A target that is missed is reported and never lowered. Stories: all.
- [x] **Step 26. Traceability.** Every criterion, quality requirement and business rule of this unit is matched with the file that meets it. Stories: all.

## Story Coverage

| Story | Steps |
| --- | --- |
| US1.1 Ask before | 11, 13, 15, 16, 18, 19 |
| US1.2 Say how long ago | 11, 13, 18, 19 |
| US1.3 Paste as typed | 9, 10, 18, 19 |
| US2.1 Don't know | 9 to 13 |
| US2.4 Evidence | 3, 4, 6, 15, 16 |
| US2.5 Every kind of answer | 6, 7, 12, 18, 25 |
| US3.1 Undo steps, the part of U1 | 11, 13 |
| US3.2, US3.3, US3.4, the part of U1 | 11, 13, 15, 16 |
| US4.1 Scripts, the part of U1 | 18, 19, 22 |
| US4.3 Fast and harmless | 10, 18, 21, 23 |
| US5.1 Install, only AC5.1.4 | 24 |
| US5.2, US5.3, the part of U1 | 15, 16, 18, 19 |

## What Is Not in This Plan

- Pushing, the pull request and the two rulesets on GitHub. They wait for the maintainer's go. So the workflow runs on GitHub for the first time after that.
- Exact answers for variables and several things, and `--json` (U3), the quote check (U2), more rules (U4) and the release (U5).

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
