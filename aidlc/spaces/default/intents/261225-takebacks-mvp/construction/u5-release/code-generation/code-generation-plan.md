# Code Generation Plan: `u5-release`

## Summary

- Builds: two workflows that are started by hand (one makes the draft of a release, the other publishes it), the README with tested examples, and the form for reports. It releases nothing, and the program and its answers stay as they are
- Touches: `.github/` (two new workflows, two scripts, one form, and `checks.yml`), `README.md` (the maintainer's file, rewritten and longer), `docs/releasing.md`, `docs/releases/`, and tests in `internal/checks` and `internal/cli`
- Tests: about 15 tests written before the files, among them about 35 cases that run the shell steps with a stand-in for GitHub, and a trial of the release build on Linux in every pull request

Built on `security-requirements.md`, `tech-stack-decisions.md`, `security-design.md`, `infrastructure-specification.md`, `monitoring-design.md`, `cicd-pipeline.md`, `contract-summary.md`, `unit-of-work.md`, `stories.md` and `requirements.md`. This unit is packaging, so there is no `functional-spec.md`.

## Where It Goes

| Path | What it holds |
| --- | --- |
| `.github/scripts/build-release.sh`, `.github/scripts/try-release.sh` | The scripts of `cicd-pipeline.md` |
| `.github/workflows/release.yml`, `.github/workflows/publish.yml` | The workflows of `cicd-pipeline.md` |
| `.github/workflows/checks.yml` | Changed: another workflow can call it, its group has another name, and `build` has one more step |
| `internal/checks/release_workflow_test.go` | The text of both new workflows, broken samples, and the shell steps with the stand-in |
| `internal/checks/workflow_test.go`, `internal/checks/quote_workflow_test.go` | Changed: the four files of the folder, and the three exceptions of `security-design.md` |
| `README.md` | Changed, because US5.2 asks for it. What the five answers and the exit codes mean, both ways to install, one example of each answer, what is not covered, the notice, how to report, and that a person should look before an agent runs an undo. The sentences of today stay where they still fit |
| `.github/ISSUE_TEMPLATE/rule.yml` | The form with three fields |
| `internal/cli/readme_test.go` | The tests of the README and the form |
| `docs/releasing.md` | Everything that the maintainer does by hand, in order |
| `docs/releases/v0.1.0-rc.1.md` | The notes for the first trial release |

## Small Points From the Review, Settled Here

The review of the pipeline design left six small findings. Where this table differs from `cicd-pipeline.md`, the table holds.

| Point | What is built |
| --- | --- |
| `installs` would take the trial script from `main` and not from the commit of the draft | It needs `find` and `after`, and checks out the commit from `find` |
| The trial script accepts exit code 0 from `--json` where 3, 4 or 5 is expected | The exit code of the second call is compared like the first one |
| "Re-run failed jobs" does not help when more than 24 hours have passed and nothing is public yet | The comment in `publish.yml` and `docs/releasing.md` say: within 24 hours, repeat the failed jobs. Later, start again when it is still a draft |
| C6 in `contract-summary.md` still has the older way | "Changes to Approved Documents" in `security-requirements.md` has the newer one: the quote check runs before the draft and always again before publishing. Here the build runs beside the first check, and the draft waits for both |
| Six requirements are not in `traceability.json` of the pipeline design | They are in the one of this step |
| "Seven jobs" in `infrastructure-specification.md` | `release.yml` has six |

## Pull Requests

Two, one after the other. Each push and each merge waits for the maintainer's go.

| # | Title | Holds |
| --- | --- | --- |
| 1 | `ci: add the workflows for a release` | Scripts, workflows, their tests, `docs/releasing.md`, notes |
| 2 | `docs: explain takebacks in the README` | README, form, their tests |

The first release itself is not part of this plan. It needs the setting "release immutability" and a go of its own.

## Steps

There is no data model and no database here. The other layers of the Testing Contract are read like this: the scripts are the business logic, the workflows are the endpoint, and the README and the form are the frontend. In each Red step the tests are written first and run, and the output of the failed run is kept for `code-summary.md`. The expected text comes from the documents above.

### Preparation

- [ ] **Step 1. Test runner.** The command in `unit-test-instructions.md` runs on the code as it is. Stories: US5.2, US6.2.

### Business Logic: the Scripts

- [ ] **Step 2. Red.** The step in `checks.yml` that builds twice, compares and tries the program, and the changed test of `checks.yml` that asks for it. The step is run in a throwaway Linux container and fails, because the scripts are missing. Stories: US5.1 (AC5.1.1, AC5.1.3), US6.2.
- [ ] **Step 3. Green.** Both scripts. In the container: the same bytes twice, and all five answers. A program with a wrong version and one with a wrong answer are refused. Stories: US5.1, US6.2.
- [ ] **Step 4. Refactor** while the tests stay green. `shellcheck` has nothing to say.

### Endpoint: the Workflows

- [ ] **Step 5. Red.** Tests for the rules of every workflow with the three exceptions, for the text of both new files, and a broken sample for each requirement that names this test (NFR10.8 to NFR10.10, NFR10.13 to NFR10.15, NFR10.17). Stories: US6.2.
- [ ] **Step 6. Red.** Tests that take the shell steps of `version`, `find`, `publish` and `after` out of the files and run them with a stand-in for `gh`: every sample of NFR10.9, NFR10.11, NFR10.12, NFR10.14 and NFR10.17, and those of the reviews. Stories: US6.2.
- [ ] **Step 7. Green.** Both workflows. Stories: US6.2.
- [ ] **Step 8. Refactor** while the tests stay green. `actionlint` has nothing to say, except about the names of the newest runners.

### Frontend: README and Form

- [ ] **Step 9. Red.** Tests for the README: every example is what the program prints, with a fixed clock, one example for each of the five answers, and each part that NFR5.13 names. One broken sample for each part. Stories: US5.1, US5.2 (AC5.2.1), US5.3 (AC5.3.2).
- [ ] **Step 10. Red.** Tests for the form: three fields, only the link may be empty, and the request to replace names, account numbers and secrets. The link that the program prints leads to the place where the form is offered (NFR3.7). Stories: US5.3.
- [ ] **Step 11. Green.** README and form. Stories: US5.1, US5.2, US5.3.
- [ ] **Step 12. Refactor** while the tests stay green. The README is read once more as somebody who has never seen takebacks (NFR7.6).

### Documentation and All Checks

- [ ] **Step 13. By hand.** `docs/releasing.md`: the setting that is switched on once, dates of the quotes, notes, draft, reading it, publishing, what to do when a run stops, and replacing a bad release (NFR9.19, NFR10.16). The notes for `v0.1.0-rc.1`. Stories: US6.2 (AC6.2.7).
- [ ] **Step 14. All checks.** `gofmt`, `go vet`, all tests, the share of covered statements, `golangci-lint`, `govulncheck`, `markdownlint-cli2`, and a look for private data. Stories: US5.1, US6.2.

## Traceability

| Story | Steps |
| --- | --- |
| US5.1 Install one file | 2, 3, 9, 11. The installation itself is tried by `publish.yml` at the first release |
| US5.2 Understand it without reading the code | 9, 11, 12. The criteria for `--help` and the output were met by `u1-first-answers` |
| US5.3 Report a wrong or missing rule | 9, 10, 11 |
| US6.2 Publish only what has been checked | 2 to 8, 13 |

## What Cannot Be Tried Here

The real answers of GitHub to making and publishing a draft, the lock, and `go install` of a published version. They are tried for the first time with `v0.1.0-rc.1`, after the maintainer's go.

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
