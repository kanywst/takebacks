package cli

import (
	"strconv"
	"strings"
	"testing"
)

// A password in an address must not get into a log because takebacks does not
// know the command.
func TestAPasswordInAnAddressIsNotRepeated(t *testing.T) {
	const address, shown = "https://me:" + secret + "@host.example/r.git", "https://***@host.example/r.git"
	for command, want := range map[string]string{
		"git clone " + address:                  `no rule for "git clone https://***@host.example/r.git"`,
		"docker volume rm " + address:           `"` + shown + `" is not the kind of name this command needs`,
		"terraform destroy " + address:          `"` + shown + `" is not expected after "terraform destroy"`,
		"gh repo archive a/b " + address:        `"` + shown + `" is not expected after "gh repo archive a/b"`,
		address:                                 `"` + shown + `" may be another program than r.git`,
		"sudo " + address:                       `"` + shown + `" may be another program than r.git`,
		"docker volume rm \"" + address + `$X"`: `"` + shown + `$X" is not the kind of name this command needs`,
	} {
		asText, asJSON := call(command).run(t), call(command, "--json").run(t)
		if strings.Contains(asText.stdout+asText.stderr+asJSON.stdout+asJSON.stderr, secret) {
			t.Errorf("%s: the password is repeated", command)
		}
		// The text breaks a long first line, the JSON has it in one piece.
		if line := `"first_line": ` + strconv.Quote("DON'T KNOW "+want); asText.code != 5 || !strings.Contains(asJSON.stdout, line) {
			t.Errorf("%s: got %d, want %s in %s", command, asText.code, line, asJSON.stdout)
		}
	}

	for problem, arguments := range map[string][]string{
		"unknown option --from=" + shown:      {"--from=" + address},
		"cannot read --ran \"" + shown + "\"": {archive, "--ran", address},
	} {
		if r := call(arguments...).run(t); r.code != 2 || !strings.HasPrefix(r.stderr, "takebacks: "+problem+"\n") {
			t.Errorf("%q: got %d %q", arguments, r.code, r.stderr)
		}
	}
}
