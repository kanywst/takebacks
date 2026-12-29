package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
	"github.com/kanywst/takebacks/internal/shell"
)

func askSecond(command string, ranAt *time.Time) Answer {
	return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, demo.Second())
}

const kms = "aws kms schedule-key-deletion "

func TestAnOpenWordInTheCommandName(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{"$CMD volume rm pgdata", "command-in-variable", "$CMD", ""},
		{"do*er volume rm x", "command-in-variable", "do*er", ""},
		{"{docker,podman} volume rm x", "command-in-variable", "{docker,podman}", ""},
		{"sudo do*er volume rm x", "command-in-variable", "do*er", ""},
		{"~/docker volume rm x", "other-program", "~/docker", ""},
		{`docker "$X"`, "command-in-variable", `"$X"`, ""},
		{"docker volume $X pgdata", "command-in-variable", "$X", ""},
		{"docker volume r* pgdata", "command-in-variable", "r*", ""},
		{"docker {volume,network} rm x", "command-in-variable", "{volume,network}", ""},
		// No command name goes on after docker ps.
		{`docker ps "$X"`, "no-rule", "docker ps", ""},
	})
	checkRefusals(t, askDemo, []badCall{{"demo delete every $X", "command-in-variable", "$X", ""}})
}

func TestOptionsBeforeTheSubcommand(t *testing.T) {
	const object = "s3 rm s3://b/a"
	checkRefusals(t, askShipped, []badCall{
		// Its value can add words, so even the command could be another one.
		{"aws --region $R " + object, "unquoted-variable", "$R", ""},
		{"aws --region=$R " + object, "unquoted-variable", "--region=$R", ""},
		{`aws --region "$@" ` + object, "list-variable", `"$@"`, ""},
		{"aws --region eu-* " + object, "wildcard", "eu-*", ""},
		{"aws --region {a,b} " + object, "braces", "{a,b}", ""},
		{"aws --region $R sqs purge-queue --queue-url https://q", "unquoted-variable", "$R", ""},

		{"aws --foo " + object, "unknown-option", "--foo", "aws"},
		{"aws --foo=1 " + object, "unknown-option", "--foo", "aws"},
		{"aws --quiet " + object, "unknown-option", "--quiet", "aws"},
		{"docker --force volume rm x", "unknown-option", "--force", "docker"},
		{`aws "--re$X" ` + object, "variable-as-option", `"--re$X"`, ""},
		{"aws -$X " + object, "unquoted-variable", "-$X", ""},

		{"aws --region eu-west-1 --region x " + object, "repeated-option", "--region", ""},
		{"aws --region eu-west-1 " + object + " --region x", "repeated-option", "--region", ""},
		{"aws --endpoint-url https://x " + object, "place-option", "--endpoint-url", ""},
		{"aws --region --debug " + object, "incomplete", "--region", ""},
		{"aws --region= " + object, "incomplete", "--region", ""},
		{"aws --debug=1 " + object, "unknown-option", "--debug=1", ""},

		{"aws --region eu-west-1 s3 cp a b", "no-rule", "aws s3 cp", ""},
		{"aws --region", "no-rule", "aws", ""},
		{"aws s3 --region x rm s3://b/a", "no-rule", "aws s3", ""},
		{"foo --region x bar", "no-rule", "foo", ""},
		{"sudo aws --region x " + object, "sudo-other-account", "sudo", ""},
	})
	checkRefusals(t, askSecond, []badCall{
		{"demo -C x drop a", "unknown-option", "-C", ""}, // only another rule knows it
		{"demo delete -C x week/a", "unknown-option", "-C", ""},
		{"demo --place x delete --place y week/a", "repeated-option", "--place", ""},
		{"demo --force delete week/a", "unknown-option", "--force", "demo"},
	})
	for _, command := range []string{"aws --region eu-west-1 " + object, "aws --debug --region=eu-west-1 " + object, `aws --region "$R" ` + object} {
		if got := onlyResult(t, askShipped(command, nil)); got.Verdict != If {
			t.Errorf("%s: got %v %q", command, got.Verdict, got.Reason)
		}
	}
}

