package engine

import (
	"strings"

	"github.com/kanywst/takebacks/internal/shell"
)

// text is a word of the command, or the value of an option in it.
type text struct {
	typed    string    // without its quotes when it is certain, otherwise as typed
	open     *openWord // nil: typed is all that the word can be
	position int
}

// openWord is what is known about a word that a shell could still change, or that
// the tool itself would replace. It gives no value on purpose: whoever asks for
// one has to say what happens when nobody can know it.
type openWord struct {
	knownStart string // the plain text before the first piece that is not plain
	// atHome is set for a ~ at the start. The shell puts a path there, so it is
	// never an option.
	atHome bool
	// cause says why the shell can make more words of it, or none at all. It is
	// empty when it stays one word.
	cause Reason
	// onlyVariables is set when nothing but variables can do that.
	onlyVariables bool
}

func (o *openWord) mayAddWords() bool { return o != nil && o.cause != "" }

// withoutQuotes gives a word for a sentence, without the double quotes around it.
func withoutQuotes(typed string) string {
	if len(typed) > 1 && typed[0] == '"' && typed[len(typed)-1] == '"' {
		if inner := typed[1 : len(typed)-1]; !strings.Contains(inner, `"`) {
			return inner
		}
	}
	return typed
}

func readWord(word shell.Word) text {
	if value, ok := word.Literal(); ok {
		return text{typed: value, position: word.Position}
	}
	open := openWord{onlyVariables: true}
	var known strings.Builder
	certain := true
	for _, part := range word.Parts {
		if part.Kind == shell.PlainText {
			if certain {
				known.WriteString(part.Text)
			}
			continue
		}
		certain = false
		if part.Kind == shell.Home {
			open.atHome = true
			continue
		}
		cause := addsWords(part)
		if cause == "" {
			continue
		}
		if open.cause == "" {
			open.cause = cause
		}
		open.onlyVariables = open.onlyVariables && cause == UnquotedVariable
	}
	open.knownStart = known.String()
	return text{typed: word.Typed, open: &open, position: word.Position}
}

// addsWords gives the reason why a piece can become several words, or none.
func addsWords(part shell.WordPart) Reason {
	switch part.Kind {
	case shell.List:
		return ListVariable
	case shell.Variable:
		if part.Quoting != shell.Unquoted {
			return ""
		}
		return UnquotedVariable
	case shell.Wildcard:
		return Wildcard
	case shell.Braces:
		return Braces
	}
	// Whatever a later reader marks must not pass for something harmless.
	return UnquotedVariable
}

// start gives the text that the word has for certain at its start.
func (t text) start() string {
	if t.open == nil {
		return t.typed
	}
	return t.open.knownStart
}

// isOption says whether the word starts as an option does. A - alone is a name.
func (t text) isOption() bool {
	start := t.start()
	return strings.HasPrefix(start, "-") && (t.open != nil || len(start) > 1)
}

// cutValue splits --name=value. For an open word it needs the = in the known
// start, and the value is open.
func (t text) cutValue() (spelling string, value text, attached bool) {
	spelling, rest, attached := strings.Cut(t.start(), "=")
	if !attached {
		return spelling, text{}, false
	}
	value = text{typed: rest, position: t.position}
	if t.open != nil {
		open := *t.open
		open.knownStart = rest
		value.open, value.typed = &open, t.typed
		// The quotes can stand around the value or around the whole option.
		for _, typed := range []string{t.typed, withoutQuotes(t.typed)} {
			if after, ok := strings.CutPrefix(typed, spelling+"="); ok {
				value.typed = after
				break
			}
		}
	}
	return spelling, value, true
}
