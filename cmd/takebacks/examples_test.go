package main

import (
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/present/presenttest"
)

// examples are those of the design, with the exit code that a script sees. A
// part of the input is cut at 40 columns.
var examples = []struct {
	command, first string
	code           int
}{
	{"git -C ../site reset --hard HEAD~3", "IF you had no uncommitted changes", 3},
	{"git reset HEAD~3", `DON'T KNOW the rule does not cover "HEAD~3"`, 5},
	{"git branch -D topic", "IF git has not cleaned up its commits yet", 3},
	{"git branch topic", `DON'T KNOW the rule does not cover "topic"`, 5},
	{"git clean -fdx", "NO way back is mentioned in the documentation", 4},
	{"git clean -nfd", `DON'T KNOW the rule does not cover "git clean"`, 5},
	{"git push --force origin main", "IF some clone still has the commits it replaced", 3},
	{"git push -f", "IF some clone still has the commits it replaced", 3},
	{"git push origin main", `DON'T KNOW the rule does not cover "main"`, 5},
	{"git push -f origin :main", `DON'T KNOW the rule does not cover ":main"`, 5},
	{"git push --force origin main topic", `DON'T KNOW "topic" is not expected after "git push --force origin main"`, 5},
	{"sudo git push -f origin main", "DON'T KNOW sudo may make git act on another account", 5},
	{"rm -rf build", "NO dependable way back, only a chance to recover some of it", 4},
	{"rm -r -f build", "NO dependable way back, only a chance to recover some of it", 4},
	{`rm -rf "$DIR"`, "NO dependable way back, only a chance to recover some of it", 4},
	{"gh repo delete octo/demo --yes", "IF it was not part of a fork network that still has repositories, until 90 days after you run it", 3},
	{"gh repo delete ghe.example.com/octo/demo", `DON'T KNOW "ghe.example.com/octo/demo" is not the kind of name this command needs`, 5},
	{"docker compose down", `DON'T KNOW the rule does not cover "docker compose down"`, 5},
	{"helm uninstall web", "NO the documentation says it cannot be undone", 4},
	{
		"helm uninstall web --keep-history",
		"IF you can do without everything in the removed resources that did not come from the chart, such as data in volumes and custom objects", 3,
	},
	{"terraform state rm aws_instance.web", "IF you have the backup file and nothing has changed the state since", 3},
	{"terraform -chdir=prod state rm aws_instance.web", "DON'T KNOW -chdir may lead to another place", 5},
	{"aws secretsmanager delete-secret --secret-id db --recovery-window-in-days 7", "UNTIL 7 days after you run it", 0},
	{"aws secretsmanager delete-secret --secret-id db --recovery-window-in-days $DAYS", "DON'T KNOW $DAYS has no quotes and could add options", 5},
	{"aws rds delete-db-instance --db-instance-identifier $DB", "DON'T KNOW $DB has no quotes and could add options", 5},
	{`aws rds delete-db-instance --db-instance-identifier "$DB"`, `DON'T KNOW the rule does not cover "$DB"`, 5},
	{"aws rds delete-db-instance --db-instance-identifier orders", `DON'T KNOW the rule does not cover "orders"`, 5},
	{
		"aws rds delete-db-instance --db-instance-identifier orders --skip-final-snapshot",
		"NO dependable way back, only a chance to recover some of it", 4,
	},
	{"aws ec2 terminate-instances --instance-ids i-1 i-2", `DON'T KNOW "i-2" is not expected after "aws ec2 terminate-instances --instance-i..."`, 5},
	{
		"aws dynamodb delete-table --table-name arn:aws:dynamodb:eu-west-1:123456789012:table/orders",
		`DON'T KNOW "arn:aws:dynamodb:eu-west-1:123456789012:..." is not the kind of name this command needs`, 5,
	},
	{"aws ec2 delete-volume --volume-id vol-1", "IF a Recycle Bin rule covered the volume, until at least 1 day after you run it", 3},
	{"aws ec2 delete-volume --volume-id vol-1 --dry-run", `DON'T KNOW the option --dry-run is not in the rule for "aws ec2 delete-volume"`, 5},
	{
		"aws ec2 deregister-image --image-id ami-1 --delete-associated-snapshots",
		"IF Recycle Bin rules covered the image and its snapshots, until at least 1 day after you run it", 3,
	},
	{"gcloud projects delete my-project", "IF you can do without some of its data, until 30 days after you run it", 3},
	{
		"gcloud iam service-accounts delete ci@demo.iam.gserviceaccount.com",
		"IF Google Cloud still lets you undelete it, until 30 days after you run it", 3,
	},
	{"gcloud storage rm gs://photos/a.jpg", "IF soft delete was on for the bucket, until at least 3 days after you run it", 3},
	{`gcloud storage rm "gs://photos/*"`, `DON'T KNOW the rule does not cover "gs://photos/*"`, 5},
	{"gcloud storage rm -r gs://photos", `DON'T KNOW the option -r is not in the rule for "gcloud storage rm"`, 5},
	{
		"gcloud kms keys versions destroy 1 --key k --keyring r --location global",
		"IF the key is not for imported versions only, until at least 1 day after you run it", 3,
	},
	{"gcloud kms keys versions destroy 1", `DON'T KNOW the rule does not cover "1"`, 5},
	{"gcloud sql instances delete orders --enable-final-backup", "IF the final backup worked, until 30 days after you run it", 3},
	{"gcloud sql instances delete orders", "IF the instance was set to make a final backup, until at least 1 day after you run it", 3},
	{
		"bq rm -f -t shop.orders",
		"IF it was a standard table, not a view or an external table, until at least 2 days after you run it", 3,
	},
	{"bq rm -r -f shop", "IF it was an ordinary dataset, not a linked one or one in AWS or Azure, until at least 2 days after you run it", 3},
	{"bq rm shop.orders", `DON'T KNOW the rule does not cover "shop.orders"`, 5},
	{"az keyvault delete --name prod", "IF soft-delete was on for the vault and nobody purges it, until at least 7 days after you run it", 3},
	{
		"az ad app delete --id 11111111-2222-3333-4444-555555555555",
		"IF it is the app of an organization and nobody has deleted it permanently, until 30 days after you run it", 3,
	},
	{"railway volume delete --volume data", "IF you have the email with the restoration link, until 2 days after you run it", 3},
	{"railway volume delete", "DON'T KNOW the command needs --volume", 5},
}

