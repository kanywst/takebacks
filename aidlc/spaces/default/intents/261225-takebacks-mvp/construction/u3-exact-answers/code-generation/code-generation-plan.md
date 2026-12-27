# Code Generation Plan: `u3-exact-answers`

## Summary

- Builds: answers for commands with variables, wildcards and several things, the harder conditions and time limits, and `--json` with its schema file
- Touches: `internal/engine`, `internal/rules`, `internal/present`, `internal/cli`, `internal/safe`, `internal/checks`, the new `internal/demo`, `docs/answer.schema.json`, `.github/workflows/checks.yml`, and small repairs in `cmd/quotecheck` and `internal/quotecheck`
- Tests: about 70 written before the code, plus 1 new test with random input and 3 new ones for time
- Does not touch: `go.mod`, `README.md`, `docs/brief.md`, `docs/sources.md`, the start of `takebacks`

Built on `functional-spec.md`, `rules.md`, `entities.md`, `contract-summary.md`, `performance-design.md`, `security-design.md`, `infrastructure-specification.md`, `unit-of-work.md` and `requirements.md`, and on the other design files of this unit: `reliability-design.md`, `scalability-design.md`, `observability-design.md`, `logical-components.md` and `cicd-pipeline.md`. Where two of them differ, the later one holds, and this plan is the last one.

## Where the Code Goes

| Path | What it holds |
| --- | --- |
| `internal/rules/` | The rest of the rule form, its checks, the list of cases of a rule, and the changes to the five shipped rules |
| `internal/engine/` | Open words, possible outcomes, limits, placeholders, several results. One file for each step: match, decide, limit, group, fill |
| `internal/present/` | New first lines, headings, and the JSON |
| `internal/present/presenttest/` | New, for tests only: the check of the schema, and the check that text and JSON agree |
| `internal/safe/` | A second function, which hides signs in the finished JSON |
| `internal/cli/` | `--json`, the help and usage texts |
| `internal/demo/` | New, for tests only: the made-up rules of the tool `demo` |
| `docs/answer.schema.json` | New: the schema of the JSON. The folder is the maintainer's, and the file is a new one in it |
| `internal/checks/` | Changed: `encoding/json` for one package, who may use the two test packages, new samples |
| `cmd/quotecheck/`, `internal/quotecheck/text/` | The three points that the review of U2 left |
| `.github/workflows/checks.yml` | Changed: one random input test and three timing tests. No new job |

None of the maintainer's own files is changed. The code is written on a branch of its own, `feat/exact-answers`. A push and the pull request wait for the maintainer's go.

## Small Points From the Reviews, Settled Here

| Point | What is built |
| --- | --- |
| Real values, two words for an option (R-08) | `unexpected-word` may also be marked as a reason to leave a value out. Such a command fails. Every other rule of that test stays: a value that stops without a mark, with another reason, or that leaves a case without any value fails it |
| Real values, a `NO` because the time is over (R-09) | The rows about limits are for `UNTIL` and `IF`. A `NO` with `time-over` is allowed only when every real value is a `NO` at that moment |
| The four starts, such as `https://` (R-10) | They make a thing open only when it would be copied into an `aws` command. `gh repo archive https://github.com/octo/demo` keeps its answer from U1 |
| Complete test rules (R-11) | Asked of `demo.Second` and the shipped rules. The two rules of `demo.First` move as they are, because they were made to show single points of U1. What form parts are used is counted over both |
| Where two test rules stand (R-12) | The second rule like `demo close`, without `hard`, is `demo seal <name> --mode soft\|slow` in `demo.Second`, which so has seven rules. The rule with 100 cases stands in the timing test in `internal/cli`, its only user |
| Joining groups (R-13) | "tried" is compared too |
| `quotecheck` with the shipped rules (U2) | A function builds the call. A test compares its quotes and pages with the shipped rules and looks that no other way to the sites is set |
| Hidden text of pages (U2) | `</` before anything but a letter starts a comment up to the next `>`. What `iframe`, `noembed` and `noframes` contain is not seen |
| Two rare forms of pages (U2) | Not built: a script inside a comment inside a script, and `<title/>` in an `svg` in a `template`. The first can only show too much of a script, the second only hides text, which turns the check red. A comment in the code says so |
| The test of what the code may use | It starts from `internal/demo` and `internal/present/presenttest` as well, because it only sees what a start pulls in. The list of allowed packages becomes one for each package, so that `encoding/json` is found everywhere but in `internal/present` |
| Trace of three quality requirements | NFR4.18, NFR4.20 and NFR9.13 point to the tests that check them, not to the check of the schema by hand |
| Four quality requirements of U2 without a trace | NFR4.15, NFR4.16, NFR4.17 and NFR9.9 get their files in the trace table of this unit |

