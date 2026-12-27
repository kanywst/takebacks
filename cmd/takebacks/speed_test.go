package main

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

const (
	maxBytes = 65536
	limit    = 200 * time.Millisecond
)

// judge needs at least 100 times, of which 95 in 100 have to be within the limit.
func judge(t *testing.T, what string, times []time.Duration) {
	t.Helper()
	if len(times) < 100 {
		t.Fatalf("%s: there are only %d times", what, len(times))
	}
	slices.Sort(times)
	needed := (len(times)*95 + 99) / 100 // rounded up
	t.Logf("%s: %d runs, the middle one took %v, the slowest five %v", what, len(times), times[len(times)/2], times[len(times)-5:])
	if times[needed-1] > limit {
		t.Errorf("%s: %d of %d runs have to take %v or less, but number %d took %v", what, needed, len(times), limit, needed, times[needed-1])
	}
}

func timed(t *testing.T, input string, code int, arguments ...string) time.Duration {
	t.Helper()
	c := command(arguments...)
	if input != "" {
		c.Stdin = strings.NewReader(input)
	}
	start := time.Now()
	r := run(t, c)
	took := time.Since(start)
	if r.code != code {
		t.Fatalf("got exit code %d, want %d", r.code, code)
	}
	return took
}

// oneForEachName has a command for every name that the program knows, what may
// follow the name, and the exit code.
var oneForEachName = []struct {
	name, rest string
	code       int
}{
	{"aws cognito-idp delete-user-pool", " --user-pool-id us-west-2_aaaaaaaaa", 3},
	{"aws dynamodb delete-table", " --table-name orders", 3},
	{"aws ec2 delete-snapshot", " --snapshot-id snap-1", 3},
	{"aws ec2 delete-volume", " --volume-id vol-1", 3},
	{"aws ec2 deregister-image", " --image-id ami-1 --delete-associated-snapshots", 3},
	{"aws ec2 terminate-instances", " --instance-ids i-1234567890abcdef0", 4},
	{"aws kms schedule-key-deletion", " --key-id 1234 --pending-window-in-days 7", 0},
	{"aws logs delete-log-group", " --log-group-name /aws/lambda/x", 4},
	{"aws organizations close-account", " --account-id 123456789012", 3},
	{"aws rds delete-db-instance", " --db-instance-identifier orders --final-db-snapshot-identifier last", 3},
	{"aws s3 rb", " s3://my-bucket --force", 4},
	{"aws s3 rm", " s3://my-bucket/report.csv", 3},
	{"aws secretsmanager delete-secret", " --secret-id prod/db", 0},
	{"aws sqs purge-queue", " --queue-url https://sqs.example/orders", 4},
	{"az ad app delete", " --id 11111111-2222-3333-4444-555555555555", 3},
	{"az group delete", " --name web", 4},
	{"az keyvault delete", " --name prod", 3},
	{"az keyvault secret delete", " --vault-name prod --name db", 3},
	{"bq rm", " -f -t shop.orders", 3},
	{"docker compose down", " --volumes", 4},
	{"docker volume rm", " pgdata", 4},
	{"gcloud iam service-accounts delete", " ci@my-project.iam.gserviceaccount.com", 3},
	{"gcloud kms keys versions destroy", " 1 --key web --keyring prod --location global", 3},
	{"gcloud projects delete", " my-project", 3},
	{"gcloud secrets delete", " db", 4},
	{"gcloud sql instances delete", " orders --enable-final-backup", 3},
	{"gcloud storage rm", " gs://photos/a.jpg", 3},
	{"gh repo archive", " octo/demo", 0},
	{"gh repo delete", " octo/demo", 3},
	{"git branch", " -D topic", 3},
	{"git clean", " -fdx", 4},
	{"git push", " -f origin main", 3},
	{"git reset", " --hard HEAD~3", 3},
	{"git stash clear", "", 4},
	{"git stash drop", "", 4},
	{"helm uninstall", " web --keep-history", 3},
	{"kubectl delete namespace", " web", 4},
	{"kubectl delete namespaces", " web", 4},
	{"kubectl delete ns", " web", 4},
	{"kubectl delete pvc", " data", 3},
	{"kubectl delete persistentvolumeclaim", " data", 3},
	{"kubectl delete persistentvolumeclaims", " data", 3},
	{"npm unpublish", " octo-demo@1.0.0", 4},
	{"railway volume delete", " --volume data", 3},
	{"railway volume remove", " --volume data", 3},
	{"railway volume rm", " --volume data", 3},
	{"railway volumes delete", " --volume data", 3},
	{"railway volumes remove", " --volume data", 3},
	{"railway volumes rm", " --volume data", 3},
	{"rm", " -rf build", 4},
	{"terraform destroy", "", 4},
	{"terraform state rm", " aws_instance.web", 3},
}