func TestAWordThatCanAddWords(t *testing.T) {
	const window = kms + "--key-id 1234 --pending-window-in-days "
	checkRefusals(t, askShipped, []badCall{
		{"aws s3 rm $URL", "unquoted-variable", "$URL", ""},
		{`aws s3 rm "$@"`, "list-variable", `"$@"`, ""},
		// bash or zsh makes several words of these, even in double quotes.
		{`aws s3 rm $=URL`, "list-variable", `$=URL`, ""},
		{`aws s3 rm "$=URL"`, "list-variable", `"$=URL"`, ""},
		{`aws s3 rm "$URLS[@]"`, "list-variable", `"$URLS[@]"`, ""},
		{`aws s3 rm "${=URL}"`, "list-variable", `"${=URL}"`, ""},
		{`aws s3 rm "${(@)URLS}"`, "list-variable", `"${(@)URLS}"`, ""},
		{`aws s3 rm "${!URL}"`, "list-variable", `"${!URL}"`, ""},
		{`aws s3 rm "${URL:-$@}"`, "list-variable", `"${URL:-$@}"`, ""},
		{`aws s3 rm !$`, "list-variable", `!$`, ""},
		{`aws s3 rm "${X:-!!}"`, "list-variable", `"${X:-!!}"`, ""},
		{`aws s3 rm s3://b/a "$=MORE"`, "list-variable", `"$=MORE"`, ""},
		{"aws s3 rm s3://b/*", "wildcard", "s3://b/*", ""},
		{"aws s3 rm s3://b/{a,b}", "braces", "s3://b/{a,b}", ""},
		{"aws s3 rm s3://b/a --region $R", "unquoted-variable", "$R", ""},
		{"aws s3 rm s3://b/a --region=$R", "unquoted-variable", "--region=$R", ""},
		// The first piece from the left gives the reason.
		{"aws s3 rm s3://b/$X{a,b}*", "unquoted-variable", "s3://b/$X{a,b}*", ""},
		{"aws s3 rm s3://b/*{a,b}$X", "wildcard", "s3://b/*{a,b}$X", ""},
		{`aws s3 rm "s3://b/$A"/$B`, "unquoted-variable", `"s3://b/$A"/$B`, ""},

		{kms + "--key-id $KEY", "unquoted-variable", "$KEY", ""},
		{kms + "--key-id 1234 $X", "unquoted-variable", "$X", ""},
		{kms + "--key-id $引数", "unquoted-variable", "$引数", ""},
		{kms + `--key-id "$引数[@]"`, "list-variable", `"$引数[@]"`, ""},
		{kms + "--key-id 12*", "wildcard", "12*", ""},
		// Only a variable may stand for the period without quotes.
		{window + `"$@"`, "list-variable", `"$@"`, ""},
		{window + "{7,8}", "braces", "{7,8}", ""},
		{window + "*", "wildcard", "*", ""},
		{window + "$A{7,8}", "unquoted-variable", "$A{7,8}", ""},
		{window + "$DAYS $X", "unquoted-variable", "$X", ""},
	})
	checkRefusals(t, askSecond, []badCall{
		{"demo drop $X", "unquoted-variable", "$X", ""},
		{"demo drop a --purge $X", "unquoted-variable", "$X", ""},
		{"demo drop -- $X", "unquoted-variable", "$X", ""},
		{`demo drop -- "$@"`, "list-variable", `"$@"`, ""},
		{"demo wipe pg*", "wildcard", "pg*", ""},
		{"demo wipe {a,b}", "braces", "{a,b}", ""},
		{"demo expire --name a $X", "unquoted-variable", "$X", ""},
		{"demo close a --mode $M", "unquoted-variable", "$M", ""},
	})
	for _, command := range []string{window + "$DAYS", window[:len(window)-1] + "=$DAYS", window + "${DAYS:-7}"} {
		if got := onlyResult(t, askShipped(command, nil)); got.Verdict != Until {
			t.Errorf("%s: got %v %q", command, got.Verdict, got.Reason)
		}
	}
}

