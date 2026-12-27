package engine

import (
	"slices"
	"testing"
	"time"
)

type badCall struct {
	command, reason, part, before string
}

func checkRefusals(t *testing.T, ask func(string, *time.Time) Answer, tests []badCall) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.command, func(t *testing.T) {
			got := onlyResult(t, ask(test.command, nil))
			if got.Verdict != DontKnow || string(got.Reason) != test.reason || got.Part != test.part || got.BeforePart != test.before {
				t.Errorf("got %v %q, part %q, before %q\nwant DontKnow %q, part %q, before %q",
					got.Verdict, got.Reason, got.Part, got.BeforePart, test.reason, test.part, test.before)
			}
			if got.Limit != nil || got.Checks != nil || got.UndoSteps != nil || got.Losses != nil || got.Notes != nil ||
				got.Tried != nil || got.Sources != nil || got.PagesRead != nil || got.CommandQuotes != nil || got.Condition != "" {
				t.Errorf("it shows something from a rule: %+v", got)
			}
			facts := []Fact{
				"condition", "period_seconds", "at_least", "until", "until_latest", "seconds_left", "check", "undo", "lost",
			}
			if !slices.Equal(got.Unknown, facts) {
				t.Errorf("unknown facts: %q", got.Unknown)
			}
		})
	}
}

func TestShellSyntaxComesBeforeEveryRule(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{"docker volume rm pgdata && echo done", "several-commands", "&&", ""},
		{"docker volume rm pgdata; echo done", "several-commands", ";", ""},
		{"docker volume rm pgdata\necho done", "several-commands", "\n", ""},
		{"aws s3 rm s3://b/a --fast | cat", "pipe", "|", ""},
		{"docker volume rm pgdata > out", "redirect", ">", ""},
		{"for v in a; do docker volume rm $v; done", "loop", "for", ""},
		{"docker volume rm pgdata &", "background-job", "&", ""},
		{"docker volume rm $(cat names)", "command-substitution", "$(", ""},
		{"docker volume rm `cat names`", "command-substitution", "`", ""},
		{"AWS_PROFILE=prod aws s3 rm s3://b/a", "assignment-before", "AWS_PROFILE", ""},
		{"docker volume rm 'pgdata", "unclosed-quote", "'", ""},
		{"if true", "other-shell-syntax", "if", ""},
	})
}

func TestTheCommandItself(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{"$CMD rm x", "command-in-variable", "$CMD", ""},
		{`"$@"`, "command-in-variable", `"$@"`, ""},
		{"do*er volume rm x", "command-in-variable", "do*er", ""},
		{"~/docker volume rm x", "other-program", "~/docker", ""},
		{"/tmp/rm -rf build", "other-program", "/tmp/rm", ""},
		{"./docker volume rm pgdata", "other-program", "./docker", ""},
		{"foo destroy everything", "no-rule", "foo destroy", ""},
		{"foo", "no-rule", "foo", ""},
		{"foo --all", "no-rule", "foo", ""},
		{"foo $X", "no-rule", "foo", ""},
		{"--help", "no-rule", "--help", ""},
		{"''", "no-rule", "", ""},
	})
}

func TestOneLeadingSudo(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{"sudo aws s3 rm s3://my-bucket/report.csv", "sudo-other-account", "sudo", ""},
		{"sudo aws s3 rm --fast", "sudo-other-account", "sudo", ""},
		{"sudo -u other docker volume rm pgdata", "sudo-option", "-u", ""},
		{"sudo sudo docker volume rm pgdata", "sudo-twice", "sudo", ""},
		{"sudo A=b docker volume rm pgdata", "assignment-before", "A", ""},
		{`sudo A="$X" docker volume rm pgdata`, "assignment-before", "A", ""},
		{"sudo", "no-rule", "sudo", ""},
		{"sudo $CMD", "command-in-variable", "$CMD", ""},
		{"sudo /bin/docker volume rm x", "other-program", "/bin/docker", ""},
		{"sudo foo destroy", "no-rule", "foo destroy", ""},
	})
	plain, withSudo := onlyResult(t, askShipped("docker volume rm pgdata", nil)), onlyResult(t, askShipped("sudo docker volume rm pgdata", nil))
	if withSudo.Verdict != No || withSudo.Reason != plain.Reason || !slices.Equal(withSudo.Losses, plain.Losses) {
		t.Errorf("sudo changed the answer: %+v", withSudo)
	}
}

