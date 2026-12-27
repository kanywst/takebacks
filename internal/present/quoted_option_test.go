package present

import (
	"slices"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/present/presenttest"
)

// "--days=$DAYS" is the same as --days="$DAYS" to a shell. So the output names the
// variable, and not the option around it.
func TestTheVariableInAQuotedOptionIsShown(t *testing.T) {
	const (
		period = "demo expire --name a "
		choice = "demo close a "
		name   = "aws kms schedule-key-deletion --pending-window-in-days 30 "
	)
	const lasts = "DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00 "
	const accepts = " is not known here. Demo accepts 7 to 30 days."
	const startsLater = "DON'T KNOW it may be over: the 30 days may have started later "
	const depends = "DON'T KNOW the answer depends on "
	for _, test := range []struct {
		command   string
		ran       time.Duration
		firstLine string
		part      string // in the JSON
		thing     string
		note      string // the first one, if it is about the variable
	}{
		{period + `--days=$D`, 8 * day, lasts + "($D)", "$D", "a", "$D" + accepts},
		{period + `"--days=$D"`, 8 * day, lasts + "($D)", "$D", "a", "$D" + accepts},
		{period + `--days="$D"`, 8 * day, lasts + "($D)", `"$D"`, "a", "$D" + accepts},
		{period + `"--days=7$D"`, 8 * day, lasts + "(7$D)", "7$D", "a", "7$D" + accepts},

		{choice + `--mode=$M`, notRan, "DON'T KNOW --mode=$M has no quotes and could add options", "--mode=$M", "", ""},
		{choice + `"--mode=$M"`, notRan, depends + "$M", "$M", "a", ""},
		{choice + `--mode="$M"`, notRan, depends + "$M", `"$M"`, "a", ""},
		{choice + `"--mode=s$M"`, notRan, depends + "s$M", "s$M", "a", ""},

		{name + `--key-id=$KEY`, 31 * day, "DON'T KNOW --key-id=$KEY has no quotes and could add options", "--key-id=$KEY", "", ""},
		{name + `"--key-id=$KEY"`, 31 * day, startsLater + "($KEY)", "$KEY", "$KEY", ""},
		{name + `--key-id="$KEY"`, 31 * day, startsLater + "($KEY)", `"$KEY"`, `"$KEY"`, ""},
		{name + `"--key-id=m$KEY"`, 31 * day, startsLater + "(m$KEY)", "m$KEY", "m$KEY", ""},
		// A value that nothing can make right is named in the same way.
		{name + `"--key-id=alias/$KEY"`, notRan, `DON'T KNOW "alias/$KEY" is not the kind of name this command needs`, "alias/$KEY", "", ""},
		{period + `"--days=4$D"`, notRan, `DON'T KNOW "4$D" is not a value that --days accepts`, "4$D", "", ""},
	} {
		text := presenttest.FirstLine(outputFor(t, test.command, answerFor(test.command, test.ran)))
		object := objectFor(t, test.command, test.ran)
		if text != test.firstLine || object.FirstLine != test.firstLine {
			t.Errorf("%s:\ngot  %s\nJSON %s\nwant %s", test.command, text, object.FirstLine, test.firstLine)
		}
		if got := show(object.Part); got != test.part {
			t.Errorf("%s: got the part %q, want %q", test.command, got, test.part)
		}
		r := object.Results[0]
		var things []string
		if test.thing != "" {
			things = []string{test.thing}
		}
		if !slices.Equal(r.Things, things) {
			t.Errorf("%s: got the things %q, want %q", test.command, r.Things, things)
		}
		if test.note != "" && (len(r.Note) == 0 || show(r.Note[0].Text) != test.note) {
			t.Errorf("%s: got the notes %+v, want %q", test.command, r.Note, test.note)
		}
	}
}
