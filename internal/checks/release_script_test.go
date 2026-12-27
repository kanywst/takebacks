package checks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The script that builds a release needs the tar of Linux, so it runs in the job
// build of checks.yml. The one that tries a program runs here as well.
func TestTheTrialOfAProgram(t *testing.T) {
	folder := t.TempDir()
	program := filepath.Join(folder, "takebacks")
	// Without the tags of the repository, the program calls itself devel.
	if output, err := exec.Command("go", "build", "-buildvcs=false", "-o", program, root+"/cmd/takebacks").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	for _, test := range []struct {
		what, version string
		// change is what the program does before it answers as always. Empty for the
		// program itself.
		change, want string
	}{
		{"the program", "devel", "", ""},
		{"another version", "v0.1.0", "", "--version says: takebacks devel"},
		{
			"another first line", "devel",
			`if [ "$1" = "rm -rf build" ]; then echo "YES no fixed end"; exit 4; fi`,
			"rm -rf build: got 4 YES no fixed end, want 4 NO",
		},
		{
			"another exit code", "devel",
			`if [ "$1" = "rm -rf build" ]; then "$TAKEBACKS" "$@"; exit 0; fi`,
			"rm -rf build: got 0 NO dependable",
		},
		{
			"another exit code only with --json", "devel",
			`if [ "$1 $2" = "--json rm -rf build" ]; then "$TAKEBACKS" "$@"; exit 0; fi`,
			"--json rm -rf build: got 0, want 4",
		},
	} {
		t.Run(test.what, func(t *testing.T) {
			tried := program
			if test.change != "" {
				tried = filepath.Join(t.TempDir(), "takebacks")
				text := "#!/bin/bash\n" + test.change + "\nexec \"$TAKEBACKS\" \"$@\"\n"
				if err := os.WriteFile(tried, []byte(text), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			command := exec.Command("/bin/bash", root+"/.github/scripts/try-release.sh", tried, test.version)
			command.Env = []string{"PATH=/usr/bin:/bin", "TAKEBACKS=" + program}
			var problems strings.Builder
			command.Stderr = &problems
			output, err := command.Output()
			switch {
			case test.want == "" && (err != nil || strings.Count(string(output), `"format": 1`) != 5):
				t.Errorf("got %v %q and\n%s", err, problems.String(), output)
			case test.want != "" && (err == nil || !strings.Contains(problems.String(), test.want)):
				t.Errorf("got %v %q, want %q", err, problems.String(), test.want)
			}
		})
	}
}