func TestTheNameOfTheRule(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{`docker "$X"`, "command-in-variable", `"$X"`, ""},
		{"docker volume $X pgdata", "command-in-variable", "$X", ""},
		{`docker ps "$X"`, "no-rule", "docker ps", ""},
		{"aws s3 cp a b", "no-rule", "aws s3 cp", ""},
		{"aws s3 --quiet rm", "no-rule", "aws s3", ""},
		{"docker", "no-rule", "docker", ""},
		{"docker volume", "no-rule", "docker volume", ""},
		{"docker volume rmx pgdata", "no-rule", "docker volume rmx", ""},
		{"Docker volume rm pgdata", "no-rule", "Docker volume", ""},
	})
	checkRefusals(t, askDemo, []badCall{
		{"demo delete every $X", "command-in-variable", "$X", ""},
		{"demo delete every thing now", "unexpected-word", "now", "demo delete every thing"},
	})
	if got := askDemo("demo delete every thing", nil).RuleName; got != "demo delete every thing" {
		t.Errorf("the longest name has to win, got %q", got)
	}
	if got := askDemo("demo delete every", nil).RuleName; got != "demo delete" {
		t.Errorf("a longer name that does not fit must not count, got %q", got)
	}
}

func TestOptions(t *testing.T) {
	const kms = "aws kms schedule-key-deletion "
	checkRefusals(t, askShipped, []badCall{
		{"aws s3 rm s3://my-bucket/report.csv --fast", "unknown-option", "--fast", ""},
		{"aws s3 rm s3://my-bucket/report.csv --fast=very", "unknown-option", "--fast", ""},
		{"aws s3 rm s3://my-bucket/report.csv --recursive", "unknown-option", "--recursive", ""},
		{"aws s3 rm --quiet=yes s3://b/a", "unknown-option", "--quiet=yes", ""},
		{kms + "--key 1234", "unknown-option", "--key", ""},
		{"docker volume rm -ff pgdata", "unknown-option", "-ff", ""},
		{"docker volume rm --Force pgdata", "unknown-option", "--Force", ""},
		{kms + "--key-id 1234 --key-id 5678", "repeated-option", "--key-id", ""},
		{"docker volume rm -f --force pgdata", "repeated-option", "--force", ""},
		{kms + "--key-id", "incomplete", "--key-id", ""},
		{kms + "--key-id --debug", "incomplete", "--key-id", ""},
		{kms + "--key-id=", "incomplete", "--key-id", ""},
		{kms + "--key-id ''", "incomplete", "--key-id", ""},
		{kms + "--key-id 1234 --pending-window-in-days 5", "value-not-accepted", "5", "--pending-window-in-days"},
		{kms + "--key-id 1234 --pending-window-in-days=31", "value-not-accepted", "31", "--pending-window-in-days"},
		{kms + "--key-id 1234 --pending-window-in-days 07", "value-not-accepted", "07", "--pending-window-in-days"},
		{kms + "--key-id 1234 --pending-window-in-days 7.0", "value-not-accepted", "7.0", "--pending-window-in-days"},
		{kms + "--key-id 1234 --pending-window-in-days +7", "value-not-accepted", "+7", "--pending-window-in-days"},
		{kms + "--key-id 1234 --pending-window-in-days 99999999999999999999", "value-not-accepted", "99999999999999999999", "--pending-window-in-days"},
		{"aws s3 rm s3://b/a --endpoint-url https://x", "place-option", "--endpoint-url", ""},
		{"aws s3 rm s3://b/a --endpoint-url", "place-option", "--endpoint-url", ""},
	})
	checkRefusals(t, askDemo, []badCall{
		{"demo delete a/b --host x", "place-option", "--host", ""},
		{"demo delete a/b --color blue", "value-not-accepted", "blue", "--color"},
		{"demo delete a/b -fx", "unknown-option", "-x", ""},
		{"demo delete a/b -ff", "repeated-option", "-f", ""},
		{"demo delete a/b -mf", "unknown-option", "-mf", ""},
		{"demo delete a/b -qm", "incomplete", "-m", ""},
	})
	for _, command := range []string{
		"demo delete a/b -f -q", "demo delete a/b -fq", "demo delete -qf a/b", "demo delete a/b -fm slow", "demo delete a/b -m=slow",
		"demo delete a/b --color off", "demo delete -- a/b", "demo delete -f -- a/b",
	} {
		if got := onlyResult(t, askDemo(command, nil)); got.Verdict != Yes {
			t.Errorf("%s: got %v %q, want Yes", command, got.Verdict, got.Reason)
		}
	}
}