func TestAQuotedVariableOnItsOwn(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{`aws s3 rm "$URL"`, "variable-as-option", `"$URL"`, ""},
		{kms + `--key-id 1234 "$X"`, "variable-as-option", `"$X"`, ""},
		// An option that nobody can name, even when no known option is worse.
		{`docker volume rm "-$X"`, "variable-as-option", `"-$X"`, ""},
		{`docker volume rm "--fo$X" a`, "variable-as-option", `"--fo$X"`, ""},
		{"docker volume rm -$X", "variable-as-option", "-$X", ""},
		{`docker volume rm --force="$X" a`, "unknown-option", `--force="$X"`, ""},
		{`docker volume rm --foo="$X" a`, "unknown-option", "--foo", ""},
		{kms + `--key-id "-$X"`, "incomplete", "--key-id", ""},
	})
	checkRefusals(t, askSecond, []badCall{
		{`demo drop "$NAME"`, "variable-as-option", `"$NAME"`, ""},
		{`demo wipe "$NAME"`, "variable-as-option", `"$NAME"`, ""},
	})
	for command, verdict := range map[string]Verdict{
		`demo drop -- "$NAME"`:    Until,
		`demo drop "a$NAME"`:      Until,
		"demo drop ~":             Until, // the shell puts a path there, never an option
		`demo wipe -- "$NAME"`:    Yes,
		`demo wipe -- "-$NAME"`:   Yes,
		`demo expire --name "$N"`: Until,
	} {
		if got := onlyResult(t, askSecond(command, nil)); got.Verdict != verdict {
			t.Errorf("%s: got %v %q, want %v", command, got.Verdict, got.Reason, verdict)
		}
	}
}

func TestOneWordTooManyThatIsOpen(t *testing.T) {
	const queue = "aws sqs purge-queue --queue-url https://sqs.example/orders"
	checkRefusals(t, askShipped, []badCall{
		{"gh repo archive octo/demo $FLAGS", "unexpected-word", "$FLAGS", "gh repo archive octo/demo"},
		{`gh repo archive "$A" "$B"`, "unexpected-word", `"$B"`, `gh repo archive "$A"`},
		{queue + " $X", "unexpected-word", "$X", queue},
	})
	// The value of an option is never a word too many.
	if got := onlyResult(t, askShipped("aws sqs purge-queue --queue-url $X", nil)); got.Verdict != No {
		t.Errorf("got %v %q", got.Verdict, got.Reason)
	}
}

func TestTheFirstProblemInOpenWords(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{"aws s3 rm $X --fast", "unquoted-variable", "$X", ""},
		{"aws s3 rm --fast $X", "unknown-option", "--fast", ""},
		{`aws s3 rm "$X" $Y`, "variable-as-option", `"$X"`, ""},
		{"docker volume rm $X --fast", "unknown-option", "--fast", ""},
		{kms + `--key-id "alias/$X" --pending-window-in-days 5`, "value-not-accepted", `"alias/$X"`, ""},
	})
}

func TestNamesThatFitNoPattern(t *testing.T) {
	checkRefusals(t, askShipped, []badCall{
		{kms + `--key-id "alias/$KEY"`, "value-not-accepted", `"alias/$KEY"`, ""},
		{`aws s3 rm "s4://$X"`, "value-not-accepted", `"s4://$X"`, ""},
		{"docker volume rm a/$X", "value-not-accepted", "a/$X", ""},
		{`docker volume rm -- "a/$X"`, "value-not-accepted", `"a/$X"`, ""},
		{kms + `--key-id 1234 --pending-window-in-days "4$X"`, "value-not-accepted", `"4$X"`, "--pending-window-in-days"},
	})
	checkRefusals(t, askSecond, []badCall{
		{`demo close a --mode "x$M"`, "value-not-accepted", `"x$M"`, "--mode"},
	})
}