// answerLine gives the first line, which can go on in a second one.
func answerLine(output string) string {
	first, _, _ := strings.Cut(output, "\n\n")
	return strings.ReplaceAll(strings.TrimSuffix(first, "\n"), "\n  ", " ")
}

func TestTheExamples(t *testing.T) {
	for _, test := range examples {
		r := run(t, command(test.command))
		if r.code != test.code || answerLine(r.stdout) != test.first || r.stderr != "" {
			t.Errorf("%s: got %d %q %q\nwant %d %q", test.command, r.code, answerLine(r.stdout), r.stderr, test.code, test.first)
		}
		asJSON := run(t, command(test.command, "--json"))
		if asJSON.code != r.code || asJSON.stderr != "" {
			t.Errorf("%s: with --json, got %d %q", test.command, asJSON.code, asJSON.stderr)
		}
		presenttest.CheckOutput(t, presenttest.Output{Command: test.command, Text: r.stdout, JSON: asJSON.stdout})
	}
}

// The names on the list are compared with the rules in the test of the speed.
func TestTheListAmongTheExamples(t *testing.T) {
	if r := run(t, command("--list")); r.code != 0 || !strings.Contains(r.stdout, "\nrailway volume delete\n") || r.stderr != "" {
		t.Errorf("got %+v", r)
	}
	r := run(t, command("--list", "--json"))
	if first, _, _ := strings.Cut(r.stderr, "\n"); r.code != 2 || r.stdout != "" || first != "takebacks: --list works only by itself" {
		t.Errorf("with --json: got %+v", r)
	}
}
