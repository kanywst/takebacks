# Code Generation Plan: `u2-quote-check`

## Summary

- Builds: `quotecheck`, a separate program that looks up every quote of the rules on its page, and the weekly workflow that runs it
- Touches: `cmd/quotecheck/`, `internal/quotecheck/`, `internal/checks/`, `.github/workflows/quote-check.yml`, and three jobs of `.github/workflows/checks.yml`
- Tests: about 45 tests written before the code, plus 3 with random input and 2 for time and memory
- Does not touch: `takebacks` itself, `go.mod`, `docs/`, `README.md`

Built on `functional-spec.md`, `rules.md`, `entities.md`, `contract-summary.md`, `performance-design.md`, `security-design.md`, `infrastructure-specification.md`, `unit-of-work.md` and `requirements.md`, and on the other design files of this unit: `reliability-design.md`, `scalability-design.md`, `observability-design.md`, `logical-components.md` and `cicd-pipeline.md`. Where a design file changes an earlier one, "What This Changes in Approved Documents" in `logical-components.md` says so, and the later one holds.

## Where the Code Goes

| Path | What it holds |
| --- | --- |
| `cmd/quotecheck/main.go` | The start: `main` with the shipped rules and the real sites, and the start function that tests call with others |
| `internal/quotecheck/` | Check: putting quotes and pages together, one goroutine for each site, the deadline, results, report, exit code |
| `internal/quotecheck/fetch/` | One page: request, moves, limits, three tries |
| `internal/quotecheck/text/` | From HTML to text, the plain form, looking for a whole quote |
| `internal/checks/` | Changed: a list for the second program, the border between the two, rules for both workflow files, and new samples in `testdata/` |
| `.github/workflows/quote-check.yml` | The workflow of `cicd-pipeline.md` |
| `.github/workflows/checks.yml` | Changed: three random input tests, two marked tests, two builds. No new job |

None of the maintainer's own files is changed. The code is written on a branch of its own, `feat/quote-check`. A push, the trial on GitHub and the pull request wait for the maintainer's go.

## Small Points From the Reviews, Settled Here

| Point | What is built |
| --- | --- |
| A tag inside `svg` that closes itself, such as `<title/>` | It contains nothing, like `<svg/>`. The same holds for `<style/>` and `<script/>` there. Outside `svg`, the slash means nothing, as in browsers |
| Highest use of memory | The test prints it, also when it passes |
| The old wording "pages without a quote" in the trace table of the functional design | Only a note in the record. The code follows BR4.2: every page under "pages read" |

Three points are about work outside the code. They go into `code-summary.md`, so that they are not lost:

- A schedule that GitHub switched off is switched on again before the next release. When the maintainer switches the workflow off, a start by hand does not work either.
- For a draft that is checked again, the release (U5) names the tag as `refs/tags/v...`, because the checkout action would take a branch of the same name first.
- The trial on a throwaway branch asks the other sites with the same `User-Agent` and `Accept` as the check, follows moves, looks at the number of characters, and has its own time limit, read-only rights and fixed versions.

## Steps

The layers of the Testing Contract are read for a program without database or server: the list of quotes and results is the data model, getting pages is the data access, text and results are the business logic, the start is the endpoint, and the report is the frontend.

In each Red step the tests are written first and run, and the output of the failed run is kept for `code-summary.md`. The expected values come from the documents above, never from the code.

### Preparation

- [x] **Step 1. Project structure.** The folders, and a start that ends with exit code 2 and says why. Stories: US6.1.
- [x] **Step 2. Test runner.** The command in `unit-test-instructions.md` runs with one small test. Stories: US6.1.

### Data Model: What Is Checked

- [x] **Step 3. Red.** Tests for putting quotes and pages together: the part after `#`, the same quote for several rules, a page with quotes that also stands under "pages read", sites by host name, and "not read" as the first value of every result (BR1.1, BR1.2). Stories: US6.1.
- [x] **Step 4. Green.** The types of `entities.md` and the function that makes them from the lists of contract C5. Stories: US6.1.
- [x] **Step 5. Refactor** while the tests stay green.

### Data Access: Getting a Page

- [x] **Step 6. Red.** Tests for `fetch` with local sites: each problem in the table of `functional-spec.md`, a page that fails twice and then answers for each problem of a single try, moves (10 and 11, relative, to `http`, to another site), size at the limit and one byte above it, packed pages, exactly the headers of NFR3.4 also after a move, a cookie and a login in an address, and certificates with a wrong name, an unknown issuer and an old date. Tests with the clock of `testing/synctest`: 30 seconds, and waits of 5 and 20 (BR2.1 to BR2.4, BR2.8). Stories: US6.1 (AC6.1.3).
- [x] **Step 7. Green.** One try, three tries, and the fixed problems. Stories: US6.1.
- [x] **Step 8. Refactor** while the tests stay green.

