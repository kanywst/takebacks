package checks

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

const (
	root    = "../.."
	lastJob = "all-checks"
	// Written in two parts, so that this file does not look like a marked test.
	runnerVariable = "TAKEBACKS_" + "RUNNER_TESTS"
)

// The files have one entry per line, so that they can be read without a library.
const triggers = `  pull_request:
  push:
    branches: [main]
    paths-ignore: ["aidlc/**"]
  workflow_dispatch:
  workflow_call:`

// The number of a run is not enough here: a workflow that calls this one gives it
// its own number, and that could be the number of another run.
const parallelRuns = `  group: checks-${{ github.event_name == 'pull_request' && format('pull-request-{0}', github.event.number) || github.event_name == 'push' && 'main' || format('run-{0}', github.run_id) }}
  cancel-in-progress: true`

// releaseTrial stands in the job build. So a broken script shows in a pull request
// and not at a release.
const releaseTrial = `      - name: Build a release twice, with the same result, and try it
        run: |
          .github/scripts/build-release.sh v0.0.0 files
          sleep 2
          .github/scripts/build-release.sh v0.0.0 again
          diff --recursive files again
          mkdir unpacked
          tar -xzf files/takebacks_0.0.0_linux_amd64.tar.gz -C unpacked
          .github/scripts/try-release.sh unpacked/takebacks v0.0.0`

var (
	pinnedAction = regexp.MustCompile(`^(- )?uses: [\w./-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+$`)
	exactGo      = regexp.MustCompile(`(?m)^toolchain go\d+\.\d+\.\d+$`)
	dependency   = regexp.MustCompile(`(?m)^\s*(require|replace|tool)\b`)
	exactStrace  = regexp.MustCompile(`apt-get install --yes strace=\d[\w.+-]*-\w+$`)
	condition    = regexp.MustCompile(`^(- )?["']?if["']?\s*:`)
	usesGo       = regexp.MustCompile(`\bgo (build|install|run|test|tool|vet)\b|\bgofmt\b|/golangci-lint-action@`)
	timeLimit    = regexp.MustCompile(`^    timeout-minutes: [1-9]\d?$`)
	ruleOff      = regexp.MustCompile(`<!--\s*markdownlint-(disable|configure)`)
)

// checkFiles is everything that decides how a change is checked.
type checkFiles struct {
	workflow, module, linter string
	marked                   []string // the tests that ask for the variable
	random                   []string // package and name of each random input test
}

// block gives the lines that are further to the right than the header above them.
func block(text, header string) []string {
	var found []string
	inside := false
	for line := range strings.SplitSeq(text, "\n") {
		content := strings.TrimSpace(line)
		switch {
		case line == header:
			inside = true
		case !inside || content == "" || content[0] == '#':
		case indent(line) <= indent(header):
			return found
		default:
			found = append(found, line)
		}
	}
	return found
}

func indent(line string) int { return len(line) - len(strings.TrimLeft(line, " ")) }

func jobs(workflow string) []string {
	var names []string
	for _, line := range block(workflow, "jobs:") {
		if indent(line) == 2 {
			name, _, _ := strings.Cut(strings.TrimSpace(line), ":")
			names = append(names, name)
		}
	}
	return names
}

// These are the only exceptions from the rules for every workflow, each for one job
// of one file. GitHub allows no time limit for a job that calls a workflow, and
// the jobs of the called file have their own.
var (
	mayWrite = map[string][]string{
		"release.yml": {"version", "draft"},
		"publish.yml": {"find", "publish"},
		mergeFile:     {"merge"},
	}
	// The other jobs that may write get only the first of these.
	mergeRights = []string{"      contents: write", "      pull-requests: write"}
	mayCall     = map[string]map[string]string{
		"release.yml": {
			"checks": "uses: ./.github/workflows/checks.yml",
			"quotes": "uses: ./.github/workflows/quote-check.yml",
		},
		"publish.yml": {"quotes": "uses: ./.github/workflows/quote-check.yml"},
	}
)

