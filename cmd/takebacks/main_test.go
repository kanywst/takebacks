package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/present/presenttest"
)

// program is the path of the built program. No test starts any other tool that
// its commands name: they are only handed over as text.
var program string

func TestMain(m *testing.M) {
	folder, err := os.MkdirTemp("", "takebacks")
	if err != nil {
		panic(err)
	}
	program = filepath.Join(folder, "takebacks")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", program, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		panic(string(output))
	}
	code := m.Run()
	if err := os.RemoveAll(folder); err != nil {
		panic(err)
	}
	os.Exit(code)
}

type result struct {
	code           int
	stdout, stderr string
}

func command(arguments ...string) *exec.Cmd {
	c := exec.Command(program, arguments...)
	c.Env = []string{"TZ=Asia/Tokyo", "TERM=xterm"}
	return c
}

func run(t testing.TB, c *exec.Cmd) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if c.Stdout == nil {
		c.Stdout = &stdout
	}
	c.Stderr = &stderr
	err := c.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatalf("it did not run: %v", err)
	}
	return result{c.ProcessState.ExitCode(), stdout.String(), stderr.String()}
}

func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return line
}

// demo is the table that the first slice is approved with.
var demo = []struct {
	command, first string
	code           int
}{
	{"gh repo archive octo/demo", "YES no fixed end", 0},
	{"aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7", "UNTIL 7 days after you run it", 0},
	{"aws s3 rm s3://my-bucket/report.csv", "IF versioning was on for the bucket", 3},
	{"aws sqs purge-queue --queue-url https://sqs.example/orders", "NO the documentation says it cannot be undone", 4},
	{"docker volume rm pgdata", "NO way back is mentioned in the documentation", 4},
	{"aws s3 rm s3://my-bucket/report.csv --fast", `DON'T KNOW the option --fast is not in the rule for "aws s3 rm"`, 5},
}

func TestTheDemoTable(t *testing.T) {
	for _, test := range demo {
		r := run(t, command(test.command))
		if r.code != test.code || firstLine(r.stdout) != test.first || r.stderr != "" {
			t.Errorf("%s: got %d %q %q", test.command, r.code, firstLine(r.stdout), r.stderr)
		}
		piped := command()
		piped.Stdin = strings.NewReader(test.command + "\n")
		if got := run(t, piped); got != r {
			t.Errorf("%s: standard input gives %+v", test.command, got)
		}
		if strings.Contains(r.stdout, "\x1b") {
			t.Errorf("%s: there is colour outside a terminal", test.command)
		}
		asJSON := run(t, command(test.command, "--json"))
		if asJSON.code != r.code || asJSON.stderr != "" {
			t.Errorf("%s: with --json, got %d %q", test.command, asJSON.code, asJSON.stderr)
		}
		presenttest.CheckOutput(t, presenttest.Output{Command: test.command, Text: r.stdout, JSON: asJSON.stdout})
	}
	for _, test := range demo[:5] {
		if r := run(t, command(test.command+" --not-in-the-rule")); r.code != 5 || !strings.HasPrefix(r.stdout, "DON'T KNOW the option --not-in-the-rule") {
			t.Errorf("%s with an unknown option: got %d %q", test.command, r.code, firstLine(r.stdout))
		}
	}
}

func TestLocalTime(t *testing.T) {
	r := run(t, command(demo[1].command, "--ran", "2h"))
	if r.code != 0 || !strings.HasSuffix(firstLine(r.stdout), " +09:00 (6 days 22 hours left)") {
		t.Errorf("got %d %q %q", r.code, firstLine(r.stdout), r.stderr)
	}
	r = run(t, command(demo[1].command, "--ran", "2026-01-02T03:04"))
	if r.code != 4 || !strings.HasPrefix(r.stdout, "NO the time to undo it ended 2026-01-10 03:04 +09:00 (") {
		t.Errorf("got %d %q %q", r.code, firstLine(r.stdout), r.stderr)
	}
}

func TestHelpVersionAndWrongUsage(t *testing.T) {
	if r := run(t, command("--version")); r != (result{0, "takebacks devel\n", ""}) {
		t.Errorf("got %+v", r)
	}
	if r := run(t, command("--help")); r.code != 0 || !strings.HasPrefix(r.stdout, "takebacks: can this command be undone") || r.stderr != "" {
		t.Errorf("got %+v", r)
	}
	for _, arguments := range [][]string{nil, {""}, {"--rna"}, {"aws", "s3", "rm", "x"}, {"a", "--ran", "tomorrow"}} {
		if r := run(t, command(arguments...)); r.code != 2 || r.stdout != "" || !strings.HasPrefix(r.stderr, "takebacks: ") {
			t.Errorf("%q: got %+v", arguments, r)
		}
	}
}

func TestAReaderThatIsGone(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(reader.Close()); err != nil {
		t.Fatal(err)
	}
	c := command(demo[0].command)
	c.Stdout = writer
	r := run(t, c)
	if r.code != 1 || !strings.HasPrefix(r.stderr, "takebacks: internal error: while writing (broken pipe)\nThis is not an answer") {
		t.Errorf("got %+v", r)
	}
	if err := writer.Close(); err != nil {
		t.Error(err)
	}
}

func TestADeviceThatIsFull(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux has /dev/full")
	}
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	c := command(demo[0].command)
	c.Stdout = full
	if r := run(t, c); r.code != 1 || !strings.HasPrefix(r.stderr, "takebacks: internal error: while writing (no space left on device)\n") {
		t.Errorf("got %+v", r)
	}
	if err := full.Close(); err != nil {
		t.Error(err)
	}
}

