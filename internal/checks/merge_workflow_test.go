package checks

import (
	"slices"
	"strings"
	"testing"
)

const mergeFile = "dependabot-auto-merge.yml"

// mergeWorkflow is the whole workflow, without its comments. It may write, so
// each line of it counts.
const mergeWorkflow = `name: dependabot-auto-merge

on:
  workflow_run:
    workflows: [checks]
    types: [completed]

permissions:
  contents: read

defaults:
  run:
    shell: bash

jobs:
  merge:
    if: >-
      github.event.workflow_run.event == 'pull_request' &&
      github.event.workflow_run.conclusion == 'success' &&
      startsWith(github.event.workflow_run.head_branch, 'dependabot/') &&
      github.event.workflow_run.actor.login == 'dependabot[bot]'
    runs-on: ubuntu-26.04
    timeout-minutes: 5
    permissions:
      contents: write
      pull-requests: write
    steps:
      - name: Merge the commit that was checked
        env:
          GH_TOKEN: ${{ github.token }}
          GH_REPO: ${{ github.repository }}
          COMMIT: ${{ github.event.workflow_run.head_sha }}
          HEAD_BRANCH: ${{ github.event.workflow_run.head_branch }}
        run: |
          set -euo pipefail
          skip() { echo "Not merging: $1"; exit 0; }
          number=$(gh api "repos/$GH_REPO/commits/$COMMIT/pulls" --jq '[.[] | select(.state == "open" and .user.login == "dependabot[bot]")][0].number // empty')
          [[ -n "$number" ]] || skip "no open pull request from Dependabot has this commit"
          [[ "$(gh api "repos/$GH_REPO/pulls/$number" --jq .head.sha)" == "$COMMIT" ]] || skip "there is a newer commit"
          signed=$(gh api --paginate "repos/$GH_REPO/pulls/$number/commits" | jq -s 'add | all(.[]; .author.login == "dependabot[bot]" and .commit.verification.verified)')
          [[ "$signed" == true ]] || skip "Dependabot did not sign every commit"
          gh pr merge "$number" --squash --match-head-commit "$COMMIT"
          gh api --silent -X DELETE "repos/$GH_REPO/git/refs/heads/$HEAD_BRANCH" || echo "::warning::could not delete $HEAD_BRANCH"
`

func mergeWorkflowProblems(workflow string) []string {
	return append(problemsOfEveryWorkflow(mergeFile, workflow), otherText(workflow, mergeWorkflow)...)
}

func TestTheWorkflowThatMerges(t *testing.T) {
	for _, problem := range mergeWorkflowProblems(read(t, ".github/workflows/"+mergeFile)) {
		t.Error(problem)
	}
}

func TestABrokenMergeIsFound(t *testing.T) {
	const (
		step  = "      - name: Merge the commit that was checked\n"
		other = "another text"
	)
	workflow := read(t, ".github/workflows/"+mergeFile)
	for _, test := range []struct{ what, old, new, want string }{
		{"a merge after a failed check", "      github.event.workflow_run.conclusion == 'success' &&\n", "", other},
		{"a merge for anybody", " &&\n      github.event.workflow_run.actor.login == 'dependabot[bot]'\n", "\n", other},
		{"a merge after another workflow", "workflows: [checks]", "workflows: [quote-check]", other},
		{"a commit that was not checked", ` --match-head-commit "$COMMIT"`, "", other},
		{"a commit that is not from Dependabot", `          [[ "$signed" == true ]] || skip "Dependabot did not sign every commit"` + "\n", "", other},
		{"the right to write for all jobs", "  contents: read\n", "  contents: write\n", "other permissions"},
		{"one more right", "      pull-requests: write\n", "      pull-requests: write\n      packages: write\n", "other permissions"},
		{"foreign code next to the right to write", step, "      - uses: actions/checkout@0000000000000000000000000000000000000000 # v7.0.1\n        with:\n          persist-credentials: false\n" + step, "merge may write and uses actions/checkout"},
		{"our code next to the right to write", step, "      - run: go run ./cmd/takebacks\n" + step, "merge may write and runs our code"},
		{"a value inside a command", `"$number" --squash`, "${{ github.event.workflow_run.head_branch }} --squash", "a value inside a command"},
	} {
		if strings.Count(workflow, test.old) != 1 {
			t.Errorf("%s: %q is not once in the file", test.what, test.old)
			continue
		}
		found := mergeWorkflowProblems(strings.Replace(workflow, test.old, test.new, 1))
		if !slices.ContainsFunc(found, func(problem string) bool { return strings.Contains(problem, test.want) }) {
			t.Errorf("%s: got %q, want %q", test.what, found, test.want)
		}
	}
}