// problemsOfEveryWorkflow has the rules that hold for each file in the folder.
func problemsOfEveryWorkflow(name, workflow string) []string {
	var found []string
	report := func(format string, values ...any) { found = append(found, fmt.Sprintf(format, values...)) }

	for _, word := range []string{"latest", "stable", "secrets", "continue-on-error", "GOTOOLCHAIN", "actions/cache"} {
		if strings.Contains(strings.ToLower(workflow), strings.ToLower(word)) {
			report("the word %s", word)
		}
	}
	if !slices.Equal(block(workflow, "defaults:"), []string{"  run:", "    shell: bash"}) {
		report("the shell is not bash")
	}
	permissions, calls := 1, 0 // the ones that are allowed
	for _, job := range jobs(workflow) {
		lines := block(workflow, "  "+job+":")
		text := strings.Join(lines, "\n")
		called, isCall := mayCall[name][job]
		switch {
		case isCall && slices.Contains(lines, "    "+called):
			calls++
		case !slices.ContainsFunc(lines, timeLimit.MatchString):
			report("%s has no time limit", job)
		}
		rights := mergeRights[:1]
		if name == mergeFile {
			rights = mergeRights
		}
		if slices.Contains(mayWrite[name], job) && slices.Equal(block(text, "    permissions:"), rights) {
			permissions++
			for action := range countActions(text) {
				if action != "actions/download-artifact" {
					report("%s may write and uses %s", job, action)
				}
			}
			if usesGo.MatchString(text) || strings.Contains(text, "scripts/") {
				report("%s may write and runs our code", job)
			}
		}
	}
	if got := block(workflow, "permissions:"); strings.Count(workflow, "permissions") != permissions || !slices.Equal(got, []string{"  contents: read"}) {
		report("other permissions: %q", got)
	}

	lines := map[string]int{}
	command := -1 // how far to the right the command starts that a line belongs to
	for line := range strings.SplitSeq(workflow, "\n") {
		start := indent(line)
		line = strings.TrimSpace(line)
		lines[line]++
		if line != "" && start <= command {
			command = -1
		}
		if entry, isFirst := strings.CutPrefix(line, "- "); strings.HasPrefix(entry, "run:") {
			command = start
			if isFirst {
				command += 2
			}
		}
		if command >= 0 && strings.Contains(line, "${{") {
			report("a value inside a command: %s", line)
		}
		switch {
		case !strings.Contains(line, "uses:") || pinnedAction.MatchString(line):
		case calls > 0 && slices.Contains(slices.Collect(maps.Values(mayCall[name])), line):
			calls--
		default:
			report("an action without a full hash: %s", line)
		}
		if strings.Contains(line, "go-version") && line != "go-version-file: go.mod" {
			report("a Go version that is not from go.mod: %s", line)
		}
	}
	if actions := countActions(workflow); actions["actions/checkout"] != lines["persist-credentials: false"] {
		report("a checkout that keeps its login")
	} else if goCount := actions["actions/setup-go"]; (goCount == 0 && name != mergeFile) || goCount != lines["go-version-file: go.mod"] {
		report("actions/setup-go without an exact version")
	} else if goCount != lines["cache: false"] {
		report("a cache")
	}
	return found
}

func countActions(workflow string) map[string]int {
	count := map[string]int{}
	for line := range strings.SplitSeq(workflow, "\n") {
		if _, action, ok := strings.Cut(line, "uses: "); ok {
			action, _, _ = strings.Cut(action, "@")
			count[action]++
		}
	}
	return count
}

// pinned gives the action as the workflow names it, with its hash and its version.
// So an update of the action does not break the tests of broken files.
func pinned(t *testing.T, workflow, action string) string {
	t.Helper()
	found := regexp.MustCompile(regexp.QuoteMeta(action) + `@[0-9a-f]{40} # v\d+\.\d+\.\d+`).FindString(workflow)
	if found == "" {
		t.Fatalf("%s is not in the file", action)
	}
	return found
}

