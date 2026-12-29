package cli

import (
	"strings"
	"testing"
	"time"
)

func TestTheTimeItRan(t *testing.T) {
	for value, want := range map[string]string{
		"2h":                        "2027-01-02 03:10 +09:00 (6 days 22 hours left)",
		"2026-12-26T03:10":          "2027-01-02 03:10 +09:00 (6 days 22 hours left)",
		"2026-12-25T18:10Z":         "2027-01-02 03:10 +09:00 (6 days 22 hours left)",
		"2026-12-26T03:10:00":       "2027-01-02 03:10 +09:00 (6 days 22 hours left)",
		"2026-12-25T13:10-05:00":    "2027-01-02 03:10 +09:00 (6 days 22 hours left)",
		"2026-12-25T23:40:00+05:30": "2027-01-02 03:10 +09:00 (6 days 22 hours left)",
		"1d12h":                     "2026-12-31 17:10 +09:00 (5 days 12 hours left)",
		"90m":                       "2027-01-02 03:40 +09:00 (6 days 22 hours left)",
		"0m":                        "2027-01-02 05:10 +09:00 (7 days left)",
		"0d0h0m":                    "2027-01-02 05:10 +09:00 (7 days left)",
		"6d23h59m":                  "2026-12-26 05:11 +09:00 (1 minute left)",
		"2026-12-26T05:10":          "2027-01-02 05:10 +09:00 (7 days left)",
	} {
		r := call(kmsWeek, "--ran", value).run(t)
		if r.code != 0 || firstLine(r.stdout) != "UNTIL "+want {
			t.Errorf("%s: got %d %q, want %q", value, r.code, firstLine(r.stdout)+firstLine(r.stderr), want)
		}
		if same := call("--ran="+value, kmsWeek).run(t); same != r {
			t.Errorf("--ran=%s: got %+v", value, same)
		}
	}
	for value, want := range map[string]string{
		"8d":               "2026-12-26 05:10 +09:00 (just now)",
		"192h":             "2026-12-26 05:10 +09:00 (just now)",
		"9d":               "2026-12-25 05:10 +09:00 (1 day ago)",
		"36500d":           "",
		"1970-01-01T00:00": "",
		"2024-02-29T12:00": "",
	} {
		r := call(kmsWeek, "--ran", value).run(t)
		if r.code != 4 || !strings.HasPrefix(firstLine(r.stdout), "NO the time to undo it ended "+want) {
			t.Errorf("%s: got %d %q", value, r.code, firstLine(r.stdout)+firstLine(r.stderr))
		}
	}
}

// AWS can take up to 24 hours longer than the period that was asked for.
func TestADeletionThatCanComeLate(t *testing.T) {
	for value, latest := range map[string]string{
		"7d": "2026-12-27 05:10", "7d12h": "2026-12-26 17:10", "7d23h59m": "2026-12-26 05:11",
	} {
		r := call(kmsWeek, "--ran", value).run(t)
		if want := "DON'T KNOW it may be over, or last until " + latest + " +09:00"; r.code != 5 || firstLine(r.stdout) != want {
			t.Errorf("%s: got %d %q, want %q", value, r.code, firstLine(r.stdout), want)
		}
		if want := "try it now, it may still work:\n          aws kms cancel-key-deletion --key-id 1234\n"; !strings.Contains(r.stdout, want) {
			t.Errorf("%s: the undo is missing in\n%s", value, r.stdout)
		}
	}
}