type endless struct{}

func (endless) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

func TestInputWithoutEnd(t *testing.T) {
	c := command()
	c.Stdin = endless{}
	start := time.Now()
	r := run(t, c)
	if took := time.Since(start); r.code != 2 || took > time.Second {
		t.Errorf("got %d after %v: %s", r.code, took, r.stderr)
	}

	path := filepath.Join(t.TempDir(), "long")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), 1<<20), 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c = command()
	c.Stdin = file
	r = run(t, c)
	// The program shares the position in the file with this test.
	position, err := file.Seek(0, io.SeekCurrent)
	if r.code != 2 || err != nil || position <= 65536 || position > 128*1024 {
		t.Errorf("got %d at position %d, %v", r.code, position, err)
	}
	if err := file.Close(); err != nil {
		t.Error(err)
	}
}

func TestSettingsOfTheSystemChangeNothing(t *testing.T) {
	closed := t.TempDir()
	if err := os.Chmod(closed, 0o500); err != nil {
		t.Fatal(err)
	}
	// The end of the time moves on with the clock, but the time that is left does
	// not. So this one is not compared with another run.
	c := command(demo[1].command, "--ran", "2h")
	c.Dir = closed
	if r := run(t, c); r.code != 0 || !strings.HasPrefix(r.stdout, "UNTIL ") || !strings.HasSuffix(firstLine(r.stdout), " +09:00 (6 days 22 hours left)") {
		t.Errorf("with --ran in a folder that cannot be written to: got %+v", r)
	}
	for _, test := range demo {
		want := run(t, command(test.command))
		c := command(test.command)
		c.Dir = closed
		if got := run(t, c); got != want {
			t.Errorf("%s in a folder that cannot be written to: got %+v", test.command, got)
		}
		for _, setting := range []string{
			"LANG=ja_JP.UTF-8", "LC_ALL=C", "COLUMNS=20", "NO_COLOR=1", "TERM=dumb", "HOME=/nowhere", "AWS_PROFILE=prod", "DOCKER_HOST=x",
		} {
			c := command(test.command)
			c.Env = append(c.Env, setting)
			if got := run(t, c); got != want {
				t.Errorf("%s with %s: got %+v", test.command, setting, got)
			}
		}
	}
}

// Nothing looks up a variable, a wildcard or a file that a command names.
func TestVariablesAndFilesAreNeverLookedUp(t *testing.T) {
	const secret = "0123-from-the-environment"
	folder := t.TempDir()
	for _, name := range []string{"pgdata", "page"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(secret), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const kms = "aws kms schedule-key-deletion --key-id "
	for _, test := range []struct {
		command, first string
		code           int
	}{
		{kms + `"$KEY"`, "UNTIL 30 days after you run it", 0},
		{kms + "$KEY", "DON'T KNOW $KEY has no quotes and could add options", 5},
		{kms + "1 --pending-window-in-days $DAYS", "UNTIL at least 7 days after you run it", 0},
		{kms + "file://page", "UNTIL 30 days after you run it", 0},
		{kms + "pg*", "DON'T KNOW pg* is a wildcard and could add options", 5},
		{`docker volume rm "$NAME"`, "NO way back is mentioned in the documentation", 4},
		{"docker volume rm pg*", "NO way back is mentioned in the documentation", 4},
		{`aws s3 rm "s3://my-bucket/$FILE"`, "IF versioning was on for the bucket", 3},
	} {
		for _, arguments := range [][]string{{test.command}, {test.command, "--json"}} {
			want := run(t, command(arguments...))
			if want.code != test.code || len(arguments) == 1 && firstLine(want.stdout) != test.first {
				t.Errorf("%q: got %d %q", arguments, want.code, firstLine(want.stdout))
			}
			c := command(arguments...)
			c.Dir = folder
			c.Env = append(c.Env, "KEY="+secret, "DAYS=8", "NAME="+secret, "FILE="+secret)
			if got := run(t, c); got != want || strings.Contains(got.stdout, secret) {
				t.Errorf("%q with the variables and files: got %+v", arguments, got)
			}
		}
	}
}

func TestManyAtOnce(t *testing.T) {
	want := run(t, command(demo[2].command))
	results := make(chan result)
	for range 20 {
		go func() {
			var stdout, stderr bytes.Buffer
			c := command(demo[2].command)
			c.Stdout, c.Stderr = &stdout, &stderr
			_ = c.Run() // the exit code is compared below
			results <- result{c.ProcessState.ExitCode(), stdout.String(), stderr.String()}
		}()
	}
	for range 20 {
		if got := <-results; got != want {
			t.Errorf("got %+v", got)
		}
	}
}

func TestTheKindOfAStream(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(t.TempDir(), "file"))
	if err != nil {
		t.Fatal(err)
	}
	device, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	got := []bool{isTerminal(reader), isTerminal(file), isTerminal(device)}
	// The null device looks like a terminal. Nobody sees what is written there.
	if !slices.Equal(got, []bool{false, false, true}) {
		t.Errorf("a pipe, a file and the null device: got %v", got)
	}
	if err := errors.Join(reader.Close(), writer.Close(), file.Close(), device.Close()); err != nil {
		t.Error(err)
	}
	if isTerminal(file) {
		t.Error("a closed file is no terminal")
	}
}
