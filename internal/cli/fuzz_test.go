package cli

import (
	"strings"
	"testing"
	"time"
)

var shippedCommands = []string{
	archive, "gh repo archive --yes", kmsWeek,
	"aws s3 rm s3://my-bucket/report.csv --region eu-west-1 --profile prod",
	"aws sqs purge-queue --queue-url=https://sqs.example/orders",
	"sudo docker volume rm -f pgdata",
}

// watch crashes the test when one input takes longer than a second. Without it,
// Go passes over an input that never ends.
func watch() (stop func() bool) {
	return time.AfterFunc(time.Second, func() { panic("one input took longer than 1 second") }).Stop
}

// checkCommands looks at every command in an output. Apart from the place that a
// person fills in, it may have only plain names.
func checkCommands(t testing.TB, output string) {
	t.Helper()
	const plain = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789._-/:@ "
	for line := range strings.Lines(output) {
		line = strings.TrimSuffix(line, "\n")
		if len(line) < 11 || !strings.HasPrefix(line[10:], "aws ") && !strings.HasPrefix(line[10:], "gh ") && !strings.HasPrefix(line[10:], "docker ") {
			continue
		}
		if command := strings.ReplaceAll(line[10:], "<delete-marker-version>", ""); strings.Trim(command, plain) != "" {
			t.Errorf("a command has more than plain names: %q", line)
		}
	}
}

func FuzzCommandText(f *testing.F) {
	for _, command := range shippedCommands {
		f.Add([]byte(command))
		f.Add([]byte(command + ` "$X" 'a b' \$ ${X:-$(y)} $@ * [a] {b,c} ~`))
	}
	for _, text := range []string{
		"a && b", "a | b", "a > b", "for a in b", "a &", "A=b c", "'a", "if a", "/tmp/rm x", "$CMD", "a \\\n b", "\x1b[2J", "a\xffb \u202e", "\n\n;", "",
	} {
		f.Add([]byte(text))
	}
	f.Fuzz(func(t *testing.T, text []byte) {
		defer watch()()
		r := piped(string(text)).run(t)
		noCommand := strings.Trim(string(text), " \t\r\n") == "" || len(text) > 65536
		if (r.code == 2) != noCommand || r.code == 1 {
			t.Errorf("%q: got exit code %d", text, r.code)
		}
		checkCommands(t, r.stdout)
	})
}

// syntax can never be a part of one plain command, whatever plain words stand
// around it.
var syntax = []string{
	" && x", " || x", " ; x", "\nx", " | x", " |& x", " > x", " >> x", " 2> x", " < x", " << x", " <<< x", " <(x)", " &> x",
	" & ", " & x", " $(x)", " `x`", " \"$(x)\"", " ${x:-$(x)}", " 'x", " \"x", " (x)", " $((1))", " $'x'", " #x", " ${x", " ;; x",
}

func FuzzRefusedText(f *testing.F) {
	for i := range syntax {
		f.Add(uint8(i), uint8(i), "a", "b c")
	}
	f.Fuzz(func(t *testing.T, command, piece uint8, before, after string) {
		defer watch()()
		text := shippedCommands[int(command)%len(shippedCommands)] + " " + plainWords(before) +
			syntax[int(piece)%len(syntax)] + plainWords(after)
		if r := piped(text).run(t); r.code != 5 {
			t.Errorf("%q: got exit code %d, %q", text, r.code, firstLine(r.stdout))
		}
	})
}

// plainWords keeps only what no shell gives a meaning to.
func plainWords(text string) string {
	return strings.Map(func(r rune) rune {
		if r == ' ' || r == '-' || 'a' <= r && r <= 'z' || '0' <= r && r <= '9' {
			return r
		}
		return -1
	}, text[:min(len(text), 1000)])
}

func FuzzRan(f *testing.F) {
	for _, value := range []string{
		"2h", "1d12h", "0m", "36500d", "yesterday", "2026-12-26T03:10", "2026-12-26T03:10:00Z", "2026-12-25T13:10-05:00", "2026-02-30T00:00", "",
	} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if strings.Contains(value, "\x00") {
			t.Skip("no system hands over an argument with a zero byte")
		}
		defer watch()()
		for _, zone := range []string{"Asia/Tokyo", "Europe/Berlin", "Pacific/Apia"} {
			r := inZone(t, zone, "2026-12-26T05:10:00+09:00", kmsWeek, "--ran="+value).run(t)
			if r.code != 0 && r.code != 4 && r.code != 2 {
				t.Errorf("%q: got exit code %d", value, r.code)
			}
			if r.code == 0 && !strings.HasPrefix(r.stdout, "UNTIL ") {
				t.Errorf("%q: got %q", value, firstLine(r.stdout))
			}
		}
	})
}

func FuzzArguments(f *testing.F) {
	for _, arguments := range []string{
		"", archive, archive + "\x00--ran\x002h", "--help", "--version", "--help\x00--help", "--ran", "--rna", "--ran=\x00a", "aws\x00s3\x00rm\x00--fast", "-", "--",
	} {
		f.Add(arguments)
	}
	f.Fuzz(func(t *testing.T, joined string) {
		defer watch()()
		var arguments []string
		if joined != "" {
			arguments = strings.Split(joined, "\x00")
			arguments = arguments[:min(len(arguments), 10)]
		}
		r := call(arguments...).run(t)
		if r.code == 1 {
			t.Errorf("%q: got exit code 1", arguments)
		}
		onlyText := len(arguments) == 1 && (arguments[0] == "--help" || arguments[0] == "--version")
		if r.code == 0 && !onlyText && !strings.HasPrefix(r.stdout, "YES ") && !strings.HasPrefix(r.stdout, "UNTIL ") {
			t.Errorf("%q: exit code 0 for %q", arguments, firstLine(r.stdout))
		}
		if !onlyText {
			checkCommands(t, r.stdout)
		}
	})
}
