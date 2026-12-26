package safe

import (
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

func TestEveryCharacterComesOutValid(t *testing.T) {
	for r := rune(0); r <= utf8.MaxRune; r++ {
		if got := Make(string(r)).String(); !utf8.ValidString(got) || got == "" {
			t.Fatalf("%U: got %q", r, got)
		}
	}
}