// partsOf writes the parts of the one thing of a command, with ... after those of
// which only the start is known.
func partsOf(t *testing.T, command string, c rules.Catalogue) string {
	t.Helper()
	m, problem := match(shell.Read(command).Words, c)
	if problem != nil || len(m.things) != 1 {
		t.Fatalf("%s: got %+v and %d things", command, problem, len(m.things))
	}
	var all []string
	for _, p := range m.things[0].parts {
		text := p.text
		if !p.isWhole {
			text += "..."
		}
		all = append(all, fmt.Sprintf("%s=%s", p.name, text))
	}
	return strings.Join(all, " ")
}

func TestWhatIsCertainAboutAName(t *testing.T) {
	const arn = "arn:aws:kms:eu:1:key/"
	for command, want := range map[string]string{
		"aws s3 rm s3://b/a/c":           "bucket=b key=a/c *=s3://b/a/c",
		`aws s3 rm "s3://b/$KEY"`:        "bucket=b key=... *=s3://b/...",
		`aws s3 rm "s3://b/a/$KEY"`:      "bucket=b key=a/... *=s3://b/a/...",
		`aws s3 rm "s3://$B/a"`:          "bucket=... key=... *=s3://...",
		`aws s3 rm "s3://b$B/a"`:         "bucket=b... key=... *=s3://b...",
		`aws s3 rm "s3:$X"`:              "bucket=... key=... *=s3:...",
		kms + `--key-id "` + arn + `$K"`: "partition=aws region=eu account=1 key-id=... *=" + arn + "...",
		kms + `--key-id "mrk-$K"`:        "key-id=mrk-... *=mrk-...",
		// The start of an ARN and a name of its own are both possible.
		kms + `--key-id "a$K"`: "=... =... =... =... *=a...",
		kms + `--key-id "$K"`:  "=... =... =... =... *=...",
		// A word that can add words has no known part.
		"docker volume rm pg*": "=... *=...",
		"docker volume rm ~":   "volume=... *=...",
		// The AWS CLI would put the content of a file there.
		kms + "--key-id file:///etc/hosts": "=... =... =... =... *=...",
		kms + "--key-id FILE:///etc/hosts": "=... =... =... =... *=...",
		kms + `--key-id "https://x/$K"`:    "=... =... =... =... *=...",
	} {
		if got := partsOf(t, command, rules.Shipped()); got != want {
			t.Errorf("%s:\ngot  %s\nwant %s", command, got, want)
		}
	}
}

func TestTheNameOfAFileOnlyMattersWhereItIsCopied(t *testing.T) {
	// No aws command is shown for a queue, and gh takes an address as it is.
	const queue = "https://sqs.example/orders"
	if got := partsOf(t, "aws sqs purge-queue --queue-url "+queue, rules.Shipped()); got != "queue=sqs.example/orders *="+queue {
		t.Errorf("got %s", got)
	}
	got := onlyResult(t, askShipped("gh repo archive https://github.com/octo/demo", nil))
	if want := []string{"gh repo unarchive https://github.com/octo/demo"}; !slices.Equal(commandsOf(got), want) {
		t.Errorf("got %q", commandsOf(got))
	}
}

func TestTheSameThingTwiceCountsOnce(t *testing.T) {
	got := onlyResult(t, askShipped("docker volume rm a b a", nil))
	if want := []string{"a", "b"}; !slices.Equal(got.Things, want) {
		t.Errorf("got %q, want %q", got.Things, want)
	}
	// But it is a word too many for a command that takes only one.
	checkRefusals(t, askShipped, []badCall{
		{"gh repo archive octo/demo octo/demo", "unexpected-word", "octo/demo", "gh repo archive octo/demo"},
	})
}