The backslash before the pipe sign belongs to this table.

## Steps

The layers of the Testing Contract are read for a program without database or server: the rule form and the rules are the data model, matching words is the data access, deciding and filling are the business logic, the call is the endpoint, and text and JSON are the frontend.

In each Red step the tests are written first and run, and the output of the failed run is kept for `code-summary.md`. The expected values come from the documents above, never from the code. A test of U1 changes only when "Tests of U1 That Change" in `reliability-requirements.md` names it, and in the same step as the rule that changes it.

### Preparation

- [x] **Step 1. The points of U2.** First the tests, then the code, for the call of `quotecheck`, `</` and the three elements. Stories: US6.1.
- [x] **Step 2. Project structure and test runner.** `internal/demo` with `demo.First`, to which the two rules of the engine move. All tests of U1 pass with no expected answer changed. The command in `unit-test-instructions.md` runs. Stories: US2.3.

### Data Model: the Rule Form

- [x] **Step 3. Red.** One broken rule for each new constraint in `entities.md`, BR15.2, BR15.3 and BR18.1. The list of cases, and a rule with 101 cases that has to be refused (NFR1.8). The five shipped rules with their new fields and the new quote (BR15.10, BR18.4). Stories: US2.2, US3.2, US3.3.
- [x] **Step 4. Green.** The new fields `VendorName`, `ValueName`, `UsualPeriod`, `Shortest`, `Longest` and `MayStartLater`, and the new choices `shorter-period`, `before-usual-end` and `after-usual-end` of `entities.md`. Their checks, the list of cases, the changes to the shipped rules. Stories: US2.2, US3.2, US3.3.
- [x] **Step 5. The test rules.** `demo.Second` with the seven rules, each complete. Stories: US2.2, US2.3, US3.2, US3.3, US3.4.
- [x] **Step 6. Refactor** while the tests stay green.

### Data Access: Matching the Words

- [x] **Step 7. Red.** Tests for BR12.1 to BR12.6, BR13.1 and BR13.3: each kind of open word in each place, before and after `--`, as the value of an option, options before the subcommand, and the first problem from the left. The commands of AC2.2.3 to AC2.2.6. Stories: US2.2.
- [x] **Step 8. Green.** The type for an open word, the names with their parts, the matcher. `not-yet` is gone. Stories: US2.2.
- [x] **Step 9. Refactor** while the tests stay green.

### Business Logic: Deciding and Filling

- [x] **Step 10. Red.** Tests for the possible outcomes and their answer (BR14.1 to BR14.3), the limit and its end (BR14.4, BR14.5, BR14.7, BR15.5), with a fixed clock just before, at and just after both ends. AC2.2.1, AC2.2.2, AC3.3.3 to AC3.3.7. Stories: US2.2, US3.3.
- [x] **Step 11. Green.** One function for the answer, one for the limit, one for the time. Stories: US2.2, US3.3.
- [x] **Step 12. Red.** Tests for placeholders (BR13.2, BR13.4 and the rule for two places side by side), checks, notes and conditions (BR15.1, BR15.4, BR15.6 to BR15.9), and several things (BR16.1 to BR16.4), also in turned order. Stories: US2.3, US3.1, US3.2, US3.4.
- [x] **Step 13. Green.** Grouping before filling, filling, and the order of the results. Stories: US2.3, US3.1, US3.2, US3.4.
- [x] **Step 14. Red and Green: nothing promises too much.** The test over all rules that no replacement helps (BR14.6), and the one with real values for each open word (NFR5.6). Each first has to refuse the wrong answers made by hand. Stories: US2.2 (AC2.2.7).
- [x] **Step 15. Red and Green: safe to paste.** Commands with placeholders in a real `sh` with a stand-in for `demo`, and a folder with a file called like the placeholder (BR13.5, NFR2.7). Every template with each mix of plain and other names. Stories: US3.1.
- [x] **Step 16. Refactor** while the tests stay green.

### Frontend: Text and JSON

