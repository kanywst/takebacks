package presenttest

import "testing"

func TestFirstLine(t *testing.T) {
	for text, want := range map[string]string{
		"YES no fixed end\n\n  undo    demo restore a\n":  "YES no fixed end",
		"IF it was on, until\n  7 days later\n\n  lost\n": "IF it was on, until 7 days later",
		"NO way back\n": "NO way back",
	} {
		if got := FirstLine(text); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