func (c checkFiles) problems() []string {
	found := problemsOfEveryWorkflow("checks.yml", c.workflow)
	report := func(format string, values ...any) { found = append(found, fmt.Sprintf(format, values...)) }

	if got := strings.Join(block(c.workflow, "on:"), "\n"); got != triggers {
		report("other triggers: %q", got)
	}
	if got := strings.Join(block(c.workflow, "concurrency:"), "\n"); got != parallelRuns {
		report("other rules for parallel runs: %q", got)
	}
	if !strings.HasSuffix(strings.Join(block(c.workflow, "  build:"), "\n"), "\n"+releaseTrial) {
		report("no release is built and tried")
	}

	c.versions(report)
	c.jobs(report)
	c.names(report)

	if !exactGo.MatchString(c.module) {
		report("no exact Go version")
	}
	if dependency.MatchString(c.module) {
		report("a dependency")
	}
	if !slices.Contains(block(c.linter, "  enable:"), "    - nolintlint") {
		report("nolintlint is off")
	}
	if got := block(c.linter, "    nolintlint:"); !slices.Equal(got, []string{"      require-explanation: true", "      require-specific: true"}) {
		report("nolintlint asks for something else: %q", got)
	}
	return found
}

// versions looks at what only this workflow installs.
func (c checkFiles) versions(report func(string, ...any)) {
	uses := countActions(c.workflow)
	fixed := map[string]int{}
	straceAt := 0
	for line := range strings.SplitSeq(c.workflow, "\n") {
		line = strings.TrimSpace(line)
		key, value, _ := strings.Cut(line, ": ")
		switch {
		case strings.Contains(line, "node-version"):
			if key == "node-version" && isExact(value) {
				fixed["actions/setup-node"]++
			}
		case key == "version":
			if version, ok := strings.CutPrefix(value, "v"); ok && isExact(version) {
				fixed["golangci/golangci-lint-action"]++
			}
		case strings.Contains(line, "apt-get install"):
			if !exactStrace.MatchString(line) {
				report("a package without an exact version: %s", line)
			}
			straceAt++
		}
	}
	for _, action := range []string{"actions/setup-node", "golangci/golangci-lint-action"} {
		if uses[action] == 0 || uses[action] != fixed[action] {
			report("%s without an exact version", action)
		}
	}
	if straceAt == 0 {
		report("strace is not installed")
	}
	for tool, sign := range map[string]string{"govulncheck": "@v", "markdownlint-cli2": "@"} {
		mentions := regexp.MustCompile(tool+`\S*`).FindAllString(c.workflow, -1)
		for _, mention := range mentions {
			if version, ok := strings.CutPrefix(mention, tool+sign); !ok || !isExact(version) {
				report("%s without an exact version", mention)
			}
		}
		if len(mentions) == 0 {
			report("%s is missing", tool)
		}
	}
}

// isExact is true for three numbers and nothing else.
func isExact(version string) bool {
	numbers := strings.Split(version, ".")
	for _, number := range numbers {
		if _, err := strconv.ParseUint(number, 10, 32); err != nil {
			return false
		}
	}
	return len(numbers) == 3
}

func (c checkFiles) jobs(report func(string, ...any)) {
	all := jobs(c.workflow)
	conditions := map[string][]string{}
	for _, job := range all {
		lines := block(c.workflow, "  "+job+":")
		text := strings.Join(lines, "\n")
		if usesGo.MatchString(text) && !strings.Contains(text, "uses: actions/setup-go@") {
			report("%s uses the Go of the runner", job)
		}
		if strings.Contains(text, "npx ") && !strings.Contains(text, "uses: actions/setup-node@") {
			report("%s uses the Node of the runner", job)
		}
		for _, line := range lines {
			if condition.MatchString(strings.TrimSpace(line)) {
				conditions[job] = append(conditions[job], line)
			}
		}
	}
	last := block(c.workflow, "  "+lastJob+":")
	if !slices.Equal(conditions[lastJob], []string{"    if: always()"}) {
		report("%s does not always run", lastJob)
	}
	for job, lines := range conditions {
		if job != lastJob && (job != "random-input" || !slices.Equal(lines, []string{"        if: failure()"})) {
			report("a condition in %s: %q", job, lines)
		}
	}
	others := slices.DeleteFunc(slices.Clone(all), func(job string) bool { return job == lastJob })
	if !slices.Contains(last, "    needs: ["+strings.Join(others, ", ")+"]") {
		report("%s does not wait for all of %q", lastJob, others)
	}
	success := strings.TrimSpace(strings.Repeat("success ", len(others)))
	if !slices.Contains(last, "          RESULTS: ${{ join(needs.*.result, ' ') }}") || !slices.Contains(last, `        run: test "$RESULTS" = "`+success+`"`) {
		report("%s does not ask for %d times success", lastJob, len(others))
	}
}

