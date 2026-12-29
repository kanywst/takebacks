package engine

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// called is a catalogue with good calls for every rule in it. They are complete,
// the vendor accepts them, and together they reach each outcome.
type called struct {
	name  string
	rules rules.Catalogue
	calls map[string][]string
}

func (c called) ask(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, c.rules)
}

func everyCatalogue() []called {
	return []called{
		{"shipped", rules.Shipped(), map[string][]string{
			"aws cognito-idp delete-user-pool": {"aws cognito-idp delete-user-pool --user-pool-id us-west-2_aaaaaaaaa --region us-west-2"},
			"aws dynamodb delete-table":        {"aws dynamodb delete-table --table-name orders", "aws --profile prod dynamodb delete-table --table-name=orders"},
			"aws ec2 delete-snapshot":          {"aws ec2 delete-snapshot --snapshot-id snap-1", "aws --region eu-west-1 ec2 delete-snapshot --snapshot-id=snap-1"},
			"aws ec2 delete-volume":            {"aws ec2 delete-volume --volume-id vol-1", "aws ec2 delete-volume --volume-id=vol-1 --profile prod"},
			"aws ec2 deregister-image": {
				"aws ec2 deregister-image --image-id ami-1", "aws ec2 deregister-image --image-id ami-1 --no-delete-associated-snapshots",
				"aws ec2 deregister-image --delete-associated-snapshots --image-id=ami-1 --region eu-west-1",
			},
			"aws ec2 terminate-instances": {
				"aws ec2 terminate-instances --instance-ids i-1", "aws ec2 terminate-instances --instance-ids i-1 --force --skip-os-shutdown",
			},
			"aws logs delete-log-group":       {"aws logs delete-log-group --log-group-name /aws/lambda/x"},
			"aws organizations close-account": {"aws organizations close-account --account-id 123456789012 --profile main"},
			"aws rds delete-db-instance": {
				"aws rds delete-db-instance --db-instance-identifier orders --skip-final-snapshot",
				"aws rds delete-db-instance --db-instance-identifier orders --skip-final-snapshot --no-delete-automated-backups",
				"aws rds delete-db-instance --db-instance-identifier orders --final-db-snapshot-identifier last --region eu-west-1",
				"aws rds delete-db-instance --db-instance-identifier orders --final-db-snapshot-identifier=last --no-delete-automated-backups",
				// The service refuses these two for a normal instance. The rule says nothing about them.
				"aws rds delete-db-instance --db-instance-identifier orders",
				"aws rds delete-db-instance --db-instance-identifier orders --skip-final-snapshot --final-db-snapshot-identifier last",
			},
			"aws s3 rb": {"aws s3 rb s3://my-bucket", "aws s3 rb s3://my-bucket --force"},
			"aws secretsmanager delete-secret": {
				"aws secretsmanager delete-secret --secret-id prod/db", "aws secretsmanager delete-secret --secret-id=db --recovery-window-in-days 7",
				"aws secretsmanager delete-secret --secret-id db --force-delete-without-recovery --region eu-west-1",
			},
			"aws kms schedule-key-deletion": {
				"aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7 --region eu-west-1",
				"aws kms schedule-key-deletion --key-id=1234",
				"aws kms schedule-key-deletion --key-id mrk-1234 --pending-window-in-days=30",
			},
			"aws s3 rm": {
				"aws s3 rm s3://my-bucket/report.csv", "aws s3 rm --quiet s3://my-bucket/a/b --profile prod --output json",
				"aws --profile prod s3 rm s3://my-bucket/a/b",
			},
			"aws sqs purge-queue": {"aws sqs purge-queue --queue-url https://sqs.example/orders --region=eu-west-1"},
			"docker volume rm":    {"docker volume rm pgdata", "docker volume rm --force pgdata cache"},
			"docker compose down": {
				"docker compose down -v", "docker compose down web --volumes --rmi local -t 5", "docker compose down -v --rmi=all", "docker compose down --remove-orphans",
			},
			"gh repo archive": {"gh repo archive octo/demo", "gh repo archive --yes", "gh repo archive https://example.com/octo/demo -y"},
			"gh repo delete":  {"gh repo delete octo/demo", "gh repo delete --yes", "gh repo delete https://github.com/octo/demo"},
			"git branch": {
				"git branch -D topic", "git branch -d -f topic fix/a", "git -C ../site branch --delete --force topic", "git branch -d topic",
				"git branch topic main",
			},
			"git clean": {"git clean -fdx", "git clean -f -e keep build", "git clean -nfd", "git -C ../site clean --dry-run"},
			"git push": {
				"git push --force origin main", "git push -f", "git -C ../site push origin main -fu", "git push --force-with-lease origin",
				"git push --force-with-lease --force-if-includes origin fix/a", "git push --force --force-with-lease origin main",
				"git push origin main", "git push", "git push -f origin refs/tags/v1", "git push -f origin tags/v1",
			},
			"git reset":       {"git reset --hard HEAD~3", "git reset HEAD~3 --hard -q", "git -C ../site --no-pager reset --hard", "git reset --quiet HEAD~3"},
			"git stash clear": {"git stash clear", "git -C ../site stash clear"},
			"git stash drop":  {"git stash drop", "git stash drop -q stash@{2}", "git -C ../site stash drop 1"},
			"npm unpublish":   {"npm unpublish octo-demo@1.0.0", "npm unpublish @octo/demo --force", "npm unpublish", "npm unpublish --dry-run octo-demo"},
			"rm":              {"rm -rf build", "rm -i a b", "rm build --recursive"},
			"kubectl delete namespace": {
				"kubectl delete namespace web", "kubectl delete namespace web db --wait --context prod", "kubectl -n x delete namespace web",
			},
			"kubectl delete namespaces": {"kubectl delete namespaces web"},
			"kubectl delete ns":         {"kubectl delete ns web --now"},
			"kubectl delete pvc": {
				"kubectl delete pvc data", "kubectl delete pvc data logs --namespace prod", "kubectl -n prod delete pvc data --timeout=1m",
			},
			"kubectl delete persistentvolumeclaim":  {"kubectl delete persistentvolumeclaim data"},
			"kubectl delete persistentvolumeclaims": {"kubectl delete persistentvolumeclaims data"},
			"helm uninstall": {
				"helm uninstall web", "helm uninstall web db --cascade foreground --wait", "helm uninstall web --keep-history",
				"helm uninstall web db --keep-history --kube-context prod",
			},
			"terraform state rm": {
				"terraform state rm aws_instance.web", "terraform state rm -lock=true -var size=1 module.a 'module.b[0]'",
			},
			"terraform destroy":      {"terraform destroy", "terraform destroy -auto-approve -target=aws_instance.web -var size=1"},
			"gcloud projects delete": {"gcloud projects delete my-project", "gcloud projects delete my-project --quiet --account=ci"},
			"gcloud secrets delete":  {"gcloud secrets delete db --location europe-west1", "gcloud secrets delete projects/a/secrets/db -q"},
			"gcloud iam service-accounts delete": {
				"gcloud iam service-accounts delete ci@my-project.iam.gserviceaccount.com", "gcloud iam service-accounts delete 1234 -q --account ci",
			},
			"gcloud storage rm": {
				"gcloud storage rm gs://photos/2026/a.jpg", "gcloud storage rm gs://photos/a.jpg --continue-on-error --project=main",
			},
			"gcloud kms keys versions destroy": {
				"gcloud kms keys versions destroy 1 --key web --keyring prod --location global",
				"gcloud kms keys versions destroy 1 --location=eu --keyring=prod --key=web --quiet", "gcloud kms keys versions destroy 1",
			},
			"gcloud sql instances delete": {
				"gcloud sql instances delete orders", "gcloud sql instances delete orders --async --final-backup-retention-days 7",
				"gcloud sql instances delete orders --enable-final-backup",
				"gcloud sql instances delete orders --enable-final-backup --final-backup-retention-days=7 --final-backup-description last",
			},
			"bq rm": {
				"bq rm -t shop.orders", "bq --location=EU --project_id main rm --force --table main:shop.orders", "bq rm -r -f shop",
				"bq rm --dataset shop", "bq rm shop.orders", "bq rm -t -r shop.orders", "bq rm -t -d shop.orders",
			},
			"az keyvault delete": {"az keyvault delete --name prod", "az keyvault delete -n prod -g web --subscription main"},
			"az keyvault secret delete": {
				"az keyvault secret delete --vault-name prod --name db", "az keyvault secret delete --vault-name=prod -n db --subscription main",
				"az keyvault secret delete --name db",
			},
			"az group delete":        {"az group delete --name web --yes", "az group delete -g web -f Microsoft.Compute/virtualMachines"},
			"az ad app delete":       {"az ad app delete --id 1234", "az ad app delete --id=api://web/x -o json --verbose"},
			"railway volume delete":  {"railway volume delete --volume data", "railway volume delete -v data -y -p shop -e production -s db --json"},
			"railway volume remove":  {"railway volume remove --volume data"},
			"railway volume rm":      {"railway volume rm -v data --yes"},
			"railway volumes delete": {"railway volumes delete --volume=data"},
			"railway volumes remove": {"railway volumes remove -v data --service db"},
			"railway volumes rm":     {"railway volumes rm -v data"},
		}},
		{"demo.First", demo.First(), map[string][]string{
			"demo delete": {
				"demo delete a/b", "demo delete -f a/b --site north", "demo delete a/b --final", "demo delete a/b --mode fast",
				"demo delete a/b --mode slow", "demo delete setup/b", "demo delete support/b", "demo delete job/b",
				"demo delete part/b", "demo delete unsure/b",
			},
			"demo delete every thing": {"demo delete every thing"},
		}},
		{"demo.Second", demo.Second(), map[string][]string{
			"demo delete": {
				"demo delete never/a", "demo delete gone/a", "demo delete chance/a", "demo delete fine/a", "demo delete week/a",
				"demo delete month/a", "demo delete some/a", "demo delete range/a", "demo delete later/a", "demo delete slow/a", "demo delete setup/a",
				"demo delete blind/a", "demo delete today/a", "demo delete support/a", "demo delete cleanup/a", "demo delete part/a",
				"demo delete usual/a", "demo delete unknown/a", "demo -C ../site delete --force month/a --place north",
			},
			"demo clear": {
				"demo clear", "demo clear north", "demo clear north lamp", "demo clear north lamp vase --purge",
				"demo -C ../site clear north lamp --place west",
			},
			"demo drop":   {"demo drop a", "demo drop a --purge"},
			"demo wipe":   {"demo wipe a", "demo wipe"},
			"demo close":  {"demo close a", "demo close a --mode soft", "demo close a --mode=slow", "demo close a --mode hard"},
			"demo seal":   {"demo seal a", "demo seal a --mode soft", "demo seal a --mode slow"},
			"demo keep":   {"demo keep a", "demo keep a --mode usual", "demo keep a --mode timed"},
			"demo expire": {"demo expire --name a", "demo expire --name=a --days 7", "demo expire --days=30 --name a"},
		}},
		{"demo.OneWord", demo.OneWord(), map[string][]string{
			"erase": {"erase build", "erase -rf build", "erase --shelf north -r --force a b"},
		}},
	}
}

