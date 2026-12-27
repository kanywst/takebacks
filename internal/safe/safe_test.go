package safe

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTextThatCouldHarmATerminalIsReplaced(t *testing.T) {
	for text, want := range map[string]string{
		"":                             "",
		"plain text, \"quoted\" <a>":   `plain text, "quoted" <a>`,
		`a\b`:                          `a\b`,
		"é 漢字 😀":                       "é 漢字 😀",
		"\x1b[2J":                      `\x1b[2J`,
		"a\x00b\ac\td\ne\rf":           `a\x00b\x07c\x09d\x0ae\x0df`,
		"\x7f":                         `\x7f`,
		"\u0080\u0085\u009b":           `\u0080\u0085\u009b`,
		"\u202a\u202e\u2066\u2069":     `\u202a\u202e\u2066\u2069`, // direction
		"\u200e\u200f\u061c":           `\u200e\u200f\u061c`,
		"\u200b\u200c\u200d\ufeff":     `\u200b\u200c\u200d\ufeff`, // cannot be seen
		"\u00ad\u034f\u115f\u3164":     `\u00ad\u034f\u115f\u3164`,
		"\u2800\ufe0f\U000e0001":       `\u2800\ufe0f\U000e0001`,
		"\u2028\u2029":                 `\u2028\u2029`, // break lines
		"\u00a0\u2003\u3000":           `\u00a0\u2003\u3000`,
		"\ue000\U0010ffff":             `\ue000\U0010ffff`,
		"a\xffb\xc3":                   `a\xffb\xc3`,
		"\xed\xa0\x80":                 `\xed\xa0\x80`,
		"\ufffd":                       "\ufffd",
		"\\\x1b":                       `\\x1b`,
		"cut in the middle \xe6\xbc x": `cut in the middle \xe6\xbc x`,
	} {
		got := Make(text).String()
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
		if again := Make(got).String(); again != got {
			t.Errorf("%q changes when it is made safe twice: %q", got, again)
		}
	}
}

func TestLongTextIsCut(t *testing.T) {
	const forty = "1234567890123456789012345678901234567890"
	for text, want := range map[string]string{
		forty:                               forty,
		forty + "1":                         forty + "...",
		"":                                  "",
		strings.Repeat("漢", 20):             strings.Repeat("漢", 20),
		strings.Repeat("漢", 21):             strings.Repeat("漢", 20) + "...",
		"a" + strings.Repeat("漢", 20):       "a" + strings.Repeat("漢", 19) + "...",
		forty[:36] + "\x1b":                 forty[:36] + `\x1b`,
		forty[:37] + "\x1b":                 forty[:37] + "...", // never inside a sign
		forty[:35] + "\u202e":               forty[:35] + "...",
		strings.Repeat("\x1b", 11):          strings.Repeat(`\x1b`, 10) + "...",
		strings.Repeat("x", 65536) + "\x1b": strings.Repeat("x", 40) + "...",
	} {
		if got := Cut(text).String(); got != want {
			t.Errorf("%.60q: got %q, want %q", text, got, want)
		}
	}
}

func TestWidth(t *testing.T) {
	for text, want := range map[string]int{"": 0, "abc": 3, "é": 2, "漢字": 4, "a漢b": 4} {
		if got := Width(text); got != want {
			t.Errorf("%q: got %d, want %d", text, got, want)
		}
	}
}

func TestSignsInAFinishedJSON(t *testing.T) {
	for text, want := range map[string]string{
		"": "",
		"{\n  \"a\": \"<&> é 漢字 😀\"\n}\n": "{\n  \"a\": \"<&> é 漢字 😀\"\n}\n",
		`"a\\b \" \u001b \n"`:             `"a\\b \" \u001b \n"`,
		"\"\x7f\u0085\u202e\u2800\"":      `"\u007f\u0085\u202e\u2800"`,
		"\"a\u200bb\u200bc\"":             `"a\u200bb\u200bc"`,
		"\"\U000e0001\U0010ffff\"":        `"\udb40\udc01\udbff\udfff"`,
		"\"\ufffd\"":                      "\"\ufffd\"",
	} {
		if got := JSON(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

// Text and JSON have to hide the same signs, and the JSON has to keep its meaning.
func TestBothFormsHideTheSameSigns(t *testing.T) {
	for r := rune(' '); r <= utf8.MaxRune; r++ {
		if !utf8.ValidRune(r) || r == '"' || r == '\\' {
			continue
		}
		quoted := JSON(`"` + string(r) + `"`)
		if (quoted != `"`+string(r)+`"`) != (Make(string(r)).String() != string(r)) {
			t.Fatalf("%U: the text has %q and the JSON %q", r, Make(string(r)), quoted)
		}
		var back string
		if err := json.Unmarshal([]byte(quoted), &back); err != nil || back != string(r) {
			t.Fatalf("%U: got %q back: %v", r, back, err)
		}
	}
}

func TestEveryCharacterComesOutValid(t *testing.T) {
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if got := Make(string(r)).String(); !utf8.ValidString(got) || got == "" {
			t.Fatalf("%U: got %q", r, got)
		}
	}
}

func TestThePasswordInAnAddressIsHidden(t *testing.T) {
	for text, want := range map[string]string{
		"https://me:s3cret@host/r.git":            "https://***@host/r.git",
		"https://s3cret@host":                     "https://***@host",
		"ssh://git@host/r":                        "ssh://***@host/r",
		"https://me:p@ss@host/r":                  "https://***@host/r",
		"git clone https://a:b@c https://d:e@f/g": "git clone https://***@c https://***@f/g",
		"--from=https://a:b@c":                    "--from=https://***@c",
		"https://me:s3cret@":                      "https://***@",
		"https://é:\x1b@host":                     "https://***@host",

		// No address, or no name in front of the host.
		"":                          "",
		"a@b":                       "a@b",
		"git@host:me/r.git":         "git@host:me/r.git",
		"https://host/a@b":          "https://host/a@b",
		"s3://bucket/a@b.txt":       "s3://bucket/a@b.txt",
		"https://host?a@b#c@d":      "https://host?a@b#c@d",
		"https://host a@b":          "https://host a@b",
		"://":                       "://",
		"https://host/://a:s3cret@": "https://host/://***@",
	} {
		if got := WithoutPassword(text); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}