func TestEveryNameHasACommandForTheSpeedTest(t *testing.T) {
	var got, want []string
	for _, test := range oneForEachName {
		got = append(got, test.name)
		if r := run(t, command(test.name+test.rest)); r.code != test.code {
			t.Errorf("%s: got exit code %d, want %d", test.name+test.rest, r.code, test.code)
		}
	}
	for _, rule := range rules.Shipped().All() {
		want = append(want, rule.CommandName)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if r := run(t, command("--list")); r != (result{0, strings.Join(got, "\n") + "\n", ""}) {
		t.Errorf("--list: got %+v", r)
	}
}

func TestSpeedOfAnswers(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	for what, options := range forms {
		var times []time.Duration
		for range 5 {
			for _, test := range oneForEachName {
				times = append(times, timed(t, "", test.code, append([]string{test.name + test.rest}, options...)...))
			}
		}
		judge(t, "a command for each name "+what, times)
	}
	var times []time.Duration
	for range 100 {
		times = append(times, timed(t, "", 0, "--list"))
	}
	judge(t, "the list", times)
}

var forms = map[string][]string{"as text": nil, "as JSON": {"--json"}}

// manyNames fills the longest command with the shortest names there are.
func manyNames() string {
	const signs = "abcdefghijklmnopqrstuvwxyz0123456789"
	var names []string
	for _, a := range signs {
		names = append(names, string(a))
		for _, b := range signs {
			names = append(names, string(a)+string(b))
			for _, c := range signs {
				names = append(names, string(a)+string(b)+string(c))
			}
		}
	}
	slices.SortFunc(names, func(a, b string) int { return len(a) - len(b) })
	text := "docker volume rm " + strings.Join(names, " ")
	return text[:strings.LastIndexByte(text[:maxBytes+1], ' ')]
}

func TestSpeedOfManyThings(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	text := manyNames()
	if count := len(strings.Fields(text)); len(text) < maxBytes-4 || len(text) > maxBytes || count < 16000 {
		t.Fatalf("the text has %d bytes and %d words", len(text), count)
	}
	for what, options := range forms {
		var times []time.Duration
		for range 100 {
			times = append(times, timed(t, text, 4, options...))
		}
		judge(t, "many things "+what, times)
	}
}

func TestSpeedOfLongText(t *testing.T) {
	if os.Getenv("TAKEBACKS_RUNNER_TESTS") == "" {
		t.Skip("it measures time, and runs only when TAKEBACKS_RUNNER_TESTS is set")
	}
	const oneName, manyPieces = "aws s3 rm s3://my-bucket/", "docker volume rm "
	pieces := strings.Repeat(`'a'"a"`, maxBytes/6)
	pieces = manyPieces + pieces[:(maxBytes-len(manyPieces))/6*6]
	for what, test := range map[string]struct {
		text string
		code int
	}{
		"one long name":     {oneName + strings.Repeat("k", maxBytes-len(oneName)), 3},
		"many small pieces": {pieces + strings.Repeat("a", maxBytes-len(pieces)), 4},
	} {
		if len(test.text) != maxBytes {
			t.Fatalf("%s: the text has %d bytes", what, len(test.text))
		}
		var times []time.Duration
		for range 100 {
			times = append(times, timed(t, test.text, test.code))
		}
		judge(t, what, times)
	}
}
