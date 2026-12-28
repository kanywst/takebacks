# Cross-Unit Traceability

**Verdict: PASS.** All 209 IDs are covered: 71 functional requirements, 128 acceptance criteria and 10 non-functional requirements. Nothing is uncovered, nothing is marked `N/A`, and no Unit handed a criterion to another one that did not build it.

Source: `aidlc engine sensor-traceability --stage build-and-test`, run on 2026-12-29. It reads the `traceability.json` of each Unit. "Covered" means that a Unit names a file that builds or tests the ID. Whether a quality target is met is in the matrix of `build-and-test-summary.md`. The owning stage of every ID is Code Generation.

## Functional Requirements

| ID | Verdict | Through |
| --- | --- | --- |
| FR1.1 | Pass | AC1.1.1, AC1.1.2, AC1.1.3, AC1.1.4, AC1.1.5, AC1.1.6, AC1.1.7 |
| FR1.2 | Pass | AC1.1.1, AC1.1.2, AC1.1.3, AC1.1.4, AC1.1.5, AC1.1.6, AC1.1.7 |
| FR1.3 | Pass | AC1.3.1, AC1.3.2, AC1.3.3, AC1.3.4, AC1.3.5 |
| FR1.4 | Pass | AC1.3.1, AC1.3.2, AC1.3.3, AC1.3.4, AC1.3.5 |
| FR1.5 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5 |
| FR1.6 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5 |
| FR1.7 | Pass | AC1.3.1, AC1.3.2, AC1.3.3, AC1.3.4, AC1.3.5 |
| FR1.8 | Pass | AC4.3.1, AC4.3.2, AC4.3.3, AC4.3.4 |
| FR1.9 | Pass | AC1.3.1, AC1.3.2, AC1.3.3, AC1.3.4, AC1.3.5, AC5.2.1, AC5.2.2, AC5.2.3, AC5.2.4 |
| FR2.1 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5 |
| FR2.2 | Pass | AC1.3.1, AC1.3.2, AC1.3.3, AC1.3.4, AC1.3.5 |
| FR2.3 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5 |
| FR2.4 | Pass | AC2.2.1, AC2.2.2, AC2.2.3, AC2.2.4, AC2.2.5, AC2.2.6, AC2.2.7 |
| FR2.5 | Pass | AC2.2.1, AC2.2.2, AC2.2.3, AC2.2.4, AC2.2.5, AC2.2.6, AC2.2.7 |
| FR2.6 | Pass | AC2.3.2, AC2.3.3, AC2.3.1 |
| FR2.7 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5, AC5.3.1, AC5.3.2, AC5.3.3 |
| FR2.8 | Pass | AC2.2.1, AC2.2.2, AC2.2.3, AC2.2.4, AC2.2.5, AC2.2.6, AC2.2.7 |
| FR2.9 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5 |
| FR3.1 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7 |
| FR3.2 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7 |
| FR3.3 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7, AC2.6.1, AC2.6.2, AC2.6.3, AC2.6.4, AC2.6.5, AC2.6.7, AC2.6.6, AC3.4.1, AC3.4.2, AC3.4.3, AC3.4.4 |
| FR3.4 | Pass | AC2.6.1, AC2.6.2, AC2.6.3, AC2.6.4, AC2.6.5, AC2.6.7, AC2.6.6, AC3.2.1, AC3.2.2, AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.6, AC3.2.7 |
| FR3.5 | Pass | AC2.6.1, AC2.6.2, AC2.6.3, AC2.6.4, AC2.6.5, AC2.6.7, AC2.6.6, AC3.2.1, AC3.2.2, AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.6, AC3.2.7 |
| FR3.6 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7, AC2.8.1, AC2.8.2, AC2.8.3, AC2.8.4, AC2.8.5, AC2.8.6 |
| FR3.7 | Pass | AC2.1.1, AC2.1.2, AC2.1.3, AC2.1.4, AC2.1.5 |
| FR3.8 | Pass | AC3.4.1, AC3.4.2, AC3.4.3, AC3.4.4 |
| FR4.1 | Pass | AC1.2.1, AC1.2.2, AC1.2.3, AC1.2.4, AC1.2.5, AC1.2.6 |
| FR4.2 | Pass | AC1.2.1, AC1.2.2, AC1.2.3, AC1.2.4, AC1.2.5, AC1.2.6 |
| FR4.3 | Pass | AC1.2.1, AC1.2.2, AC1.2.3, AC1.2.4, AC1.2.5, AC1.2.6 |
| FR4.4 | Pass | AC1.1.1, AC1.1.2, AC1.1.3, AC1.1.4, AC1.1.5, AC1.1.6, AC1.1.7 |
| FR4.5 | Pass | AC1.2.1, AC1.2.2, AC1.2.3, AC1.2.4, AC1.2.5, AC1.2.6 |
| FR4.6 | Pass | AC3.3.1, AC3.3.2, AC3.3.3, AC3.3.4, AC3.3.5, AC3.3.7, AC3.3.6 |
| FR4.7 | Pass | AC3.3.1, AC3.3.2, AC3.3.3, AC3.3.4, AC3.3.5, AC3.3.7, AC3.3.6 |
| FR4.8 | Pass | AC3.3.1, AC3.3.2, AC3.3.3, AC3.3.4, AC3.3.5, AC3.3.7, AC3.3.6 |
| FR4.9 | Pass | AC3.2.1, AC3.2.2, AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.6, AC3.2.7 |
| FR4.10 | Pass | AC3.3.1, AC3.3.2, AC3.3.3, AC3.3.4, AC3.3.5, AC3.3.7, AC3.3.6 |
| FR5.1 | Pass | AC1.1.1, AC1.1.2, AC1.1.3, AC1.1.4, AC1.1.5, AC1.1.6, AC1.1.7 |
| FR5.2 | Pass | AC3.2.1, AC3.2.2, AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.6, AC3.2.7 |
| FR5.3 | Pass | AC3.2.1, AC3.2.2, AC3.2.3, AC3.2.4, AC3.2.5, AC3.2.6, AC3.2.7 |
| FR5.4 | Pass | AC3.1.1, AC3.1.2, AC3.1.3, AC3.1.4, AC3.1.5 |
| FR5.5 | Pass | AC3.1.1, AC3.1.2, AC3.1.3, AC3.1.4, AC3.1.5 |
| FR5.6 | Pass | AC2.4.1, AC2.4.2, AC2.4.3, AC2.4.4, AC2.4.5 |
| FR5.7 | Pass | AC2.4.1, AC2.4.2, AC2.4.3, AC2.4.4, AC2.4.5 |
| FR5.8 | Pass | AC2.4.1, AC2.4.2, AC2.4.3, AC2.4.4, AC2.4.5 |
| FR5.9 | Pass | AC2.4.1, AC2.4.2, AC2.4.3, AC2.4.4, AC2.4.5 |
| FR5.10 | Pass | AC2.4.1, AC2.4.2, AC2.4.3, AC2.4.4, AC2.4.5 |
| FR5.11 | Pass | AC4.1.1, AC4.1.2, AC4.1.3, AC4.1.4 |
| FR5.12 | Pass | AC3.1.1, AC3.1.2, AC3.1.3, AC3.1.4, AC3.1.5 |
| FR5.13 | Pass | AC3.1.1, AC3.1.2, AC3.1.3, AC3.1.4, AC3.1.5 |
| FR6.1 | Pass | AC4.1.1, AC4.1.2, AC4.1.3, AC4.1.4 |
| FR6.2 | Pass | AC4.2.1, AC4.2.2, AC4.2.3, AC4.2.4, AC4.2.5 |
| FR6.3 | Pass | AC4.2.1, AC4.2.2, AC4.2.3, AC4.2.4, AC4.2.5 |
| FR6.4 | Pass | AC4.2.1, AC4.2.2, AC4.2.3, AC4.2.4, AC4.2.5 |
| FR6.5 | Pass | AC4.2.1, AC4.2.2, AC4.2.3, AC4.2.4, AC4.2.5 |
| FR7.1 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7 |
| FR7.2 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7 |
| FR7.3 | Pass | AC2.6.1, AC2.6.2, AC2.6.3, AC2.6.4, AC2.6.5, AC2.6.7, AC2.6.6, AC2.7.1, AC2.7.2, AC2.7.3, AC2.7.4, AC2.8.1, AC2.8.2, AC2.8.3, AC2.8.4, AC2.8.5, AC2.8.6 |
| FR7.4 | Pass | AC2.5.1, AC2.5.2, AC2.5.3, AC2.5.4, AC2.5.5, AC2.5.6, AC2.5.7 |
| FR7.5 | Pass | AC2.6.1, AC2.6.2, AC2.6.3, AC2.6.4, AC2.6.5, AC2.6.7, AC2.6.6 |
| FR7.6 | Pass | AC2.9.1, AC2.9.2, AC2.9.3 |
| FR7.7 | Pass | AC2.9.1, AC2.9.2, AC2.9.3 |
| FR8.1 | Pass | AC6.1.1, AC6.1.2, AC6.1.3, AC6.1.4, AC6.1.5, AC6.1.6 |
| FR8.2 | Pass | AC6.1.1, AC6.1.2, AC6.1.3, AC6.1.4, AC6.1.5, AC6.1.6 |
| FR8.3 | Pass | AC6.1.1, AC6.1.2, AC6.1.3, AC6.1.4, AC6.1.5, AC6.1.6 |
| FR8.4 | Pass | AC6.1.1, AC6.1.2, AC6.1.3, AC6.1.4, AC6.1.5, AC6.1.6 |
| FR8.5 | Pass | AC6.2.1, AC6.2.2, AC6.2.3, AC6.2.4, AC6.2.5, AC6.2.6, AC6.2.7 |
| FR8.6 | Pass | AC6.2.1, AC6.2.2, AC6.2.3, AC6.2.4, AC6.2.5, AC6.2.6, AC6.2.7 |
| FR9.1 | Pass | AC5.1.1, AC5.1.2, AC5.1.3, AC5.1.4 |
| FR9.2 | Pass | AC5.2.1, AC5.2.2, AC5.2.3, AC5.2.4 |
| FR9.3 | Pass | AC5.2.1, AC5.2.2, AC5.2.3, AC5.2.4, AC5.3.1, AC5.3.2, AC5.3.3 |
| FR9.4 | Pass | AC5.4.1, AC5.4.2, AC5.4.3 |

