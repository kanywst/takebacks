package engine

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// paster is a shell that can do no harm. It finds only stand-ins that print
// their arguments, and it works in an empty folder.
type paster struct {
	tools, folder string
}

func newPaster(t *testing.T) paster {
	t.Helper()
	p := paster{tools: t.TempDir(), folder: t.TempDir()}
	const standIn = "#!/bin/sh\nprintf '%s\\0' \"${0##*/}\" \"$@\"\n"
	for _, tool := range []string{"aws", "gh", "docker"} {
		if err := os.WriteFile(filepath.Join(p.tools, tool), []byte(standIn), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// paste gives the words that arrived at the stand-in, or none when the shell did
// not start it. Nothing may appear in the folder.
func (p paster) paste(t *testing.T, command string) []string {
	t.Helper()
	shell := exec.Command("/bin/sh", "-c", command)
	shell.Dir, shell.Env = p.folder, []string{"PATH=" + p.tools}
	output, err := shell.Output()
	if files, readErr := os.ReadDir(p.folder); readErr != nil || len(files) > 0 {
		t.Fatalf("%q left something behind: %v %v", command, files, readErr)
	}
	if err != nil {
		if len(output) > 0 {
			t.Errorf("%q failed after it had started a tool: %q", command, output)
		}
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
}

func commandsOf(result ThingResult) []string {
	var all []string
	for _, shown := range slices.Concat(result.Checks, result.UndoSteps, result.Notes) {
		if shown.Command != "" {
			all = append(all, shown.Command)
		}
	}
	return all
}

const placeOptions = " --region eu-west-1 --profile prod"

func TestCommandsArriveAsTheyAreMeant(t *testing.T) {
	const (
		arn     = "arn:aws:kms:eu-west-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
		longKey = "backups/2026/december/a-long-name-that-goes-on-and-on-and-on/customers_and_orders.2026-12-26.csv.gz"
	)
	p := newPaster(t)
	for _, test := range []struct {
		command string
		want    []string
	}{
		{"gh repo archive octo/demo", []string{"gh repo unarchive octo/demo"}},
		{"gh repo archive", []string{"gh repo unarchive"}},
		{
			"aws kms schedule-key-deletion --profile prod --key-id " + arn + " --region=eu-west-1",
			[]string{
				"aws kms cancel-key-deletion --key-id " + arn + " --profile prod --region eu-west-1",
				"aws kms enable-key --key-id " + arn + " --profile prod --region eu-west-1",
			},
		},
		{
			"aws s3 rm s3://my-bucket/" + longKey + placeOptions,
			[]string{
				"aws s3api get-bucket-versioning --bucket my-bucket" + placeOptions,
				"aws s3api list-object-versions --bucket my-bucket --prefix " + longKey + placeOptions,
				"aws s3api delete-object --bucket my-bucket --key " + longKey + " --version-id <delete-marker-version>" + placeOptions,
				"aws s3api get-bucket-lifecycle-configuration --bucket my-bucket" + placeOptions,
			},
		},
	} {
		commands := commandsOf(onlyResult(t, askShipped(test.command, nil)))
		if !slices.Equal(commands, test.want) {
			t.Errorf("%s: got\n%s", test.command, strings.Join(commands, "\n"))
		}
		for _, command := range commands {
			filled := strings.ReplaceAll(command, "<delete-marker-version>", "PLACEHOLDER")
			if got := p.paste(t, filled); !slices.Equal(got, strings.Fields(filled)) {
				t.Errorf("%q arrived as %q", filled, got)
			}
		}
	}
}

func TestAPlaceholderLeftInStartsNothing(t *testing.T) {
	p := newPaster(t)
	for _, command := range []string{s3Object, s3Object + placeOptions} {
		found := false
		for _, shown := range onlyResult(t, askShipped(command, nil)).UndoSteps {
			if strings.Contains(shown.Command, "<delete-marker-version>") {
				found = true
				if got := p.paste(t, shown.Command); got != nil {
					t.Errorf("%q started a tool with %q", shown.Command, got)
				}
			}
		}
		if !found {
			t.Errorf("%s: no placeholder in the undo steps", command)
		}
	}
}

// inSingleQuotes writes a text so that a shell gives exactly this text.
func inSingleQuotes(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

func TestHostileNamesNeverGetIntoACommand(t *testing.T) {
	hostile := []string{
		"x;>proof", "x$(>proof)", "x`>proof`", "x y", "x'y", `x"y`, "x\ny", "x\\", "x|y", "x&", "x>proof", "x<y", "x*", "x\x1b[2J", "x\u202ey", "x\xff", "x#", "~x", "x=y", "é",
	}
	// NAME stands for every place that a name can come from.
	places := []string{
		"gh repo archive 'NAME'", "gh repo archive 'octo/NAME'", "gh repo archive 'NAME/demo'",
		"aws kms schedule-key-deletion --key-id 'NAME'", "aws kms schedule-key-deletion --key-id='NAME'",
		"aws s3 rm 's3://NAME/a'", "aws s3 rm 's3://b/NAME'", s3Object + " --region 'NAME'", s3Object + " --profile='NAME'",
		"aws sqs purge-queue --queue-url 'https://NAME'", "docker volume rm 'NAME'",
	}
	for _, place := range places {
		for _, name := range hostile {
			command := strings.ReplaceAll(place, "'NAME'", inSingleQuotes(name))
			if command == place {
				before, after, _ := strings.Cut(place, "NAME")
				command = before + strings.Trim(inSingleQuotes(name), "'") + after
			}
			got := onlyResult(t, askShipped(command, nil))
			if got.Verdict != DontKnow || len(commandsOf(got)) > 0 {
				t.Errorf("%q: got %v %q with %q", command, got.Verdict, got.Reason, commandsOf(got))
			}
		}
	}
	for _, command := range []string{
		"aws s3 rm s3://b/--version-id", "aws s3 rm s3://b/a --region=-x", "aws kms schedule-key-deletion --key-id=-x",
		"gh repo archive octo/-x", "demo delete a/--force",
	} {
		ask := askShipped
		if strings.HasPrefix(command, "demo") {
			ask = askDemo
		}
		if got := onlyResult(t, ask(command, nil)); got.Reason != "not-yet" {
			t.Errorf("%q: got %v %q", command, got.Verdict, got.Reason)
		}
	}
}

// The AWS CLI puts the content of a file or a page in the place of such a value.
func TestValuesThatAWSReplacesNeverGetIntoACommand(t *testing.T) {
	const kms = "aws kms schedule-key-deletion --key-id"
	for _, value := range []string{"file:///etc/hosts", "fileb:///etc/hosts", "http://example.com/x", "https://example.com/x"} {
		for _, command := range []string{
			"aws s3 rm s3://my-bucket/" + value,
			kms + " " + value, kms + "=" + value,
			s3Object + " --region " + value, s3Object + " --region=" + value,
			s3Object + " --profile " + value, s3Object + " --profile=" + value,
			kms + " 1234 --region " + value, kms + " 1234 --region=" + value,
			kms + " 1234 --profile " + value, kms + " 1234 --profile=" + value,
		} {
			got := onlyResult(t, askShipped(command, nil))
			if got.Verdict != DontKnow || got.Reason != "not-yet" || got.Part != value && !strings.HasSuffix(got.Part, "/"+value) || len(commandsOf(got)) > 0 {
				t.Errorf("%s: got %v %q %q with %q", command, got.Verdict, got.Reason, got.Part, commandsOf(got))
			}
		}
	}
}

func TestValuesThatAWSTakesAsTheyAre(t *testing.T) {
	for _, key := range []string{"a/file://x", "a/https://x", "file.txt", "files/x", "file:/x", "http"} {
		got := onlyResult(t, askShipped("aws s3 rm s3://b/"+key, nil))
		want := "aws s3api delete-object --bucket b --key " + key + " --version-id <delete-marker-version>"
		if got.Verdict != If || !slices.Contains(commandsOf(got), want) {
			t.Errorf("%s: got %v %q with %q", key, got.Verdict, got.Reason, commandsOf(got))
		}
	}
	// This address fills no command.
	if got := onlyResult(t, askShipped("aws sqs purge-queue --queue-url https://sqs.example/orders", nil)); got.Verdict != No {
		t.Errorf("the address of a queue: got %v %q", got.Verdict, got.Reason)
	}
	// Other tools do not replace anything.
	got := onlyResult(t, askDemo("demo delete a/b --site file:///x", nil))
	if want := "demo restore a b --as slow --site file:///x"; !slices.Contains(commandsOf(got), want) {
		t.Errorf("another tool: got %v %q with %q", got.Verdict, got.Reason, commandsOf(got))
	}
}

func TestValuesOfOptionsAndStepsByHand(t *testing.T) {
	got := onlyResult(t, askDemo("demo delete a/b --site north", nil)).UndoSteps
	want := []Shown{{Command: "demo restore a b --as slow --site north"}, {Text: "confirm it on the settings page"}}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}
