package cli

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// listedCommands is what --list prints, written by hand.
const listedCommands = `aws cognito-idp delete-user-pool
aws dynamodb delete-table
aws ec2 delete-snapshot
aws ec2 delete-volume
aws ec2 deregister-image
aws ec2 terminate-instances
aws kms schedule-key-deletion
aws logs delete-log-group
aws organizations close-account
aws rds delete-db-instance
aws s3 rb
aws s3 rm
aws secretsmanager delete-secret
aws sqs purge-queue
az ad app delete
az group delete
az keyvault delete
az keyvault secret delete
bq rm
docker compose down
docker volume rm
gcloud iam service-accounts delete
gcloud kms keys versions destroy
gcloud projects delete
gcloud secrets delete
gcloud sql instances delete
gcloud storage rm
gh repo archive
gh repo delete
git branch
git clean
git push
git reset
git stash clear
git stash drop
helm uninstall
kubectl delete namespace
kubectl delete namespaces
kubectl delete ns
kubectl delete persistentvolumeclaim
kubectl delete persistentvolumeclaims
kubectl delete pvc
npm unpublish
railway volume delete
railway volume remove
railway volume rm
railway volumes delete
railway volumes remove
railway volumes rm
rm
terraform destroy
terraform state rm
`

func TestTheListOfTheCommands(t *testing.T) {
	for _, inTerminal := range []bool{false, true} {
		c := call("--list")
		c.OutputIsTerminal = inTerminal
		if r := c.run(t); r.code != 0 || r.stdout != listedCommands {
			t.Errorf("in a terminal %t: got %d %s\n%s", inTerminal, r.code, r.stderr, r.stdout)
		}
	}

	// It comes from the catalogue that also answers.
	parts := shippedSteps()
	parts.rules = demo.OneWord
	if r := call("--list").runWith(t, parts); r.code != 0 || r.stdout != "erase\n" {
		t.Errorf("with another catalogue: got %d %q", r.code, r.stdout)
	}
}

func TestTheListWithSomethingElse(t *testing.T) {
	for _, arguments := range [][]string{
		{"--list", "--json"}, {"--json", "--list"}, {"--list", archive}, {archive, "--ran", "2h", "--list"}, {"--list", "--list"},
		{"--list", ""}, {"--list", "--help"}, {"--ran", "--list"},
	} {
		if r := call(arguments...).run(t); r.code != 2 || r.stderr != "takebacks: --list works only by itself\n"+helpTip {
			t.Errorf("%q: got %d %q", arguments, r.code, r.stderr)
		}
	}
	for _, argument := range []string{"--list=all", "--list=", "--lists"} {
		if r := call(argument).run(t); r.code != 2 || r.stderr != "takebacks: unknown option "+argument+"\n"+helpTip {
			t.Errorf("%s: got %d %q", argument, r.code, r.stderr)
		}
	}
	if r := piped("--list\n").run(t); r.code != 5 || firstLine(r.stdout) != `DON'T KNOW no rule for "--list"` {
		t.Errorf("on standard input: got %d %q", r.code, firstLine(r.stdout))
	}
}

func TestTheListReadsNoStandardInput(t *testing.T) {
	input := &counting{Reader: strings.NewReader(archive)}
	c := call("--list")
	c.StandardInput, c.InputIsTerminal = input, false
	if r := c.run(t); r.code != 0 || input.read != 0 {
		t.Errorf("got %d after %d bytes", r.code, input.read)
	}
}

func TestAListThatFails(t *testing.T) {
	var stderr bytes.Buffer
	if code := Run(call("--list"), brokenWriter{}, &stderr); code != 1 ||
		stderr.String() != "takebacks: internal error: while writing (the disk is full)\n"+notAnAnswer {
		t.Errorf("got %d\n%s", code, stderr.String())
	}
	stderr.Reset()
	if code := Run(call("--list"), halfWriter{}, &stderr); code != 1 || !strings.Contains(stderr.String(), "while writing (short write)") {
		t.Errorf("a part is missing: got %d\n%s", code, stderr.String())
	}

	parts := shippedSteps()
	parts.rules = func() rules.Catalogue { panic("rules") }
	if r := call("--list").runWith(t, parts); r.code != 1 || !strings.HasPrefix(r.stderr, "takebacks: internal error: while writing (internal/cli/list_test.go:") {
		t.Errorf("a crash: got %d %q", r.code, r.stderr)
	}
}

// hasAnswer asks about a good call of a command, or about the bare name when
// there is no such call.
func hasAnswer(t *testing.T, name string) bool {
	t.Helper()
	command := name
	if i := slices.IndexFunc(shippedCommands, func(c string) bool { return isCallOf(c, name) }); i >= 0 {
		command = shippedCommands[i]
	}
	return call(command).run(t).code != 5
}

func TestEveryCommandOnTheListHasAnAnswer(t *testing.T) {
	list := call("--list").run(t).stdout
	if list == "" {
		t.Error("there is no list")
	}
	for name := range strings.Lines(list) {
		if name = strings.TrimSuffix(name, "\n"); !hasAnswer(t, name) {
			t.Errorf("%s is on the list and has no answer", name)
		}
	}
	if hasAnswer(t, "foo destroy") {
		t.Error("a command without a rule has an answer")
	}
}