## Acceptance Criteria

| ID | Verdict | Units and files |
| --- | --- | --- |
| AC1.1.1 | Pass | `u1-first-answers: internal/present/output_test.go` |
| AC1.1.2 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC1.1.3 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC1.1.4 | Pass | `u1-first-answers: cmd/takebacks/main_test.go` |
| AC1.1.5 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC1.1.6 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC1.1.7 | Pass | `u1-first-answers: internal/present/output_test.go` |
| AC1.2.1 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC1.2.2 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC1.2.3 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC1.2.4 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC1.2.5 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC1.2.6 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC1.3.1 | Pass | `u1-first-answers: internal/shell/shell_test.go` |
| AC1.3.2 | Pass | `u1-first-answers: internal/engine/match_test.go` |
| AC1.3.3 | Pass | `u1-first-answers: internal/engine/match_test.go` |
| AC1.3.4 | Pass | `u1-first-answers: internal/shell/shell_test.go` |
| AC1.3.5 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.1.1 | Pass | `u1-first-answers: internal/present/output_test.go` |
| AC2.1.2 | Pass | `u1-first-answers: internal/engine/match_test.go` |
| AC2.1.3 | Pass | `u1-first-answers: internal/engine/match_test.go` |
| AC2.1.4 | Pass | `u1-first-answers: internal/engine/match_test.go` |
| AC2.1.5 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.2.1 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC2.2.2 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC2.2.3 | Pass | `u3-exact-answers: internal/engine/open_test.go` |
| AC2.2.4 | Pass | `u3-exact-answers: internal/engine/open_test.go` |
| AC2.2.5 | Pass | `u3-exact-answers: internal/engine/open_test.go` |
| AC2.2.6 | Pass | `u3-exact-answers: internal/engine/open_test.go` |
| AC2.2.7 | Pass | `u3-exact-answers: internal/engine/catalogue_test.go` |
| AC2.3.2 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC2.3.3 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC2.3.1 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC2.4.1 | Pass | `u1-first-answers: internal/present/output_test.go` |
| AC2.4.2 | Pass | `u1-first-answers: internal/present/output_test.go` |
| AC2.4.3 | Pass | `u1-first-answers: internal/present/present_test.go` |
| AC2.4.4 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC2.4.5 | Pass | `u1-first-answers: internal/present/output_test.go` |
| AC2.5.1 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.5.2 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.5.3 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.5.4 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.5.5 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC2.5.6 | Pass | `u1-first-answers: cmd/takebacks/main_test.go` |
| AC2.5.7 | Pass | `u1-first-answers: internal/rules/shipped_test.go` |
| AC2.6.1 | Pass | `u4-release-rules: internal/rules/shipped_test.go` |
| AC2.6.2 | Pass | `u4-release-rules: internal/rules/aws_cognito_idp_delete_user_pool.go` |
| AC2.6.3 | Pass | `u4-release-rules: internal/cli/release_cloud_test.go` |
| AC2.6.4 | Pass | `u4-release-rules: internal/rules/shipped_test.go` |
| AC2.6.5 | Pass | `u4-release-rules: internal/rules/aws_rds_delete_db_instance.go` |
| AC2.6.7 | Pass | `u4-release-rules: internal/rules/gcloud_projects_delete.go` |
| AC2.6.6 | Pass | `u4-release-rules: internal/rules/aws_dynamodb_delete_table.go` |
| AC2.7.1 | Pass | `u4-release-rules: internal/rules/shipped_test.go` |
| AC2.7.2 | Pass | `u4-release-rules: internal/rules/helm_uninstall.go` |
| AC2.7.3 | Pass | `u4-release-rules: internal/rules/terraform_state_rm.go` |
| AC2.7.4 | Pass | `u4-release-rules: internal/rules/shipped_test.go` |
| AC2.8.1 | Pass | `u4-release-rules: internal/rules/shipped_test.go` |
| AC2.8.2 | Pass | `u4-release-rules: internal/rules/shipped_all_test.go` |
| AC2.8.3 | Pass | `u4-release-rules: internal/rules/git_reset.go` |
| AC2.8.4 | Pass | `u4-release-rules: internal/rules/shipped_test.go` |
| AC2.8.5 | Pass | `u4-release-rules: internal/rules/rm.go` |
| AC2.8.6 | Pass | `u4-release-rules: internal/cli/release_local_test.go` |
| AC2.9.1 | Pass | `u6-more-rules: internal/rules/railway.go` |
| AC2.9.2 | Pass | `u6-more-rules: internal/rules/shipped_test.go` |
| AC2.9.3 | Pass | `u6-more-rules: internal/cli/release_azure_railway_test.go` |
| AC3.1.1 | Pass | `u1-first-answers: internal/engine/paste_test.go` |
| AC3.1.2 | Pass | `u1-first-answers: internal/engine/paste_test.go` |
| AC3.1.3 | Pass | `u3-exact-answers: internal/engine/fill_test.go` |
| AC3.1.4 | Pass | `u1-first-answers: internal/engine/match_test.go` |
| AC3.1.5 | Pass | `u1-first-answers: internal/safe/safe_test.go` |
| AC3.2.1 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC3.2.2 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC3.2.3 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC3.2.4 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC3.2.5 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC3.2.6 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC3.2.7 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC3.3.1 | Pass | `u1-first-answers: internal/cli/ran_test.go` |
| AC3.3.2 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC3.3.3 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC3.3.4 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC3.3.5 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC3.3.7 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC3.3.6 | Pass | `u3-exact-answers: internal/engine/possible_test.go` |
| AC3.4.1 | Pass | `u3-exact-answers: internal/present/exact_test.go` |
| AC3.4.2 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC3.4.3 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC3.4.4 | Pass | `u1-first-answers: internal/engine/decide_test.go` |
| AC4.1.1 | Pass | `u1-first-answers: internal/cli/run_test.go`, `u3-exact-answers: internal/cli/run_test.go` |
| AC4.1.2 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC4.1.3 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC4.1.4 | Pass | `u1-first-answers: internal/cli/fuzz_test.go` |
| AC4.2.1 | Pass | `u3-exact-answers: internal/present/json_test.go` |
| AC4.2.2 | Pass | `u3-exact-answers: internal/present/json_test.go` |
| AC4.2.3 | Pass | `u3-exact-answers: internal/present/json_test.go` |
| AC4.2.4 | Pass | `u3-exact-answers: internal/present/json_test.go` |
| AC4.2.5 | Pass | `u3-exact-answers: internal/present/json_test.go` |
| AC4.3.1 | Pass | `u1-first-answers: cmd/takebacks/touches_test.go` |
| AC4.3.2 | Pass | `u1-first-answers: cmd/takebacks/touches_test.go` |
| AC4.3.3 | Pass | `u1-first-answers: cmd/takebacks/speed_test.go` |
| AC4.3.4 | Pass | `u1-first-answers: internal/cli/run_test.go` |
| AC5.1.1 | Pass | `u5-release: .github/workflows/release.yml` |
| AC5.1.2 | Pass | `u5-release: .github/workflows/publish.yml` |
| AC5.1.3 | Pass | `u5-release: .github/scripts/build-release.sh` |
| AC5.1.4 | Pass | `u1-first-answers: .github/workflows/checks.yml`, `u5-release: .github/workflows/checks.yml` |
| AC5.2.1 | Pass | `u5-release: internal/cli/readme_test.go` |
| AC5.2.2 | Pass | `u1-first-answers: internal/cli/run_test.go`, `u5-release: internal/cli/run_test.go` |
| AC5.2.3 | Pass | `u1-first-answers: internal/cli/run_test.go`, `u5-release: internal/cli/run_test.go` |
| AC5.2.4 | Pass | `u1-first-answers: internal/present/output_test.go`, `u5-release: internal/present/output_test.go` |
| AC5.3.1 | Pass | `u1-first-answers: internal/present/output_test.go`, `u5-release: internal/present/present_test.go` |
| AC5.3.2 | Pass | `u5-release: internal/cli/readme_test.go` |
| AC5.3.3 | Pass | `u1-first-answers: internal/cli/run_test.go`, `u5-release: internal/cli/run_test.go` |
| AC5.4.1 | Pass | `u6-more-rules: internal/cli/list_test.go` |
| AC5.4.2 | Pass | `u6-more-rules: internal/cli/list_test.go` |
| AC5.4.3 | Pass | `u6-more-rules: cmd/takebacks/touches_test.go` |
| AC6.1.1 | Pass | `u2-quote-check: internal/quotecheck/text/text.go` |
| AC6.1.2 | Pass | `u2-quote-check: internal/quotecheck/text/text.go` |
| AC6.1.3 | Pass | `u2-quote-check: internal/quotecheck/fetch/fetch.go` |
| AC6.1.4 | Pass | `u2-quote-check: internal/quotecheck/run.go` |
| AC6.1.5 | Pass | `u2-quote-check: internal/quotecheck/lines.go` |
| AC6.1.6 | Pass | `u2-quote-check: .github/workflows/quote-check.yml` |
| AC6.2.1 | Pass | `u5-release: .github/workflows/publish.yml` |
| AC6.2.2 | Pass | `u5-release: .github/workflows/publish.yml` |
| AC6.2.3 | Pass | `u5-release: .github/workflows/publish.yml` |
| AC6.2.4 | Pass | `u5-release: .github/scripts/build-release.sh` |
| AC6.2.5 | Pass | `u5-release: internal/checks/workflow_test.go` |
| AC6.2.6 | Pass | `u5-release: .github/scripts/try-release.sh` |
| AC6.2.7 | Pass | `u5-release: docs/releasing.md` |