### Business Logic: Text and Results

- [x] **Step 9. Red.** Tests for `text`: every line of BR3.1 to BR3.6, the examples of `functional-spec.md`, and the settled points on inner elements. Stories: US6.1 (AC6.1.1, AC6.1.2).
- [x] **Step 10. Green.** The reader: one pass, no calls of itself. The plain form and the search. Stories: US6.1.
- [x] **Step 11. Red.** Tests for a whole run with local sites: found, missing and not read, a page that moved with and without quotes and with a slash more, a short page (BR2.5), one page at a time for each site and different sites at the same time (BR2.6), and the 20 minutes with two sites of 12 pages each, not before 20:00 and not after 20:05 (BR2.7). Stories: US6.1 (AC6.1.1 to AC6.1.4).
- [x] **Step 12. Green.** The run, with its goroutines, its deadline and its results. Stories: US6.1.
- [x] **Step 13. Refactor** while the tests stay green.

### Endpoint: the Start

- [x] **Step 14. Red.** Tests for each row of "What Gives Exit Code 0" in `security-requirements.md`, tried as "How the Exit Codes Are Tried" in `reliability-design.md` says: an argument with the built program, an empty list with the start function, and a closed pipe, `/dev/full` and a crash in a process of its own. A site that sends more bytes after its answer leaves nothing in the output. Stories: US6.1 (AC6.1.5).
- [x] **Step 15. Green.** The start function and `main`. Stories: US6.1.
- [x] **Step 16. Refactor** while the tests stay green.

### Frontend: the Report

- [x] **Step 17. Red.** Tests for every line of "Lines of the Report", the order, totals that add up, text from outside with control characters, `::error::` and 5,000 characters, and the same bytes in 20 runs with sites of changing speed (BR5.1 to BR5.4). Stories: US6.1 (AC6.1.5).
- [x] **Step 18. Green.** One function that writes every line. Stories: US6.1.
- [x] **Step 19. Refactor** while the tests stay green.

### What Holds for the Whole Program

- [x] **Step 20. What the code may use.** First the samples of `security-design.md` that have to be reported, then the lists: one for each package of `quotecheck`, the arrows between them, no way from `takebacks` to the quote check, and `InsecureSkipVerify` nowhere. What is asked of `takebacks` stays the same, and its samples stay green. Stories: US6.1.
- [x] **Step 21. Random input.** `FuzzPage`, `FuzzSeen` and `FuzzUnseen` in `internal/quotecheck/text`, each with inputs up to 1,000,000 bytes and a limit of 1 second for one input. Each runs for 15 seconds here as well. Stories: US6.1 (AC6.1.1, AC6.1.2).
- [x] **Step 22. Time and memory.** `TestSpeedOfLargePages` for the five shapes, and `TestMemoryOfARun` with 200 large pages and with 13 pages without end. They run when `TAKEBACKS_RUNNER_TESTS` is set. Here they are tried once in a throwaway Linux container. Stories: US6.1.

### Environment and Documentation

- [x] **Step 23. The workflows.** First the tests: the folder has only the two files, `quote-check.yml` is equal to its text line by line, and every broken sample of `security-design.md` is found. Then `quote-check.yml` and the new names in `checks.yml`. Stories: US6.1 (AC6.1.6).
- [x] **Step 24. All checks here.** All tests, coverage of at least 80%, `gofmt`, `go vet`, `golangci-lint`, `govulncheck`, `markdownlint-cli2`, and the builds of both programs. Then one real run of `quotecheck` against the real pages, which is the only step that uses the network. A target that is missed is reported and never lowered. Stories: US6.1.
- [x] **Step 25. Traceability.** Every criterion, quality requirement and business rule of this unit is matched with the file that meets it. Stories: US6.1.

## Story Coverage

| Criterion of US6.1 | Steps |
| --- | --- |
| AC6.1.1 Found in spite of tags, line breaks, spaces and quote marks | 9 to 12, 21 |
| AC6.1.2 Missing when letter case or wording differs | 9 to 12, 21 |
| AC6.1.3 Not read after three failures | 6, 7, 11, 12 |
| AC6.1.4 Command quotes too | 3, 4, 11, 12 |
| AC6.1.5 The log lists each problem, and nothing is changed | 14 to 20 |
| AC6.1.6 It runs by itself | 23. That it really starts shows only after the merge |

## What Is Not in This Plan

- Pushing, the trial on a throwaway branch, the pull request and the first run on `main`. They wait for the maintainer's go.
- The release that calls the check (U5), and more rules (U4).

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
