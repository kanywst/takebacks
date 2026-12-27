package rules

import (
	"reflect"
	"slices"
	"testing"
)

func shippedRule(t *testing.T, command string) Rule {
	t.Helper()
	all := Shipped().All()
	i := slices.IndexFunc(all, func(r Rule) bool { return r.CommandName == command })
	if i < 0 {
		t.Fatalf("there is no rule %q", command)
	}
	return all[i]
}

func TestNewFieldsOfTheShippedRules(t *testing.T) {
	for _, test := range []struct {
		command, vendorName string
		worseOption         WorseOption
		doubleDash          YesNo
	}{
		{"aws kms schedule-key-deletion", "AWS", ShorterPeriod, No},
		{"aws s3 rm", "AWS", Exists, No},
		{"aws sqs purge-queue", "AWS", None, No},
		{"docker volume rm", "Docker", None, Yes},
		{"gh repo archive", "GitHub", None, No},
	} {
		rule := shippedRule(t, test.command)
		if rule.VendorName != test.vendorName || rule.WorseOption != test.worseOption || rule.SupportsDoubleDash != test.doubleDash {
			t.Errorf("%s: got %q, %v, %v", test.command, rule.VendorName, rule.WorseOption, rule.SupportsDoubleDash)
		}
	}
}

func TestOnlyTheOptionsOfEveryAWSCommandStandAnywhere(t *testing.T) {
	want := []string{"--color", "--debug", "--endpoint-url", "--no-cli-pager", "--output", "--profile", "--region"}
	for _, rule := range Shipped().All() {
		var anywhere []string
		for _, option := range rule.Options {
			switch option.Position {
			case Anywhere:
				anywhere = append(anywhere, option.Name)
			case BeforeSubcommand:
				t.Errorf("%s: %s stands only before the subcommand", rule.CommandName, option.Name)
			}
		}
		slices.Sort(anywhere)
		if rule.VendorTool == "aws" && !slices.Equal(anywhere, want) || rule.VendorTool != "aws" && anywhere != nil {
			t.Errorf("%s: got %q", rule.CommandName, anywhere)
		}
	}
}

func TestAMultiRegionKeyHasAPeriodThatMayStartLater(t *testing.T) {
	const later = "a multi-Region primary key may have more time: its waiting period starts when its last replica key is deleted"
	outcomes := shippedRule(t, "aws kms schedule-key-deletion").Outcomes
	multi, other := outcomes[0], outcomes[1]
	if !slices.Equal(multi.AppliesWhen, []Test{{Kind: ThingStartsWith, Value: "mrk-"}}) || multi.WayBack != Full {
		t.Fatalf("got %+v", multi)
	}
	if want := (Period{OptionName: "--pending-window-in-days", MayStartLater: true}); multi.Period == nil || *multi.Period != want {
		t.Errorf("the period: got %+v, want %+v", multi.Period, want)
	}
	if other.Period.MayStartLater {
		t.Error("the period of any other key starts at once")
	}
	if !reflect.DeepEqual(multi.UndoSteps, other.UndoSteps) || multi.Tried != other.Tried {
		t.Error("the undo has to be the same for both kinds of key")
	}
	want := append(slices.Clone(other.Notes), Note{Text: later, ShownWhen: NoteAlways})
	if !reflect.DeepEqual(multi.Notes, want) {
		t.Errorf("the notes: got %+v", multi.Notes)
	}
	var headings []string
	for _, claim := range multi.Claims {
		headings = append(headings, claim.SourceHeading)
		if claim.SourceHeading == "the period may start later" && (claim.Kind != PeriodClaim || claim.AppliesWhen != Always) {
			t.Errorf("got %+v", claim)
		}
	}
	wantHeadings := []string{
		"it can be undone", "the period", "the period may start later",
		"the key has to be enabled again", "what is lost when the time is over",
	}
	if !slices.Equal(headings, wantHeadings) {
		t.Errorf("the claims: got %q", headings)
	}
}