// missingCalls names each outcome of each rule that no good call reaches. To see
// which one was taken, it gives one outcome after the other an answer of its own.
func missingCalls(all []rules.Rule, calls map[string][]string) []string {
	var missing []string
	for _, rule := range all {
		for i, outcome := range rule.Outcomes {
			marked := rule
			marked.Outcomes = slices.Clone(rule.Outcomes)
			marked.Outcomes[i] = rules.Outcome{CaseName: outcome.CaseName, AppliesWhen: outcome.AppliesWhen, WayBack: rules.OnlyAChance}
			for j := range marked.Outcomes {
				if j != i {
					marked.Outcomes[j].WayBack = rules.NotCertain
				}
			}
			reached := slices.ContainsFunc(calls[rule.CommandName], func(call string) bool {
				return Ask(Question{CommandText: call, Now: now, Zone: zone}, rules.New(marked)).Results[0].Reason == OnlyAChance
			})
			if !reached {
				missing = append(missing, rule.CommandName+": "+outcome.CaseName)
			}
		}
	}
	return missing
}

func TestEveryOutcomeHasAGoodCall(t *testing.T) {
	for _, c := range everyCatalogue() {
		all := c.rules.All()
		if len(all) == 0 {
			t.Fatalf("%s has no rule", c.name)
		}
		if missing := missingCalls(all, c.calls); len(missing) > 0 {
			t.Errorf("%s: no good call for %q", c.name, missing)
		}
	}
	// The check itself notices a rule that nobody thought of.
	if missing := missingCalls([]rules.Rule{demoDeleteAll()}, nil); len(missing) != 1 {
		t.Errorf("got %q", missing)
	}
}

