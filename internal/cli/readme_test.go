package cli

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/rules"
)

// readmeExamples are the examples that the README has to show, one for each
// answer. The first lines are those of the stories.
var readmeExamples = map[string]string{
	"'gh repo archive octo/demo'": "YES no fixed end",
	"'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 2h": "UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)",
	"'git reset --hard HEAD~3'": "IF you had no uncommitted changes",
	"'rm -rf build'":            "NO dependable way back, only a chance to recover some of it",
	"'aws rds delete-db-instance --db-instance-identifier $DB'": "DON'T KNOW $DB has no quotes and could add options",
}

// readmeParts are the other things that a reader has to find.
var readmeParts = []struct{ what, text string }{
	{"the file for Linux on amd64", "takebacks_X.Y.Z_linux_amd64.tar.gz"},
	{"the file for Linux on arm64", "takebacks_X.Y.Z_linux_arm64.tar.gz"},
	{"the file for a Mac on amd64", "takebacks_X.Y.Z_darwin_amd64.tar.gz"},
	{"the file for a Mac on arm64", "takebacks_X.Y.Z_darwin_arm64.tar.gz"},
	{"the version, which is set once", "\nversion=X.Y.Z\n"},
	{"the download", "\ncurl --fail --location --remote-name-all \"$address/$file\" \"$address/checksums.txt\"\n"},
	{"the look at the checksum", "| shasum --algorithm 256 --check"},
	{"the other way to install", "\ngo install github.com/kanywst/takebacks/cmd/takebacks@latest\n"},
	{"the list of the commands", "\ntakebacks --list\n"},
	{"the exit code of YES", "\n| `YES` | 0 | "},
	{"the exit code of UNTIL", "\n| `UNTIL` | 0 | "},
	{"the exit code of IF", "\n| `IF` | 3 | "},
	{"the exit code of NO", "\n| `NO` | 4 | "},
	{"the exit code of DON'T KNOW", "\n| `DON'T KNOW` | 5 | "},
	{"the notice", "\nInformation from vendor documentation, not a guarantee.\n"},
	{"the place for reports", link},
	{"the command in a report", "\n1. The command\n"},
	{"the expected answer in a report", "\n2. The answer that you expected\n"},
	{"the link in a report", "\n3. A link to the documentation, if there is one\n"},
	{"the warning before a report", "Replace names, account numbers and secrets first, because the report is public."},
	{"a person before an undo", "A person should look at the undo before an agent runs it."},
}

const (
	notCovered = "\n## What is not covered\n"
	covered    = "\n## What is covered\n"
)

var (
	codeBlock = regexp.MustCompile("(?s)\n```text\n(.*?)```\n")
	exampleOf = regexp.MustCompile(`^'([^']+)'(.*)$`)
	inCode    = regexp.MustCompile("`([^`]+)`")
)

// partUnder gives the text from a heading to the next one.
func partUnder(text, heading string) string {
	_, part, _ := strings.Cut(text, heading)
	part, _, _ = strings.Cut(part, "\n## ")
	return strings.TrimSpace(part)
}