- [x] **Step 17. Red.** Every line of "First Lines", the headings, brackets and widths of several results, and both examples of `functional-spec.md` word by word (BR16.5, BR16.6). Stories: US2.3, US3.2, US3.3, US3.4.
- [x] **Step 18. Green.** The text output. Stories: US2.3, US3.2, US3.3, US3.4.
- [ ] **Step 19. Red.** The schema file, written from C2. The check of the schema with the nine objects that must not fit, an unknown word and a `$ref` that leads nowhere. The check that text and JSON agree, with a line that has no field. Then the JSON of every answer, with its nulls and `unknown` for each state of a limit, moments with an offset, hidden signs, and a command for each `reason` (BR17.2 to BR17.7). Stories: US4.2.
- [ ] **Step 20. Green.** The JSON, and the second function of `internal/safe`. Stories: US4.2.
- [ ] **Step 21. Refactor** while the tests stay green.

### Endpoint: the Call

- [ ] **Step 22. Red.** `--json` before and after the command, given twice, with a value. Every call of the exit code tests a second time with `--json`: same code, same streams (NFR4.18). A crash while the JSON is written leaves standard output empty. The help and usage texts of mockups 7 and 8. Stories: US4.1 (AC4.1.1), US4.2.
- [ ] **Step 23. Green.** `--json` in the call, and the choice between the two forms in one place. Stories: US4.1, US4.2.
- [ ] **Step 24. Refactor** while the tests stay green.

### What Holds for the Whole Program

- [ ] **Step 25. What the code may use.** First the samples that have to be found, then the lists: `encoding/json` in `internal/present` only, and no way from the program to `internal/demo` or `internal/present/presenttest`. Stories: US4.2.
- [ ] **Step 26. Every part of the form is used.** The test with reflection over both catalogues, which names what no test rule uses (BR18.2, NFR9.11). Stories: US2.2, US3.2.
- [ ] **Step 27. Built program.** The watched runs grow from nine to eleven, and the environment and files named like variables and wildcards change nothing (NFR3.5). Stories: US4.2.
- [ ] **Step 28. Random input.** `FuzzNamesAndValues`, and `FuzzCommandText` in both forms. Each runs for 15 seconds here as well. Stories: US2.2, US3.1.
- [ ] **Step 29. Time.** `TestSpeedOfManyThings`, `TestSpeedOfLongRows`, `TestTimeGrowsWithThings`, and `TestSpeedOfAnswers` with `--json`. They run when `TAKEBACKS_RUNNER_TESTS` is set. Here they are tried once in a throwaway Linux container. Stories: US2.3, US4.2.

### Environment and Documentation

- [ ] **Step 30. The workflow.** The four new names in `checks.yml`. The test of U1 that compares names fails first. Stories: US4.2.
- [ ] **Step 31. The schema with another program.** Every JSON of the tests and the nine objects that must not fit are checked once with Python's `jsonschema` 4.26.0, as T11 in `tech-stack-decisions.md` says. It is fetched for this one run and never becomes a part of the project. Result and version go into `code-summary.md`. Stories: US4.2.
- [ ] **Step 32. All checks here.** All tests, coverage of at least 80%, `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2`, and the builds of both programs for all four targets. Then one real run of `quotecheck`, which looks up the new quote as well. A target that is missed is reported and never lowered. Stories: all of this unit.
- [ ] **Step 33. Traceability.** Every criterion, quality requirement and business rule of this unit is matched with the file that meets it, with the four of U2. Stories: all of this unit.

## Story Coverage

| Criterion | Steps |
| --- | --- |
| AC2.2.1, AC2.2.2 Variables for the period and the key | 7, 8, 10, 11 |
| AC2.2.3 to AC2.2.6 Words that could add options | 7, 8 |
| AC2.2.7 Nothing makes an answer better | 14 |
| AC2.3.1 to AC2.3.3 Several things | 12, 13, 17, 18 |
| AC3.1.3 Placeholders | 12, 13, 15 |
| AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.7 Conditions | 3 to 5, 12, 13, 17, 18 |
| AC3.3.3 to AC3.3.7 Limits that are only the shortest | 3 to 5, 10, 11, 17, 18 |
| AC3.4.1 A part that is always lost | 12, 13, 17, 18 |
| AC4.1.1 Exit codes with `--json` | 22, 23 |
| AC4.2.1 to AC4.2.5 The JSON | 19, 20, 22, 23, 31 |

## What Is Not in This Plan

- Pushing, the pull request and the merge. They wait for the maintainer's go.
- More shipped rules (U4), the README and the release (U5).
- A test that starts from commands that are not complete, such as one without its key. Adding a word can complete such a command, so its answer may rightly become better. The requirements leave it out for that reason.
- Running a real undo. The shipped rules get no new undo step here.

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
