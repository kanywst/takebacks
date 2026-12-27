package checks

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// quoteWorkflow is the whole workflow of the quote check, without its comments
// and without the versions of the actions. So nothing can be added to it that
// hides a failure, and no step can be left out.
const quoteWorkflow = `name: quote-check

on:
  schedule:
    - cron: "17 4 * * 1"
  workflow_dispatch:
    inputs:
      ref:
        description: Commit, tag or branch to check. Empty for the commit of the run
        type: string
        required: false
  workflow_call:
    inputs:
      ref:
        description: Commit, tag or branch to check. Empty for the commit of the run
        type: string
        required: false

permissions:
  contents: read

defaults:
  run:
    shell: bash

jobs:
  quotes:
    runs-on: ubuntu-26.04
    timeout-minutes: 30
    steps:
      - uses: actions/checkout
        with:
          ref: ${{ inputs.ref }}
          persist-credentials: false
      - uses: actions/setup-go
        with:
          go-version-file: go.mod
          cache: false
      - name: The commit that is checked
        run: git rev-parse HEAD
      - name: Build the check
        run: go build -o quotecheck ./cmd/quotecheck
      - name: Look up every quote
        run: ./quotecheck
`

var versionOfAction = regexp.MustCompile(`(?m)^( *- uses: [\w./-]+)@.*$`)

// quoteWorkflowProblems compares the file with the text above, and its versions
// with those of the other workflow.
func quoteWorkflowProblems(workflow, checks string) []string {
	found := append(problemsOfEveryWorkflow("quote-check.yml", workflow), otherText(workflow, quoteWorkflow)...)
	for line := range strings.Lines(workflow) {
		if strings.Contains(line, "uses:") && !strings.Contains(checks, line) {
			found = append(found, "another version than in checks.yml: "+strings.TrimSpace(line))
		}
	}
	return found
}

// otherText gives the first line that is not as in the wanted text. Comments and
// the versions of actions do not count.
func otherText(workflow, wanted string) []string {
	var lines []string
	for line := range strings.Lines(workflow) {
		if !strings.HasPrefix(strings.TrimSpace(line), "#") {
			lines = append(lines, line)
		}
	}
	want := slices.Collect(strings.Lines(wanted))
	got := slices.Collect(strings.Lines(versionOfAction.ReplaceAllString(strings.Join(lines, ""), "$1")))
	for i := range max(len(got), len(want)) {
		if i >= len(got) || i >= len(want) || got[i] != want[i] {
			return []string{"another text from line " + lineAt(got, i) + " on, and not " + lineAt(want, i)}
		}
	}
	return nil
}

func lineAt(lines []string, i int) string {
	if i >= len(lines) {
		return "(the end)"
	}
	return strings.TrimSpace(lines[i])
}

func TestTheFolderHasOnlyTheWorkflowsWithRules(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join(root, ".github/workflows"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if want := []string{"checks.yml", "publish.yml", "quote-check.yml", "release.yml"}; !slices.Equal(names, want) {
		t.Errorf("the folder has %q, and there are rules for %q", names, want)
	}
}

func TestTheWorkflowOfTheQuoteCheck(t *testing.T) {
	for _, problem := range quoteWorkflowProblems(read(t, ".github/workflows/quote-check.yml"), read(t, ".github/workflows/checks.yml")) {
		t.Error(problem)
	}
}

func TestABrokenQuoteCheckIsFound(t *testing.T) {
	const (
		look   = "        run: ./quotecheck\n"
		commit = "        run: git rev-parse HEAD\n"
		other  = "another text"
	)
	workflow, checks := read(t, ".github/workflows/quote-check.yml"), read(t, ".github/workflows/checks.yml")
	for _, test := range []struct{ what, old, new, want string }{
		{"a failure that does not count", look, look + "        continue-on-error: true\n", "the word continue-on-error"},
		{"the same for the job", "    timeout-minutes: 30\n", "    timeout-minutes: 30\n    continue-on-error: true\n", "the word continue-on-error"},
		{"a condition on the step", look, look + "        if: github.actor == 'octo'\n", other},
		{"a condition on an earlier step", commit, commit + "        if: always()\n", other},
		{"a condition on the job", "    timeout-minutes: 30\n", "    timeout-minutes: 30\n    if: github.actor == 'octo'\n", other},
		{"a failure that is hidden", look, "        run: ./quotecheck || true\n", other},
		{"a pipe", look, "        run: ./quotecheck | tee result.txt\n", other},
		{"go run, which changes the exit code", look, "        run: go run ./cmd/quotecheck\n", other},
		{"another shell", "    shell: bash\n", "    shell: sh\n", "the shell is not bash"},
		{"another shell for the step", look, look + "        shell: sh\n", other},
		{"another variable", look, look + "        env:\n          GODEBUG: x509ignoreCN=0\n", other},
		{"another time limit", "timeout-minutes: 30", "timeout-minutes: 300", other},
		{"no time limit", "    timeout-minutes: 30\n", "", "quotes has no time limit"},
		{"a full hour", `"17 4 * * 1"`, `"0 4 * * 1"`, other},
		{"no schedule", "  schedule:\n    - cron: \"17 4 * * 1\"\n", "", other},
		{"the commit that was asked for is left out", "          ref: ${{ inputs.ref }}\n", "", other},
		{"the commit of the event", commit, "        run: echo ${{ github.sha }}\n", other},
		{"the input inside a command", commit, "        run: git rev-parse ${{ inputs.ref }}\n", other},
		{"a login that stays", "          persist-credentials: false\n", "", "a checkout that keeps its login"},
		{"a cache", "          cache: false\n", "", "a cache"},
		{"a secret", look, look + "        env:\n          KEY: ${{ secrets.KEY }}\n", "the word secrets"},
		{"permission to write", "  contents: read\n", "  contents: write\n", "other permissions"},
		{"permissions of the job", "    timeout-minutes: 30\n", "    timeout-minutes: 30\n    permissions: write-all\n", "other permissions"},
		{"a version instead of a hash", "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", "actions/checkout@v7.0.1", "an action without a full hash"},
		{"another hash", "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1", "actions/checkout@0000000000000000000000000000000000000000", "another version than in checks.yml"},
		{"another step", look, look + "      - run: gh issue create\n", other},
		{"another job", look, look + "  more:\n    runs-on: ubuntu-26.04\n    timeout-minutes: 1\n", other},
		{"another trigger", "  workflow_dispatch:\n", "  pull_request:\n  workflow_dispatch:\n", other},
		{"a step that is left out", look, "", other},
	} {
		if strings.Count(workflow, test.old) != 1 {
			t.Errorf("%s: %q is not once in the file", test.what, test.old)
			continue
		}
		found := quoteWorkflowProblems(strings.Replace(workflow, test.old, test.new, 1), checks)
		if !slices.ContainsFunc(found, func(problem string) bool { return strings.Contains(problem, test.want) }) {
			t.Errorf("%s: got %q, want %q", test.what, found, test.want)
		}
	}
}
