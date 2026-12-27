package engine

import (
	"slices"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// The tool erase has no subcommand, so the word after it belongs to the command.

func askOneWord(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, demo.OneWord())
}

func TestOptionsRightAfterACommandOfOneWord(t *testing.T) {
	for command, things := range map[string][]string{
		"erase build":                      {"build"},
		"erase build -rf":                  {"build"},
		"erase -rf build":                  {"build"},
		"erase -r -f build":                {"build"},
		"erase --recursive --force a b":    {"a", "b"},
		"erase -- -x":                      {"-x"},
		"erase -fr -- -x":                  {"-x"},
		"erase --shelf north a":            {"a"}, // north is the value of the option
		"erase --shelf=north a":            {"a"},
		"erase -rs north a":                {"a"},
		`erase --shelf "$SHELF" a`:         {"a"},
		`erase -rf "$DIR"`:                 {`"$DIR"`},
		"erase -rf $DIR":                   {"$DIR"},
		"erase -rf *.log":                  {"*.log"},
		"erase -rf {a,b}":                  {"{a,b}"},
		`erase -rf -- "$DIR"`:              {`"$DIR"`},
		`erase -rf "$HOME"/*`:              {`"$HOME"/*`},
		"sudo erase -rf build":             {"build"},
		"sudo erase -r --shelf north -f a": {"a"},
	} {
		answer := askOneWord(command, nil)
		got := onlyResult(t, answer)
		if got.Verdict != No || got.Reason != OnlyAChance || !slices.Equal(got.Things, things) {
			t.Errorf("%s: got %v %q, part %q, for %q", command, got.Verdict, got.Reason, got.Part, got.Things)
		}
		if answer.RuleName != "erase" {
			t.Errorf("%s: got the rule %q", command, answer.RuleName)
		}
	}
}

func TestWhatACommandOfOneWordRefuses(t *testing.T) {
	checkRefusals(t, askOneWord, []badCall{
		{"erase", "incomplete", "", "path"},
		{"erase -rf", "incomplete", "", "path"},
		{"erase --shelf", "incomplete", "--shelf", ""},
		{"erase --shelf -r a", "incomplete", "--shelf", ""},
		// Nothing says that these belong to the tool and not to the command.
		{"erase --help", "unknown-option", "--help", ""},
		{"erase --fast build", "unknown-option", "--fast", ""},
		{"erase -rfx build", "unknown-option", "-x", ""},
		{"erase -srf build", "unknown-option", "-srf", ""},
		{"erase --force=1 build", "unknown-option", "--force=1", ""},
		{`erase --foo="$X" build`, "unknown-option", "--foo", ""},
		{"erase -r -r build", "repeated-option", "-r", ""},
		{"erase -rfr build", "repeated-option", "-r", ""},
		{"erase -r build --recursive", "repeated-option", "--recursive", ""},
		{"erase -$X build", "variable-as-option", "-$X", ""},
		{`erase "--fo$X" build`, "variable-as-option", `"--fo$X"`, ""},
		{"sudo erase --fast build", "unknown-option", "--fast", ""},
		{"sudo -u other erase build", "sudo-option", "-u", ""},
	})
}

func TestAVariableAfterACommandOfOneWordWithAWorseOption(t *testing.T) {
	rule := demo.OneWord().All()[0]
	rule.WorseOption = rules.Exists
	ask := func(command string, ranAt *time.Time) Answer {
		return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.New(rule))
	}
	checkRefusals(t, ask, []badCall{
		{"erase $X", "unquoted-variable", "$X", ""},
		{"erase -r $X", "unquoted-variable", "$X", ""},
		{"erase --shelf $X a", "unquoted-variable", "$X", ""},
		{"erase --shelf=$X a", "unquoted-variable", "--shelf=$X", ""},
		{`erase -r "$X"`, "variable-as-option", `"$X"`, ""},
	})
	if got := onlyResult(t, ask(`erase -r -- "$X"`, nil)); got.Verdict != No {
		t.Errorf("got %v %q", got.Verdict, got.Reason)
	}
}
