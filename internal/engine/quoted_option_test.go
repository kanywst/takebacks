package engine

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

// Where the quotes start is no difference to a shell. So it may change what is
// shown of the word, and nothing else.
func TestQuotesAroundAWholeOptionChangeNoAnswer(t *testing.T) {
	for _, c := range []struct{ call, option, value string }{
		{"demo expire --name a VALUE", "--days", "$D"}, {"demo expire --name a VALUE", "--days", "7$D"},
		{"demo close a VALUE", "--mode", "$M"}, {"demo seal a VALUE", "--mode", "s$M"},
		{"demo expire VALUE", "--name", "$N"}, {"demo expire VALUE --days 7", "--name", "a$N"},
		{"demo delete week/a VALUE", "--place", "$P"}, {"demo expire --name a VALUE", "--days", "$@"},
	} {
		for _, ran := range []*time.Time{nil, ago(8 * day), ago(30 * day)} {
			ask := func(word string) Answer { return askSecond(strings.ReplaceAll(c.call, "VALUE", word), ran) }
			around := onlyResult(t, ask(`"`+c.option+"="+c.value+`"`))
			inside := onlyResult(t, ask(c.option+`="`+c.value+`"`))
			if around.Part != "" && around.Reason != ListVariable && around.Part != c.value {
				t.Errorf("%s with %s: got the part %q", c.call, c.value, around.Part)
			}
			around.Part, inside.Part = "", ""
			around.Things, inside.Things = nil, nil
			if !reflect.DeepEqual(around, inside) {
				t.Errorf("%s with %s=%s:\ngot  %+v\nwant %+v", c.call, c.option, c.value, around, inside)
			}
		}
	}
}

func TestOnlyTheQuotesAroundTheWholeOptionAreTakenAway(t *testing.T) {
	for word, want := range map[string]string{
		`--days=$D`:        "$D",
		`"--days=$D"`:      "$D",
		`--days="$D"`:      "$D",
		`"--days=${D:-7}"`: "${D:-7}",
		`"--da\ys=$D"`:     "", // this is another option
		// In these, the quotes stand elsewhere, and the whole word is shown.
		`"--days="$D"7"`:     `"--days="$D"7"`,
		`"--days"="$D"`:      `"--days"="$D"`,
		`"--days=${D:-"7"}"`: `"--days=${D:-"7"}"`,
	} {
		got := ""
		if note := noteTexts(askSecond("demo expire --name a "+word, nil).Results[0]); len(note) > 0 {
			got, _, _ = strings.Cut(note[0], NotKnownHere)
		}
		if got != want {
			t.Errorf("%s: the note names %q, want %q", word, got, want)
		}
	}
}
