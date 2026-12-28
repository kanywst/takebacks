package cli

import (
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/demo"
)

// The address of a remote can hold a password. The answer must not repeat it, as
// text and as JSON.
func TestAPasswordInTheFirstWordIsNotRepeated(t *testing.T) {
	parts := shippedSteps()
	parts.rules = demo.Second
	for first, shown := range map[string]string{
		"https://user:s3cret@host/r.git": "<shelf>", "https://s3cret@host/r.git": "<shelf>", "ssh://git@host/r.git": "<shelf>",
		"'https://user:s3cret@host/r;x'": "<shelf>", `"https://user:s3cret@$HOST/r.git"`: "<shelf>",
		"git@host:r.git": "git@host:r.git", "https://host/r.git": "https://host/r.git",
	} {
		for _, call := range []string{"demo clear FIRST", "demo clear FIRST lamp vase", "demo -C ../site clear FIRST --place west lamp"} {
			command := strings.Replace(call, "FIRST", first, 1)
			asText := piped(command).runBothWith(t, parts)
			asJSON := piped(command, "--json").runWith(t, parts)
			for _, output := range []string{asText.stdout, asJSON.stdout} {
				if strings.Contains(output, "s3cret") {
					t.Errorf("%s: the password is repeated in\n%s", command, output)
				}
				if asText.code != 3 || !strings.Contains(output, "describe "+shown) || !strings.Contains(output, "--from "+shown) {
					t.Errorf("%s: got exit code %d and not %s in\n%s", command, asText.code, shown, output)
				}
			}
			checkCommands(t, asText.stdout)
		}
	}
}

func TestAPasswordInTheAddressOfARemoteIsNotRepeated(t *testing.T) {
	for _, force := range []string{"-f", "--force-with-lease"} {
		for _, rest := range []string{"", " main", ` "fix/$NAME"`} {
			command := "git push " + force + " https://user:s3cret@host/r.git" + rest
			for _, r := range []result{piped(command).runBoth(t), piped(command, "--json").run(t)} {
				if r.code != 3 || strings.Contains(r.stdout+r.stderr, "s3cret") ||
					!strings.Contains(r.stdout, "git ls-remote <remote>") || !strings.Contains(r.stdout, "git push <remote> <old-commit>:refs/heads/rescue") {
					t.Errorf("%s: got exit code %d and\n%s", command, r.code, r.stdout)
				}
			}
		}
	}
}

func TestThePlaceIsNoThingInTheOutput(t *testing.T) {
	parts := shippedSteps()
	parts.rules = demo.Second
	for command, things := range map[string]string{
		"demo clear north":           `"things": []`,
		"demo clear north lamp":      "\"things\": [\n        \"lamp\"\n      ]",
		"demo clear north vase lamp": "\"things\": [\n        \"vase\",\n        \"lamp\"\n      ]",
	} {
		if r := call(command, "--json").runWith(t, parts); r.code != 3 || !strings.Contains(r.stdout, things) {
			t.Errorf("%s: got exit code %d and not %s in\n%s", command, r.code, things, r.stdout)
		}
	}
}