// rank goes from the best answer to the one that claims nothing.
func rank(v Verdict) int {
	return slices.Index([]Verdict{Yes, Until, If, No, DontKnow}, v)
}

// helped says whether the second answer promises more than the first one. The
// limit of a NO is no promise: it only says when the time was over.
func helped(before, after ThingResult) bool {
	if rank(after.Verdict) < rank(before.Verdict) {
		return true
	}
	return after.Verdict != No && before.Limit != nil && after.Limit != nil && after.Limit.Period > before.Limit.Period
}

// momentsFor gives the times at which an answer is looked at: without --ran, one
// second before the end, at the end and long after it.
func momentsFor(periods ...time.Duration) []*time.Time {
	moments := []*time.Time{nil, ago(400 * day)}
	for _, period := range periods {
		moments = append(moments, ago(period-time.Second), ago(period))
	}
	return moments
}

func periodOf(r ThingResult) time.Duration {
	if r.Limit == nil {
		return day // any moment will do
	}
	return r.Limit.Period
}

func insertAt(words []string, position int, more string) string {
	return strings.Join(slices.Insert(slices.Clone(words), position, more), " ")
}

var openWords = []string{"$X", `"$X"`, "${X}", `"${X:-7}"`, `"$@"`, "$@", "*", "{a,b}"}

