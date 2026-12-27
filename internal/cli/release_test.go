package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

// expected is a whole answer, written by hand from the design and never copied
// from the output.
type expected struct {
	command string
	ran     string // "" without --ran
	code    int
	first   string
	// rows has every row but the quotes, in the order of the output. Each starts
	// with its label, and " | " stands before a command.
	rows []string
}

func (e expected) check(t *testing.T) {
	t.Helper()
	arguments := []string{e.command}
	if e.ran != "" {
		arguments = append(arguments, "--ran", e.ran)
	}
	if r := call(arguments...).runBoth(t); r.code != e.code || beforeRows(r.stdout) != e.first {
		t.Errorf("%s: got %d %q\nwant %d %q", arguments, r.code, beforeRows(r.stdout)+r.stderr, e.code, e.first)
	}
	got := rowsOf(t, call(append(arguments, "--json")...).run(t).stdout)
	for i := range max(len(got), len(e.rows)) {
		switch {
		case i >= len(got):
			t.Errorf("%s: missing %q", arguments, e.rows[i])
		case i >= len(e.rows):
			t.Errorf("%s: too many, %q", arguments, got[i])
		case got[i] != e.rows[i]:
			t.Errorf("%s:\ngot  %q\nwant %q", arguments, got[i], e.rows[i])
		}
	}
}

// noAnswer checks that a command gets a DON'T KNOW with this reason and no row.
func noAnswer(t *testing.T, command, reason string) {
	t.Helper()
	r := call(command).runBoth(t)
	if got := beforeRows(r.stdout); r.code != 5 || got != "DON'T KNOW "+reason {
		t.Errorf("%s: got %d %q\nwant %q", command, r.code, got, reason)
	}
	if rows := rowsOf(t, call(command, "--json").run(t).stdout); len(rows) > 0 {
		t.Errorf("%s: it shows %q", command, rows)
	}
}

// beforeRows gives the first line, which can go on in a second one.
func beforeRows(output string) string {
	first, _, _ := strings.Cut(output, "\n\n")
	return strings.ReplaceAll(strings.TrimSuffix(first, "\n"), "\n  ", " ")
}

func rowsOf(t *testing.T, output string) []string {
	t.Helper()
	type line struct{ Text, Command string }
	var answer struct {
		Results []struct {
			Answer    string
			Lost      []string
			Check     struct{ Before, After []line }
			Undo      []line
			Note      []line
			PagesRead []struct{ Page string } `json:"pages_read"`
			Tried     string
			TriedOn   string `json:"tried_on"`
			TriedWith string `json:"tried_with"`
		}
	}
	if err := json.Unmarshal([]byte(output), &answer); err != nil {
		t.Fatalf("%v in %q", err, output)
	}
	var rows []string
	add := func(label string, lines []line) {
		for _, one := range lines {
			row := label + " " + one.Text
			if one.Command != "" {
				row = strings.TrimSuffix(row, " ") + " | " + one.Command
			}
			rows = append(rows, row)
		}
	}
	for _, r := range answer.Results {
		for _, lost := range r.Lost {
			rows = append(rows, "lost: "+lost)
		}
		add("before:", r.Check.Before)
		add("after:", r.Check.After)
		add("undo:", r.Undo)
		if r.Answer != "DON'T KNOW" { // it has the same line under each of them
			add("note:", r.Note)
		}
		for _, page := range r.PagesRead {
			rows = append(rows, "page: "+page.Page)
		}
		if r.Tried != "" {
			rows = append(rows, strings.TrimSpace("tried: "+r.Tried+" "+r.TriedOn+" "+r.TriedWith))
		}
	}
	return rows
}