func readmeProblems(t *testing.T, readme string) []string {
	t.Helper()
	var found []string
	shown := map[string]bool{}
	for _, code := range codeBlock.FindAllStringSubmatch(readme, -1) {
		for example := range strings.SplitSeq("\n"+code[1], "\n$ takebacks ") {
			asked, output, _ := strings.Cut(example, "\n")
			if asked == "" {
				continue
			}
			first, _, _ := strings.Cut(output, "\n")
			if want, known := readmeExamples[asked]; !known || want != first || shown[asked] {
				found = append(found, "an example that nobody asked for: "+asked+": "+first)
				continue
			}
			shown[asked] = true
			parts := exampleOf.FindStringSubmatch(asked)
			got := call(append([]string{parts[1]}, strings.Fields(parts[2])...)...).run(t).stdout
			beginning, isCut := strings.CutSuffix(output, "...\n")
			if same := got == output || isCut && beginning != "" && strings.HasPrefix(got, beginning) && got != beginning; !same {
				found = append(found, "the program prints something else for "+asked)
			}
		}
	}
	for asked, first := range readmeExamples {
		if !shown[asked] {
			found = append(found, "no example of "+first)
		}
	}
	for _, part := range readmeParts {
		if !strings.Contains(readme, part.text) {
			found = append(found, "missing: "+part.what)
		}
	}
	if partUnder(readme, notCovered) == "" {
		found = append(found, "missing: what is not covered")
	}
	var listed, shipped []string
	for _, name := range inCode.FindAllStringSubmatch(partUnder(readme, covered), -1) {
		listed = append(listed, name[1])
	}
	for _, rule := range rules.Shipped().All() {
		shipped = append(shipped, rule.CommandName)
	}
	slices.Sort(listed)
	if !slices.Equal(listed, shipped) {
		found = append(found, "the list of commands is not the list of the rules: "+strings.Join(listed, ", "))
	}
	return found
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("../../" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestTheReadme(t *testing.T) {
	for _, problem := range readmeProblems(t, readFile(t, "README.md")) {
		t.Error(problem)
	}
}

func TestABrokenReadmeIsFound(t *testing.T) {
	readme := readFile(t, "README.md")
	type sample struct{ what, old, new, want string }
	samples := []sample{
		{"another word in an example", "  undo    gh repo unarchive octo/demo\n", "  undo    gh repo restore octo/demo\n", "something else for 'gh repo archive"},
		{"a line that is left out", "  note    until then, the repository is read-only for everyone\n", "", "something else for 'gh repo archive"},
		{"an end that is not marked", "  This does not mean it is safe. Check the documentation before you run it.\n", "", "something else for 'aws rds"},
		{"a better answer", "\nNO dependable way back", "\nYES dependable way back", "an example that nobody asked for: 'rm -rf build'"},
		{"another command", "$ takebacks 'rm -rf build'", "$ takebacks 'rm -rf dist'", "no example of NO"},
		{"nothing about what is not covered", partUnder(readme, notCovered), "", "missing: what is not covered"},
		{"a command without a rule", "`aws s3 rm`", "`aws s3 mv`", "the list of commands"},
		{"a rule that is not listed", "`terraform destroy`, ", "", "the list of commands"},
	}
	for asked, first := range readmeExamples {
		samples = append(samples, sample{"no example", "$ takebacks " + asked, "", "no example of " + first})
	}
	for _, part := range readmeParts {
		samples = append(samples, sample{"without " + part.what, part.text, "\n", "missing: " + part.what})
	}
	for _, test := range samples {
		if test.old == "" || !strings.Contains(readme, test.old) {
			t.Errorf("%s: %q is not in the README", test.what, test.old)
			continue
		}
		found := readmeProblems(t, strings.ReplaceAll(readme, test.old, test.new))
		if !slices.ContainsFunc(found, func(problem string) bool { return strings.Contains(problem, test.want) }) {
			t.Errorf("%s: got %q, want %q", test.what, found, test.want)
		}
	}
}

// formFields are the three things of a report, and whether each one is needed.
var formFields = []struct {
	label  string
	needed bool
}{
	{"The command", true},
	{"The answer that you expected", true},
	{"A link to the documentation, if there is one", false},
}

// formProblems reads the form for reports, which has one entry per line.
func formProblems(form string) []string {
	var found []string
	for _, line := range []string{"name:", "description:", "body:"} {
		if !strings.Contains("\n"+form, "\n"+line) {
			found = append(found, "without "+line)
		}
	}
	entries := strings.Split(form, "\n  - type: ")[1:]
	if len(entries) == 0 || !strings.HasPrefix(entries[0], "markdown\n") ||
		!strings.Contains(entries[0], "Replace names, account numbers and secrets first, because the report is public.") {
		return append(found, "it does not begin with the warning")
	}
	fields := entries[1:]
	if len(fields) != len(formFields) {
		return append(found, "it does not have three fields")
	}
	for i, want := range formFields {
		if !strings.Contains(fields[i], "\n      label: "+want.label+"\n") {
			found = append(found, "another field than "+want.label)
		}
		needed := strings.Contains(fields[i], "\n    validations:\n      required: true")
		if optional := strings.Contains(fields[i], "\n    validations:\n      required: false"); needed != want.needed || optional == want.needed {
			found = append(found, "it may be empty, or may not: "+want.label)
		}
	}
	return found
}

func TestTheFormForReports(t *testing.T) {
	const name = ".github/ISSUE_TEMPLATE/rule.yml"
	form := readFile(t, name)
	for _, problem := range formProblems(form) {
		t.Error(problem)
	}
	// The form is offered where new issues of this repository are made. The address
	// that the program prints leads there and has nothing from the command in it.
	module, _, _ := strings.Cut(strings.TrimPrefix(readFile(t, "go.mod"), "module "), "\n")
	if want := "https://" + module + "/issues"; strings.TrimSpace(reports) != want || link != want {
		t.Errorf("the program names %q, want %q", reports, want)
	}
	if output := call("octo delete private-name").run(t).stdout; !strings.Contains(output, ": "+strings.TrimSpace(reports)+"\n") {
		t.Errorf("another address in %q", output)
	}

	for _, test := range []struct{ what, old, new, want string }{
		{"no warning", "Replace names, account numbers and secrets first", "Thank you", "the warning"},
		{"a field without a need", "      label: The command\n", "      label: Your name\n", "another field than The command"},
		{"one more field", "  - type: input\n", "  - type: input\n    attributes:\n      label: Version\n  - type: input\n", "three fields"},
		{"a field that is missing", "  - type: input\n", "  # type: input\n", "three fields"},
		{"a link that is needed", "required: false", "required: true", "it may be empty, or may not: A link"},
		{"a command that is not needed", "required: true", "required: false", "it may be empty, or may not: The command"},
	} {
		if !strings.Contains(form, test.old) {
			t.Errorf("%s: %q is not in the form", test.what, test.old)
			continue
		}
		found := formProblems(strings.Replace(form, test.old, test.new, 1))
		if !slices.ContainsFunc(found, func(problem string) bool { return strings.Contains(problem, test.want) }) {
			t.Errorf("%s: got %q, want %q", test.what, found, test.want)
		}
	}
}