func TestTimesThatCannotBeRead(t *testing.T) {
	for _, value := range []string{
		"yesterday", "2", "d", "h2", "2h1d", "2h2h", "1m1h", "1.5h", "2 h", " 2h", "2H", "1w", "2s", "+2h", "٣h",
		"36501d", "36500d1m", "876001h", "52560001m", "99999999999999999999d", "18446744073709551617m",
		"2026-12-26", "2026-12-26 03:10", "2026-12-26T03", "2026-12-26T3:10", "26-12-26T03:10", "2026-1-26T03:10",
		"2026-13-01T00:00", "2026-00-01T00:00", "2026-02-29T00:00", "2026-04-31T00:00", "2026-12-00T00:00",
		"2026-12-26T24:00", "2026-12-26T03:60", "2026-12-26T03:10:60", "2026-12-26T03:10:5", "2026-12-26T03:10:00.5",
		"2026-12-26T03:10z", "2026-12-26t03:10", "2026-12-26T03:10+9", "2026-12-26T03:10+0900", "2026-12-26T03:10+24:00",
		"2026-12-26T03:10+09:60", "2026-12-26T03:10+", "2026-12-26T03:10ZZ", "1969-12-31T23:59", "0000-01-01T00:00",
		"2026-12-26T-3:10", "2026-12-2６T03:10", "x\x00y",
	} {
		r := call(kmsWeek, "--ran", value).run(t)
		if r.code != 2 || !strings.HasPrefix(r.stderr, "takebacks: cannot read --ran ") || !strings.HasSuffix(r.stderr, "\n"+forms) {
			t.Errorf("%q: got %d %q", value, r.code, firstLine(r.stdout)+r.stderr)
		}
	}
	for _, value := range []string{"2026-12-26T05:11", "2026-12-25T20:11Z", "9999-12-31T23:59", "2026-12-26T05:10:01"} {
		r := call(kmsWeek, "--ran", value).run(t)
		if r.code != 2 || r.stderr != "takebacks: --ran \""+value+"\" is in the future\n"+forms {
			t.Errorf("%q: got %d %q", value, r.code, firstLine(r.stdout)+r.stderr)
		}
	}
}

func inZone(t *testing.T, name string, now string, arguments ...string) Invocation {
	t.Helper()
	zone, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	c := call(arguments...)
	c.Zone = zone
	if c.Now, err = time.ParseInLocation(time.RFC3339, now, zone); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLocalTimesThatHappenTwiceOrNever(t *testing.T) {
	// On 2026-10-25 at 03:00 the clocks in Berlin went back to 02:00. The earlier
	// 02:30 was at +02:00, so the seven days end at 01:30 of the new time.
	r := inZone(t, "Europe/Berlin", "2026-10-26T12:00:00+01:00", kmsWeek, "--ran", "2026-10-25T02:30").run(t)
	if got := firstLine(r.stdout); !strings.HasPrefix(got, "UNTIL 2026-11-01 01:30 +01:00 ") {
		t.Errorf("a time that happens twice: got %q", got+r.stderr)
	}
	for _, test := range []struct{ zone, now, value, offset string }{
		{"Europe/Berlin", "2026-04-01T12:00:00+02:00", "2026-03-29T02:30", "+01:00"},
		{"Europe/Berlin", "2026-04-01T12:00:00+02:00", "2026-03-29T02:00", "+01:00"},
		{"America/New_York", "2026-04-01T12:00:00-04:00", "2026-03-08T02:59:59", "-05:00"},
		{"Australia/Lord_Howe", "2026-12-01T12:00:00+11:00", "2026-10-04T02:15", "+10:30"},
		{"Pacific/Apia", "2026-12-01T12:00:00+13:00", "2011-12-30T12:00", "-10:00"}, // a whole day was left out
	} {
		r := inZone(t, test.zone, test.now, kmsWeek, "--ran", test.value).run(t)
		want := "takebacks: --ran \"" + test.value + "\" does not exist in your time zone\n" +
			"add an offset, such as " + test.value + test.offset + "\n"
		if r.code != 2 || r.stderr != want {
			t.Errorf("%s in %s: got %d %q", test.value, test.zone, r.code, firstLine(r.stdout)+r.stderr)
		}
		// The time that the message proposes works.
		if r := inZone(t, test.zone, test.now, kmsWeek, "--ran", test.value+test.offset).run(t); r.code == 2 {
			t.Errorf("%s: got %q", test.value+test.offset, r.stderr)
		}
	}
	for value, end := range map[string]string{
		"2026-03-29T01:59": "2026-04-05 02:59 +02:00", "2026-03-29T03:00": "2026-04-05 03:00 +02:00",
	} {
		r := inZone(t, "Europe/Berlin", "2026-03-30T12:00:00+02:00", kmsWeek, "--ran", value).run(t)
		if !strings.HasPrefix(r.stdout, "UNTIL "+end+" ") {
			t.Errorf("%s: got %q", value, firstLine(r.stdout)+r.stderr)
		}
	}
}