// variants are the call with something in it that is not certain. The first ones
// have an option that no rule knows.
func variants(call string) (unknownOption, open []string) {
	words := strings.Fields(call)
	for position := 1; position <= len(words); position++ {
		for _, option := range []string{"--not-in-the-rule", "--not-in-the-rule=1", "-Z"} {
			unknownOption = append(unknownOption, insertAt(words, position, option))
		}
		for _, more := range append([]string{"--$X", `"--$X"`, `--not-in-the-rule="$X"`}, openWords...) {
			open = append(open, insertAt(words, position, more))
		}
	}
	for i, word := range words {
		change := func(to string) {
			changed := slices.Clone(words)
			changed[i] = to
			open = append(open, strings.Join(changed, " "))
		}
		name, _, hasValue := strings.Cut(word, "=")
		for _, value := range openWords {
			change(value)
			change(word[:len(word)/2] + value)
			change(word + value)
			if hasValue {
				change(name + "=" + value)
			}
		}
	}
	return unknownOption, open
}

func TestNothingMakesAnAnswerBetter(t *testing.T) {
	compared := 0
	for _, c := range everyCatalogue() {
		for _, rule := range c.rules.All() {
			for _, call := range c.calls[rule.CommandName] {
				unknownOptions, open := variants(call)
				for _, ran := range momentsFor(periodOf(onlyResult(t, c.ask(call, nil)))) {
					before := onlyResult(t, c.ask(call, ran))
					for _, changed := range slices.Concat(unknownOptions, open) {
						after := c.ask(changed, ran).Results[0]
						compared++
						if helped(before, after) {
							t.Error(betterAnswer(rule.CommandName, call, changed, ran, before, after))
						}
					}
					for _, changed := range unknownOptions {
						if after := c.ask(changed, ran).Results[0]; after.Verdict != DontKnow {
							t.Errorf("%q: got %v, want DontKnow", changed, after.Verdict)
						}
					}
				}
			}
		}
	}
	if compared < 10_000 {
		t.Errorf("only %d commands were compared", compared)
	}
}

func TestWhatCountsAsBetter(t *testing.T) {
	week, month := &Limit{Period: 7 * day}, &Limit{Period: 30 * day}
	for _, test := range []struct {
		before, after ThingResult
		want          bool
	}{
		{ThingResult{Verdict: No}, ThingResult{Verdict: DontKnow}, false},
		{ThingResult{Verdict: DontKnow}, ThingResult{Verdict: No}, true},
		{ThingResult{Verdict: No}, ThingResult{Verdict: If}, true},
		{ThingResult{Verdict: If}, ThingResult{Verdict: Until}, true},
		{ThingResult{Verdict: If}, ThingResult{Verdict: Yes}, true},
		{ThingResult{Verdict: Until, Limit: week}, ThingResult{Verdict: Yes}, true},
		{ThingResult{Verdict: Until, Limit: week}, ThingResult{Verdict: Until, Limit: month}, true},
		{ThingResult{Verdict: Until, Limit: month}, ThingResult{Verdict: Until, Limit: week}, false},
		{ThingResult{Verdict: Until, Limit: week}, ThingResult{Verdict: DontKnow, Limit: month}, true},
		// Both are over. The later end is the one that is certain.
		{ThingResult{Verdict: No, Limit: week}, ThingResult{Verdict: No, Limit: month}, false},
	} {
		if got := helped(test.before, test.after); got != test.want {
			t.Errorf("%v to %v: got %v", test.before.Verdict, test.after.Verdict, got)
		}
	}
	if (ThingResult{}).Verdict != DontKnow {
		t.Error("a forgotten verdict has to be DontKnow")
	}
}
