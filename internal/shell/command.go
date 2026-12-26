// Package shell splits the text of one command into words as a POSIX shell does.
// It runs nothing and replaces nothing. What a shell could still change is only
// marked, and what is not one plain command is refused by name.
package shell

import "strings"

// ParsedCommand has either words or an UnreadableKind, never both.
type ParsedCommand struct {
	Text           string
	Words          []Word
	UnreadableKind UnreadableKind
	UnreadableText string // as typed
}

// UnreadableKind says why a text is not one plain command. Empty: it is one.
type UnreadableKind string

// The values of UnreadableKind.
const (
	SeveralCommands     UnreadableKind = "several-commands"
	Pipe                UnreadableKind = "pipe"
	Redirect            UnreadableKind = "redirect"
	Loop                UnreadableKind = "loop"
	BackgroundJob       UnreadableKind = "background-job"
	CommandSubstitution UnreadableKind = "command-substitution"
	AssignmentBefore    UnreadableKind = "assignment-before"
	UnclosedQuote       UnreadableKind = "unclosed-quote"
	OtherShellSyntax    UnreadableKind = "other-shell-syntax"
)

// Word is one word of the command.
type Word struct {
	Position int        // counted from 0
	Parts    []WordPart // empty for an empty word in quotes
	Typed    string     // as typed, with its quotes
}

// Literal gives the value of a word that no shell would change, and false for
// every other word.
func (w Word) Literal() (string, bool) {
	var value strings.Builder
	for _, part := range w.Parts {
		if part.Kind != PlainText {
			return "", false
		}
		value.WriteString(part.Text)
	}
	return value.String(), true
}

// WordPart is a piece of a word that was quoted in one way.
type WordPart struct {
	Order   int // counted from 0
	Text    string
	Kind    PartKind
	Quoting Quoting
}

// PartKind says what a shell would do with a part.
type PartKind uint8

// The values of PartKind.
const (
	partKindNotSet PartKind = iota
	PlainText
	Variable
	List
	Wildcard
	Braces
	Home
)

// Quoting says how a part was quoted.
type Quoting uint8

// The values of Quoting.
const (
	quotingNotSet Quoting = iota
	Unquoted
	Single
	Double
	Backslash
)
