package rules

import (
	"reflect"
	"slices"
	"testing"
	"time"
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
		{"aws cognito-idp delete-user-pool", "AWS", None, No},
		{"aws dynamodb delete-table", "AWS", None, No},
		{"aws ec2 delete-snapshot", "AWS", None, No},
		{"aws ec2 delete-volume", "AWS", None, No},
		{"aws ec2 deregister-image", "AWS", Exists, No},
		{"aws ec2 terminate-instances", "AWS", None, No},
		{"aws kms schedule-key-deletion", "AWS", ShorterPeriod, No},
		{"aws logs delete-log-group", "AWS", None, No},
		{"aws organizations close-account", "AWS", None, No},
		{"aws rds delete-db-instance", "AWS", Exists, No},
		{"aws s3 rb", "AWS", Exists, No},
		{"aws s3 rm", "AWS", Exists, No},
		{"aws secretsmanager delete-secret", "AWS", Exists, No},
		{"aws sqs purge-queue", "AWS", None, No},
		{"az ad app delete", "Azure", None, No},
		{"az group delete", "Azure", None, No},
		{"az keyvault delete", "Azure", None, No},
		{"az keyvault secret delete", "Azure", None, No},
		{"gcloud projects delete", "Google Cloud", None, No},
		{"gcloud secrets delete", "Google Cloud", None, No},
		{"gcloud iam service-accounts delete", "Google Cloud", None, No},
		{"gcloud storage rm", "Google Cloud", Exists, No},
		{"gcloud kms keys versions destroy", "Google Cloud", None, No},
		{"gcloud sql instances delete", "Google Cloud", Exists, No},
		{"bq rm", "Google Cloud", Exists, No},
		{"docker compose down", "Docker", None, No},
		{"docker volume rm", "Docker", None, Yes},
		{"gh repo archive", "GitHub", None, No},
		{"gh repo delete", "GitHub", None, No},
		{"git branch", "git", NotKnown, Yes},
		{"git clean", "git", Exists, Yes},
		{"git push", "git", Exists, No},
		{"git reset", "git", Exists, No},
		{"git stash clear", "git", None, Yes},
		{"git stash drop", "git", None, Yes},
		{"helm uninstall", "Helm", Exists, No},
		{"kubectl delete namespace", "Kubernetes", None, No},
		{"kubectl delete pvc", "Kubernetes", Exists, No},
		{"npm unpublish", "npm", Exists, No},
		{"railway volume delete", "Railway", None, No},
		{"rm", "rm", None, Yes},
		{"terraform destroy", "Terraform", None, No},
		{"terraform state rm", "Terraform", Exists, No},
	} {
		rule := shippedRule(t, test.command)
		if rule.VendorName != test.vendorName || rule.WorseOption != test.worseOption || rule.SupportsDoubleDash != test.doubleDash {
			t.Errorf("%s: got %q, %v, %v", test.command, rule.VendorName, rule.WorseOption, rule.SupportsDoubleDash)
		}
	}
}

func TestTheOptionsOfEachToolThatStandBeforeTheSubcommand(t *testing.T) {
	type options struct{ onlyBefore, anywhere []string }
	want := map[string]options{ // every other tool has none
		"aws":       {anywhere: []string{"--color", "--debug", "--endpoint-url", "--no-cli-pager", "--output", "--profile", "--region"}},
		"bq":        {onlyBefore: []string{"--location", "--project_id"}},
		"git":       {onlyBefore: []string{"--git-dir", "--no-advice", "--no-optional-locks", "--no-pager", "--paginate", "--work-tree", "-C"}},
		"kubectl":   {anywhere: []string{"--namespace"}},
		"terraform": {onlyBefore: []string{"-chdir"}},
	}
	for _, rule := range Shipped().All() {
		var got options
		for _, option := range rule.Options {
			switch option.Position {
			case Anywhere:
				got.anywhere = append(got.anywhere, option.Name)
			case BeforeSubcommand:
				got.onlyBefore = append(got.onlyBefore, option.Name)
			}
		}
		slices.Sort(got.onlyBefore)
		slices.Sort(got.anywhere)
		if !reflect.DeepEqual(got, want[rule.VendorTool]) {
			t.Errorf("%s: got %q", rule.CommandName, got)
		}
	}
}

func TestAMultiRegionKeyHasAPeriodThatMayStartLater(t *testing.T) {
	const later = `a multi-Region primary key may have more time: its waiting period starts when its last replica key is deleted. "DeletionDate" is missing until then`
	outcomes := shippedRule(t, "aws kms schedule-key-deletion").Outcomes
	multi, other := outcomes[0], outcomes[1]
	if !slices.Equal(multi.AppliesWhen, []Test{{Kind: ThingStartsWith, Value: "mrk-"}}) || multi.WayBack != Full {
		t.Fatalf("got %+v", multi)
	}
	if want := (Period{OptionName: "--pending-window-in-days", MayStartLater: true, MayEndLater: 24 * time.Hour}); multi.Period == nil || *multi.Period != want {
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
		"it can be undone", "the period", "the period may start later", "the deletion can come later",
		"the key has to be enabled again", "what is lost when the time is over",
	}
	if !slices.Equal(headings, wantHeadings) {
		t.Errorf("the claims: got %q", headings)
	}
}