func TestThings(t *testing.T) {
	const kms = "aws kms schedule-key-deletion --key-id "
	checkRefusals(t, askShipped, []badCall{
		{"gh repo archive octo/demo now", "unexpected-word", "now", "gh repo archive octo/demo"},
		{"aws sqs purge-queue orders", "unexpected-word", "orders", "aws sqs purge-queue"},
		{"aws s3 rm s3://my-bucket", "value-not-accepted", "s3://my-bucket", ""},
		{"aws s3 rm s3://my-bucket/", "value-not-accepted", "s3://my-bucket/", ""},
		{"aws s3 rm report.csv", "value-not-accepted", "report.csv", ""},
		{"gh repo archive git@github.com:octo/demo", "value-not-accepted", "git@github.com:octo/demo", ""},
		{kms + "alias/my-key", "value-not-accepted", "alias/my-key", ""},
		{"aws sqs purge-queue --queue-url orders", "value-not-accepted", "orders", ""},
		{"docker volume rm ''", "value-not-accepted", "", ""},
		{"docker volume rm", "incomplete", "", "volume"},
		{"aws kms schedule-key-deletion", "incomplete", "", "--key-id"},
		{"aws s3 rm --quiet", "incomplete", "", "S3 object"},
	})
	for command, want := range map[string][]string{
		"demo delete a/b c/d":      {"a/b", "c/d"},
		"demo delete -- --force/a": {"--force/a"},
	} {
		if got := onlyResult(t, askDemo(command, nil)); got.Verdict != Yes || !slices.Equal(got.Things, want) {
			t.Errorf("%s: got %v %q for %q", command, got.Verdict, got.Reason, got.Things)
		}
	}
}

func TestTheEndOfTheOptions(t *testing.T) {
	got := onlyResult(t, askShipped("sudo docker volume rm -f -- pgdata", nil))
	if got.Verdict != No || got.Reason != "not-mentioned" || !slices.Equal(got.Things, []string{"pgdata"}) {
		t.Errorf("got %+v", got)
	}
	checkRefusals(t, askShipped, []badCall{
		{"aws s3 rm -- s3://b/a", "unexpected-word", "--", "aws s3 rm"},
	})
}

// The first version could not judge any of these.
func TestWhatHadNoAnswerBefore(t *testing.T) {
	const kms = "aws kms schedule-key-deletion --key-id "
	for command, want := range map[string]Verdict{
		kms + "1234 --pending-window-in-days $DAYS": Until,
		kms + "1234 --pending-window-in-days=$DAYS": Until,
		kms + `"$KEY"`:                          Until,
		"docker volume rm pg*":                  No,
		"docker volume rm {a,b}":                No,
		"docker volume rm ~":                    No,
		`docker volume rm "$@"`:                 No,
		"docker volume rm pgdata cache":         No,
		"aws s3 rm 's3://x;reboot/a'":           If,
		"aws s3 rm s3://b/-a":                   If,
		"aws s3 rm s3://b/a --region 'x;y'":     If,
		"aws --region eu-west-1 s3 rm s3://b/a": If,
	} {
		if got := onlyResult(t, askShipped(command, nil)); got.Verdict != want {
			t.Errorf("%s: got %v %q, want %v", command, got.Verdict, got.Reason, want)
		}
	}
	checkRefusals(t, askShipped, []badCall{
		{"docker volume rm -$X", "variable-as-option", "-$X", ""},
		{"aws s3 rm s3://b/a --region $R", "unquoted-variable", "$R", ""},
	})
	// No case of the rule has this mode.
	checkRefusals(t, askDemo, []badCall{{"demo delete a/b --mode 'x y'", "case-not-covered", "a/b", ""}})
}

func TestTheFirstProblemFromTheLeftIsNamed(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{"aws s3 rm $X --fast", "unquoted-variable", "$X", ""},
		{"aws s3 rm --fast $X", "unknown-option", "--fast", ""},
		{"docker volume rm --fast", "unknown-option", "--fast", ""},
		{"aws kms schedule-key-deletion --key-id mrk-1 --pending-window-in-days 5", "value-not-accepted", "5", "--pending-window-in-days"},
		{"/bin/aws $X | cat", "pipe", "|", ""},
	})
}

func TestOneCommandInDifferentSpellings(t *testing.T) {
	want := onlyResult(t, askShipped("aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7", ago(2*time.Hour)))
	if want.Verdict != Until {
		t.Fatalf("got %v %q", want.Verdict, want.Reason)
	}
	for _, command := range []string{
		"aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days=7",
		"aws kms schedule-key-deletion \\\n  --key-id 1234 --pending-window-in-days 7",
		"aws kms schedule-key-deletion --pending-window-in-days 7 --key-id=1234",
		`aws 'kms' "schedule-key-deletion" --key-id '1234' --pending-window-in-days "7"`,
	} {
		got := onlyResult(t, askShipped(command, ago(2*time.Hour)))
		if got.Verdict != Until || !got.Limit.End.Equal(*want.Limit.End) || !slices.Equal(got.UndoSteps, want.UndoSteps) {
			t.Errorf("%s: got %+v", command, got)
		}
	}
}