// names compares the tests that the workflow names with the ones in the code.
func (c checkFiles) names(report func(string, ...any)) {
	var marked, random []string
	for line := range strings.SplitSeq(c.workflow, "\n") {
		if names, ok := strings.CutPrefix(strings.TrimSpace(line), "NAMES: "); ok {
			marked = append(marked, strings.Fields(names)...)
		}
	}
	for _, line := range block(c.workflow, "          FUZZ_TESTS: |-") {
		random = append(random, strings.TrimSpace(line))
	}
	slices.Sort(marked)
	slices.Sort(random)
	if !slices.Equal(marked, c.marked) {
		report("marked tests: the workflow names %q, the code has %q", marked, c.marked)
	}
	if !slices.Equal(random, c.random) {
		report("random input tests: the workflow names %q, the code has %q", random, c.random)
	}
}

// readTests collects the marked tests and the random input tests from the code.
// The variable may stand only in a test itself, because otherwise a test that
// asks for it could not be found.
func readTests(t *testing.T, root string) (marked, random, hidden []string) {
	t.Helper()
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && slices.Contains([]string{".git", ".claude", "aidlc", "testdata"}, entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		inside, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		inside = filepath.ToSlash(inside)
		isTests := strings.HasSuffix(name, "_test.go")
		for _, declaration := range file.Decls {
			function, isFunction := declaration.(*ast.FuncDecl)
			switch {
			case isFunction && isTests && strings.HasPrefix(function.Name.Name, "Fuzz"):
				random = append(random, "./"+path.Dir(inside)+" "+function.Name.Name)
			case !asks(declaration):
			case isFunction && isTests && strings.HasPrefix(function.Name.Name, "Test"):
				marked = append(marked, function.Name.Name)
			default:
				hidden = append(hidden, inside)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(marked)
	slices.Sort(random)
	return marked, random, hidden
}

func asks(declaration ast.Decl) bool {
	found := false
	ast.Inspect(declaration, func(node ast.Node) bool {
		if literal, ok := node.(*ast.BasicLit); ok && strings.Contains(literal.Value, runnerVariable) {
			found = true
		}
		return true
	})
	return found
}

func read(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func readCheckFiles(t *testing.T) checkFiles {
	t.Helper()
	marked, random, _ := readTests(t, root)
	return checkFiles{
		workflow: read(t, ".github/workflows/checks.yml"),
		module:   read(t, "go.mod"),
		linter:   read(t, ".golangci.yml"),
		marked:   marked,
		random:   random,
	}
}

func TestChecksAreFixedAndComplete(t *testing.T) {
	for _, problem := range readCheckFiles(t).problems() {
		t.Error(problem)
	}
}

func TestBrokenChecksAreFound(t *testing.T) {
	const (
		workflow = "workflow"
		module   = "go.mod"
		linter   = "linter"
	)
	checkout := pinned(t, readCheckFiles(t).workflow, "actions/checkout")
	for _, test := range []struct{ what, file, old, new, want string }{
		{"a version instead of a hash", workflow, checkout, "actions/checkout@v7.0.1", "an action without a full hash"},
		{"a short hash", workflow, checkout, "actions/checkout@3d3c42e", "an action without a full hash"},
		{"a runner without a version", workflow, "runs-on: ubuntu-26.04", "runs-on: ubuntu-latest", "the word latest"},
		{"another moving name", workflow, "node-version: 26.15.1", "node-version: stable", "the word stable"},
		{"two numbers", workflow, "version: v2.16.0", "version: v2.16", "golangci/golangci-lint-action without"},
		{"no version of the linter", workflow, "          version: v2.16.0\n", "", "golangci/golangci-lint-action without"},
		{"a range for Node", workflow, "node-version: 26.15.1", "node-version: ^26.15.1", "actions/setup-node without"},
		{"an x for Node", workflow, "node-version: 26.15.1", "node-version: 26.15.x", "actions/setup-node without"},
		{"a range for the Markdown linter", workflow, "markdownlint-cli2@0.25.0", "markdownlint-cli2@~0.25.0", "markdownlint-cli2@~0.25.0 without"},
		{"no version of the Markdown linter", workflow, "markdownlint-cli2@0.25.0", "markdownlint-cli2", "markdownlint-cli2 without"},
		{"no Markdown linter", workflow, "npx --yes markdownlint-cli2@0.25.0", "true", "markdownlint-cli2 is missing"},
		{"a star for govulncheck", workflow, "govulncheck@v1.11.0", "govulncheck@v1.*", "govulncheck@v1.* without"},
		{"strace without a version", workflow, "strace=6.19+ds-0ubuntu5", "strace", "a package without an exact version"},
		{"a range for strace", workflow, "strace=6.19+ds-0ubuntu5", "strace=6.19*", "a package without an exact version"},
		{"no strace", workflow, "apt-get install", "apt-get show", "strace is not installed"},
		{"Go with two numbers", module, "toolchain go1.27.5", "toolchain go1.27", "no exact Go version"},
		{"no Go version for the checks", module, "toolchain go1.27.5", "", "no exact Go version"},
		{"a dependency", module, "toolchain go1.27.5", "toolchain go1.27.5\n\nrequire example.com/a v1.0.0", "a dependency"},
		{"Go named in the workflow", workflow, "go-version-file: go.mod", "go-version: 1.27.5", "a Go version that is not from go.mod"},
		{"Go set by the variable", workflow, "CGO_ENABLED: 0", "GOTOOLCHAIN: go1.27.4", "the word GOTOOLCHAIN"},
		{"a new job that is not waited for", workflow, "  all-checks:\n", "  another:\n    runs-on: ubuntu-26.04\n  all-checks:\n", "does not wait for all"},
		{"a job with the Go of the runner", workflow, "  all-checks:\n", "  another:\n    steps:\n      - run: go test ./...\n  all-checks:\n", "another uses the Go of the runner"},
		{"a job with the Node of the runner", workflow, "  all-checks:\n", "  another:\n    steps:\n      - run: npx x\n  all-checks:\n", "another uses the Node of the runner"},
		{"a last job that waits for less", workflow, "    needs: [tests, ", "    needs: [", "does not wait for all"},
		{"a last job that does not always run", workflow, "    if: always()\n", "", "does not always run"},
		{"a last job that is satisfied with less", workflow, `= "success success `, `= "success `, "does not ask for"},
		{"a last job that forgives", workflow, `test "$RESULTS" = "`, `true "$RESULTS" = "`, "does not ask for"},
		{"more permissions", workflow, "  contents: read\n", "  contents: read\n  packages: write\n", "other permissions"},
		{"permission to write", workflow, "  contents: read\n", "  contents: write\n", "other permissions"},
		{"permissions of a job", workflow, "  linters:\n", "  linters:\n    permissions: write-all\n", "other permissions"},
		{"permission to write for a job", workflow, "  linters:\n", "  linters:\n    permissions:\n      contents: write\n", "other permissions"},
		{"a call of another workflow", workflow, "  all-checks:\n", "  quotes:\n    uses: ./.github/workflows/quote-check.yml\n  all-checks:\n", "an action without a full hash"},
		{"a job that calls a workflow and may not", workflow, "  all-checks:\n", "  quotes:\n    uses: ./.github/workflows/quote-check.yml\n  all-checks:\n", "quotes has no time limit"},
		{"a value inside a command", workflow, "        run: go vet ./...\n", "        run: go vet ${{ github.ref }}\n", "a value inside a command"},
		{"a secret", workflow, "CGO_ENABLED: 0", "KEY: ${{ secrets.KEY }}", "the word secrets"},
		{"more rights for foreign code", workflow, "  pull_request:\n", "  pull_request_target:\n", "other triggers"},
		{"a pull request that is not checked", workflow, "  pull_request:\n", "  pull_request:\n    paths-ignore: [docs/**]\n", "other triggers"},
		{"another trigger", workflow, "  workflow_dispatch:\n", "  workflow_dispatch:\n  schedule:\n", "other triggers"},
		{"a failure that does not count", workflow, "    timeout-minutes: 10\n", "    timeout-minutes: 10\n    continue-on-error: true\n", "the word continue-on-error"},
		{"a job with a condition", workflow, "  linters:\n", "  linters:\n    if: github.actor == 'octo'\n", "a condition in linters"},
		{"a step with a condition", workflow, "      - name: gofmt\n", "      - name: gofmt\n        if: runner.os == 'Linux'\n", "a condition in linters"},
		{"a job without a time limit", workflow, "    timeout-minutes: 10\n", "", "tests has no time limit"},
		{"a login that stays", workflow, "          persist-credentials: false\n", "", "a checkout that keeps its login"},
		{"a cache", workflow, "          cache: false\n", "", "a cache"},
		{"another cache", workflow, "actions/checkout@", "actions/cache@", "the word actions/cache"},
		{"another shell", workflow, "    shell: bash\n", "    shell: sh\n", "the shell is not bash"},
		{"no release build", workflow, "\n" + releaseTrial + "\n", "\n", "no release is built and tried"},
		{"two release builds that are not compared", workflow, "          diff --recursive files again\n", "", "no release is built and tried"},
		{"a release that is not tried", workflow, "          .github/scripts/try-release.sh unpacked/takebacks v0.0.0\n", "", "no release is built and tried"},
		{"no other workflow can call it", workflow, "  workflow_call:\n", "", "other triggers"},
		{"two runs that share a number", workflow, "github.run_id", "github.run_number", "other rules for parallel runs"},
		{"nolintlint is off", linter, "    - nolintlint\n", "", "nolintlint is off"},
		{"a reason is not needed", linter, "require-explanation: true", "require-explanation: false", "nolintlint asks for something else"},
		{"the linter is not named", linter, "      require-specific: true\n", "", "nolintlint asks for something else"},
		{"a marked test is forgotten", workflow, "NAMES: TestTouchesNothing", "NAMES:", "marked tests"},
		{"a marked test that is not there", workflow, "TestSpeedOfAnswers", "TestSpeedOfAnswer", "marked tests"},
		{"a random input test is forgotten", workflow, "            ./internal/cli FuzzRan\n", "", "random input tests"},
		{"a random input test in another package", workflow, "./internal/cli FuzzRan", "./internal/safe FuzzRan", "random input tests"},
	} {
		files := readCheckFiles(t)
		text := map[string]*string{workflow: &files.workflow, module: &files.module, linter: &files.linter}[test.file]
		if !strings.Contains(*text, test.old) {
			t.Errorf("%s: %q is not in the file", test.what, test.old)
			continue
		}
		*text = strings.Replace(*text, test.old, test.new, 1)
		found := files.problems()
		if !slices.ContainsFunc(found, func(problem string) bool { return strings.Contains(problem, test.want) }) {
			t.Errorf("%s: got %q, want %q", test.what, found, test.want)
		}
	}
}

func TestEveryMarkedTestCanBeFound(t *testing.T) {
	if _, _, hidden := readTests(t, root); len(hidden) > 0 {
		t.Errorf("the variable stands outside a test in %q", hidden)
	}
	folder := t.TempDir()
	sample := "package a\n\nconst v = \"" + runnerVariable + "\"\n\nfunc TestA() { _ = \"" + runnerVariable + "\" }\n\nfunc TestB() {}\n\nfunc FuzzC() {}\n"
	if err := os.WriteFile(filepath.Join(folder, "a_test.go"), []byte(sample), 0o600); err != nil {
		t.Fatal(err)
	}
	marked, random, hidden := readTests(t, folder)
	if !slices.Equal(marked, []string{"TestA"}) || !slices.Equal(random, []string{"./. FuzzC"}) || !slices.Equal(hidden, []string{"a_test.go"}) {
		t.Errorf("got %q, %q and %q", marked, random, hidden)
	}
}

func TestNoMarkdownFileSwitchesOffARule(t *testing.T) {
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && slices.Contains([]string{".git", ".claude", "aidlc"}, entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || filepath.Ext(name) != ".md" {
			return nil
		}
		content, err := os.ReadFile(name)
		if ruleOff.Match(content) {
			t.Errorf("%s switches off a rule", name)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]bool{
		"<!-- markdownlint-disable MD013 -->": true, "<!--markdownlint-disable-next-line-->": true,
		"<!-- markdownlint-configure-file {} -->": true, "checked with `markdownlint-cli2`": false,
	} {
		if got := ruleOff.MatchString(text); got != want {
			t.Errorf("%s: got %v", text, got)
		}
	}
}