## Non-Functional Requirements

| ID | Verdict | Detailed targets, by Unit |
| --- | --- | --- |
| NFR1 | Pass | `u1-first-answers`: NFR1.1, NFR1.2, NFR1.3, NFR1.4; `u3-exact-answers`: NFR1.1, NFR1.4, NFR1.5, NFR1.6, NFR1.7, NFR1.3, NFR1.8; `u4-release-rules`: NFR1.8, NFR1.9, NFR1.1; `u6-more-rules`: NFR1.10, NFR1.9 |
| NFR2 | Pass | `u1-first-answers`: NFR2.1, NFR2.2, NFR2.3, NFR2.4; `u2-quote-check`: NFR2.5, NFR2.6, NFR2.1; `u3-exact-answers`: NFR2.7, NFR2.9, NFR2.8, NFR2.1, NFR2.2, NFR2.3; `u4-release-rules`: NFR2.7, NFR2.9, NFR2.10, NFR2.11, NFR2.1; `u6-more-rules`: NFR2.10, NFR2.11, NFR2.12, NFR2.13 |
| NFR3 | Pass | `u1-first-answers`: NFR3.1, NFR3.2; `u2-quote-check`: NFR3.4; `u3-exact-answers`: NFR3.5; `u4-release-rules`: NFR3.6; `u5-release`: NFR3.7; `u6-more-rules`: NFR3.8, NFR3.9, NFR3.6 |
| NFR4 | Pass | `u1-first-answers`: NFR4.6, NFR4.1, NFR4.2, NFR4.3, NFR4.5, NFR4.4; `u2-quote-check`: NFR4.7, NFR4.8, NFR4.9, NFR4.10, NFR4.11, NFR4.12, NFR4.13, NFR4.14; `u3-exact-answers`: NFR4.18, NFR4.19, NFR4.20, NFR4.1, NFR4.3, NFR4.4, NFR4.15, NFR4.16, NFR4.17; `u4-release-rules`: NFR4.21, NFR4.22; `u6-more-rules`: NFR4.23, NFR4.24, NFR4.22 |
| NFR5 | Pass | `u1-first-answers`: NFR5.1, NFR5.2, NFR5.3; `u3-exact-answers`: NFR5.4, NFR5.6, NFR5.5, NFR5.1, NFR5.2; `u4-release-rules`: NFR5.1, NFR5.6, NFR5.7, NFR5.8, NFR5.9, NFR5.10, NFR5.11, NFR5.12, NFR5.4; `u5-release`: NFR5.13; `u6-more-rules`: NFR5.7, NFR5.12, NFR5.14, NFR5.15, NFR5.16, NFR5.4, NFR5.8 |
| NFR6 | Pass | `u1-first-answers`: NFR6.3, NFR6.1, NFR6.2; `u2-quote-check`: NFR6.4, NFR6.5; `u3-exact-answers`: NFR6.3, NFR6.6, NFR6.7; `u4-release-rules`: NFR6.8, NFR6.9; `u5-release`: NFR6.10; `u6-more-rules`: NFR6.12, NFR6.11 |
| NFR7 | Pass | `u1-first-answers`: NFR7.1, NFR7.2; `u2-quote-check`: NFR7.3; `u3-exact-answers`: NFR7.4, NFR7.1, NFR7.2; `u4-release-rules`: NFR7.5, NFR7.2; `u5-release`: NFR7.6; `u6-more-rules`: NFR7.5, NFR7.7 |
| NFR8 | Pass | `u1-first-answers`: NFR8.1, NFR8.2; `u2-quote-check`: NFR8.3; `u3-exact-answers`: NFR8.4; `u4-release-rules`: NFR8.5; `u5-release`: NFR8.6, NFR8.7; `u6-more-rules`: NFR8.8 |
| NFR9 | Pass | `u1-first-answers`: NFR9.1, NFR9.2; `u2-quote-check`: NFR9.6, NFR9.7, NFR9.8; `u3-exact-answers`: NFR9.10, NFR9.11, NFR9.12, NFR9.1, NFR9.9, NFR9.13; `u4-release-rules`: NFR9.14, NFR9.15, NFR9.16, NFR9.17; `u5-release`: NFR9.18, NFR9.19; `u6-more-rules`: NFR9.15, NFR9.16, NFR9.20, NFR9.21 |
| NFR10 | Pass | `u1-first-answers`: NFR10.1, NFR10.2, NFR10.3; `u2-quote-check`: NFR10.6, NFR10.7, NFR10.4, NFR10.5, NFR10.1, NFR10.2; `u3-exact-answers`: NFR10.1, NFR10.3; `u5-release`: NFR10.8, NFR10.9, NFR10.10, NFR10.11, NFR10.17, NFR10.12, NFR10.13, NFR10.14, NFR10.15, NFR10.1, NFR10.16 |

## Uncovered Elements

None.

## Based On

The `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of all six Units, each in `<unit>/code-generation/`.
