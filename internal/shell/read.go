package shell

import (
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	blanks     = " \t"
	whiteSpace = " \t\n"
	// A run of plain text ends at one of these.
	special = whiteSpace + ";|&<>()'\"\\$`*?[{}!"
)

// signs are the ones that end a word. The longer one comes first when two start
// in the same way.
var signs = []struct {
	text string
	kind UnreadableKind
}{
	{"<<<", Redirect},
	{"&&", SeveralCommands}, {"||", SeveralCommands},
	{"|&", Pipe}, {"&>", Redirect},
	{">>", Redirect}, {"<<", Redirect}, {"<(", Redirect}, {">(", Redirect},
	{";;", OtherShellSyntax},
	{";", SeveralCommands}, {"\n", SeveralCommands},
	{"|", Pipe}, {"&", BackgroundJob}, {"<", Redirect}, {">", Redirect},
	{"(", OtherShellSyntax}, {")", OtherShellSyntax},
}

var (
	loopWords     = []string{"for", "while", "until", "select"}
	reservedWords = []string{"if", "case", "function", "time", "coproc", "!", "{", "[["}
)

// Read goes through the text once, from left to right, and stops at the first
// thing that one plain command cannot have.
func Read(text string) ParsedCommand {
	r := reader{text: joinLines(text)}
	for r.kind == "" && r.skipToWord() {
		r.word()
	}
	if r.kind == "" && len(r.words) == 0 {
		r.refuse(OtherShellSyntax, strings.Trim(r.text, whiteSpace))
	}
	if r.kind != "" {
		return ParsedCommand{Text: text, UnreadableKind: r.kind, UnreadableText: r.refused}
	}
	return ParsedCommand{Text: text, Words: r.words}
}

// joinLines takes out every backslash at the end of a line, together with the
// line break, except in single quotes. Then no sign is torn apart by them.
func joinLines(text string) string {
	if !strings.Contains(text, "\\\n") {
		return text
	}
	var joined strings.Builder
	quote := byte(0)
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '\\' && quote != '\'' && i+1 < len(text) {
			i++
			if text[i] != '\n' {
				joined.WriteString(text[i-1 : i+1])
			}
			continue
		}
		switch {
		case quote == c:
			quote = 0
		case quote == 0 && (c == '\'' || c == '"'):
			quote = c
		}
		joined.WriteByte(c)
	}
	return joined.String()
}

type reader struct {
	text    string
	at      int // the next byte to read
	words   []Word
	kind    UnreadableKind // set when the text was refused
	refused string

	parts   []WordPart // of all words, one after the other
	first   int        // where the word that is being read starts in parts
	pending string     // plain text that is not a part yet
	joined  []byte     // the same when it has more than one piece
	quoting Quoting
}

func (r *reader) refuse(kind UnreadableKind, text string) {
	r.kind, r.refused = kind, text
}

func (r *reader) rest() string { return r.text[r.at:] }

// skipToWord goes to the next word. It gives false at the end of the command and
// when a sign stands there instead of a word.
func (r *reader) skipToWord() bool {
	for r.at < len(r.text) {
		rest := r.rest()
		switch {
		case strings.IndexByte(blanks, rest[0]) >= 0 || rest[0] == '\n' && len(r.words) == 0:
			r.at++
			continue
		case (rest[0] == ';' || rest[0] == '\n') && strings.Trim(rest[1:], whiteSpace) == "":
			return false // the end of the command
		case rest[0] == '#':
			r.refuse(OtherShellSyntax, "#")
			return false
		}
		for _, sign := range signs {
			if strings.HasPrefix(rest, sign.text) {
				r.refuse(sign.kind, sign.text)
				return false
			}
		}
		return true
	}
	return false
}

func (r *reader) word() {
	start := r.at
	first := len(r.words) == 0
	if first {
		if name := AssignedName(r.rest()); name != "" {
			r.refuse(AssignmentBefore, name)
			return
		}
	}
	r.first = len(r.parts)
	for r.kind == "" && r.at < len(r.text) && strings.IndexByte(whiteSpace+";|&<>()", r.text[r.at]) < 0 {
		r.piece(r.at == start)
	}
	if r.kind != "" {
		return
	}
	r.endPart()
	typed := r.text[start:r.at]
	switch {
	case first && slices.Contains(loopWords, typed):
		r.refuse(Loop, typed)
	case first && slices.Contains(reservedWords, typed):
		r.refuse(OtherShellSyntax, typed)
	case strings.Trim(typed, "0123456789") == "" && r.at < len(r.text) && strings.IndexByte("<>", r.text[r.at]) >= 0:
		r.skipToWord() // names the redirect
		r.refused = typed + r.refused
	default:
		r.words = append(r.words, Word{Position: len(r.words), Parts: slices.Clip(r.parts[r.first:]), Typed: typed})
	}
}

// AssignedName gives NAME when the text starts with NAME=, and otherwise nothing.
func AssignedName(text string) string {
	end := nameLength(text)
	if end == 0 || end == len(text) || text[end] != '=' {
		return ""
	}
	return text[:end]
}

// nameLength gives the length of the variable name at the start of the text.
func nameLength(text string) int {
	for i := range len(text) {
		if !isNameByte(text[i]) || i == 0 && text[i] <= '9' {
			return i
		}
	}
	return len(text)
}

// variableLength gives the length of the name of the variable after a $. In zsh,
// letters outside ASCII belong to a name too.
func variableLength(text string) int {
	end := nameLength(text)
	for end < len(text) && (text[end] >= utf8.RuneSelf || end > 0 && isNameByte(text[end])) {
		end++
	}
	return end
}

// isNameByte says whether an ASCII letter, digit or underscore stands here.
func isNameByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_' || '0' <= c && c <= '9'
}

// piece reads the next piece of a word outside quotes.
func (r *reader) piece(atStart bool) {
	rest := r.rest()
	switch rest[0] {
	case '\'':
		end := strings.IndexByte(rest[1:], '\'')
		if end < 0 {
			r.refuse(UnclosedQuote, "'")
			return
		}
		r.plain(Single, rest[1:1+end])
		r.at += end + 2
	case '"':
		r.at++
		r.doubleQuotes()
	case '\\':
		if len(rest) == 1 {
			r.refuse(OtherShellSyntax, `\`)
			return
		}
		_, size := utf8.DecodeRuneInString(rest[1:])
		r.plain(Backslash, rest[1:1+size])
		r.at += 1 + size
	case '$':
		r.dollar(Unquoted)
	case '`':
		r.refuse(CommandSubstitution, "`")
	case '*', '?', '[':
		r.marked(Wildcard, Unquoted, rest[:1])
	case '{', '}':
		r.marked(Braces, Unquoted, rest[:1])
	case '!':
		r.exclamation(Unquoted)
	default:
		if atStart && rest[0] == '~' {
			r.marked(Home, Unquoted, "~")
			return
		}
		r.run(Unquoted, special)
	}
}

// run takes plain text up to the next byte that could mean something else.
func (r *reader) run(quoting Quoting, end string) {
	rest := r.rest()
	if length := strings.IndexAny(rest, end); length >= 0 {
		rest = rest[:length]
	}
	r.plain(quoting, rest)
	r.at += len(rest)
}

func (r *reader) doubleQuotes() {
	for r.kind == "" {
		rest := r.rest()
		switch {
		case rest == "":
			r.refuse(UnclosedQuote, `"`)
		case rest[0] == '"':
			r.at++
			return
		case rest[0] == '\\' && len(rest) > 1 && strings.IndexByte("$`\"\\", rest[1]) >= 0:
			r.plain(Double, rest[1:2])
			r.at += 2
		case strings.HasPrefix(rest, `\!`):
			r.plain(Double, `\!`)
			r.at += 2
		case rest[0] == '\\':
			r.plain(Double, `\`)
			r.at++
		case rest[0] == '!':
			r.exclamation(Double)
		case rest[0] == '`':
			r.refuse(CommandSubstitution, "`")
			r.nameQuoteIfOpen()
		case rest[0] == '$':
			r.dollar(Double)
			r.nameQuoteIfOpen()
		default:
			r.run(Double, "\"\\`$!")
		}
	}
}

// exclamation reads a !. Only the sign itself is marked: what follows can be a
// quote or a command, for a shell that does not look at the history.
func (r *reader) exclamation(quoting Quoting) {
	if !startsHistory(r.rest(), quoting) {
		r.plain(quoting, "!")
		r.at++
		return
	}
	r.marked(List, quoting, "!")
}

// startsHistory says whether a shell that a person types in would put an earlier
// command, or some of its words, in the place of the ! at the start of the text.
func startsHistory(text string, quoting Quoting) bool {
	harmless := whiteSpace + "\r=("
	if quoting == Unquoted {
		harmless += ";|&<>)"
	} else {
		harmless += "\""
	}
	return len(text) > 1 && strings.IndexByte(harmless, text[1]) < 0
}

// nameQuoteIfOpen names the quote instead of what was refused inside it, when
// the quote is not closed. The quote starts further left.
func (r *reader) nameQuoteIfOpen() {
	if r.kind == "" {
		return
	}
	rest := r.rest()
	for r.refused != "${" && rest != "" {
		next := strings.IndexAny(rest, `"\`)
		if next < 0 {
			break
		}
		if rest[next] == '"' {
			return
		}
		rest = rest[min(next+2, len(rest)):]
	}
	r.refuse(UnclosedQuote, `"`)
}

// dollar reads what starts with $.
func (r *reader) dollar(quoting Quoting) {
	rest := r.rest()
	if kind, text := substitution(rest); kind != "" {
		r.refuse(kind, text)
		return
	}
	name := variableLength(rest[1:])
	switch {
	case name > 0 && strings.HasPrefix(rest[1+name:], "["):
		r.marked(List, quoting, rest[:1+name+indexLength(rest[1+name:])])
	case name > 0:
		r.marked(Variable, quoting, rest[:1+name])
	case len(rest) == 1:
		r.plain(quoting, "$")
		r.at++
	case rest[1] == '{':
		r.dollarBraces(quoting)
	case rest[1] == '@' || rest[1] == '*':
		r.marked(List, quoting, rest[:2])
	case strings.IndexByte(zshSigns, rest[1]) >= 0:
		r.marked(List, quoting, rest[:2+nameLength(rest[2:])])
	case rest[1] == '!' && startsHistory(rest[1:], quoting):
		r.marked(List, quoting, rest[:2])
	case strings.IndexByte("0123456789?#$!-", rest[1]) >= 0:
		r.marked(Variable, quoting, rest[:2])
	case quoting == Unquoted && (rest[1] == '\'' || rest[1] == '"'):
		r.refuse(OtherShellSyntax, rest[:2])
	default:
		r.plain(quoting, "$")
		r.at++
	}
}

// substitution says whether a command or a sum inside the command starts here.
func substitution(text string) (UnreadableKind, string) {
	switch {
	case strings.HasPrefix(text, "$(("):
		return OtherShellSyntax, "$(("
	case strings.HasPrefix(text, "$("):
		return CommandSubstitution, "$("
	case strings.HasPrefix(text, "`"):
		return CommandSubstitution, "`"
	}
	return "", ""
}

// dollarBraces reads ${...} up to the brace that closes it. The nested ones that
// are still open are kept in a list, so nothing is read twice.
func (r *reader) dollarBraces(quoting Quoting) {
	rest := r.rest()
	inQuotes := []bool{false} // for each open brace, whether double quotes are open in it
	quotes := 0               // how many of them are open
	var kind UnreadableKind
	var text string
	history := false
	i := 2
	for ; i < len(rest) && len(inQuotes) > 0; i++ {
		last := len(inQuotes) - 1
		if inner, found := substitution(rest[i:]); inner != "" && kind == "" {
			kind, text = inner, found
		}
		switch {
		case rest[i] == '\\':
			i++
		case rest[i] == '\'' && quoting == Unquoted && quotes == 0:
			end := strings.IndexByte(rest[i+1:], '\'')
			if end < 0 {
				r.refuse(OtherShellSyntax, "${")
				return
			}
			i += end + 1
		case rest[i] == '"':
			inQuotes[last] = !inQuotes[last]
			if inQuotes[last] {
				quotes++
			} else {
				quotes--
			}
		case rest[i] == '!' && !strings.HasPrefix(rest[i:], "!}") && startsHistory(rest[i:], quoting):
			history = true
		case strings.HasPrefix(rest[i:], "${"):
			inQuotes = append(inQuotes, false)
			i++
		case rest[i] == '}' && !inQuotes[last]:
			inQuotes = inQuotes[:last]
		}
	}
	switch {
	case len(inQuotes) > 0:
		r.refuse(OtherShellSyntax, "${")
	case kind != "":
		r.refuse(kind, text)
	case history || isList(rest[:i]):
		r.marked(List, quoting, rest[:i])
	default:
		r.marked(Variable, quoting, rest[:i])
	}
}

// zshSigns make zsh do more with a variable than put its value in when they stand
// after the $, even in double quotes. With $=NAME, it splits the value into words.
const zshSigns = "=~^+["

// indexLength gives the length of [...] at the start of the text when it holds
// only a plain index, and of the [ alone when something else can start in it.
func indexLength(text string) int {
	end := 1
	for end < len(text) && (isNameByte(text[end]) || strings.IndexByte("@*,-", text[end]) >= 0) {
		end++
	}
	if end == len(text) || text[end] != ']' {
		return 1
	}
	return end + 1
}

// isList says whether ${...} can become several words in bash or zsh, even in
// double quotes. Every form that is not known to give one value counts as a list.
func isList(text string) bool {
	if strings.Contains(text, "[@]") || strings.Contains(text, "[*]") {
		return true
	}
	for i := range len(text) - 1 {
		if text[i] != '$' {
			continue
		}
		after := text[i+1:]
		if after[0] == '{' {
			if !givesOneValue(after[1:]) {
				return true
			}
			continue
		}
		if name := variableLength(after); name > 0 && strings.HasPrefix(after[name:], "[") ||
			strings.IndexByte("@*"+zshSigns, after[0]) >= 0 {
			return true
		}
	}
	return false
}

// givesOneValue looks at the text after ${ up to the first sign after the name.
func givesOneValue(text string) bool {
	if len(text) > 1 && text[0] == '#' && text[1] != '}' {
		text = text[1:] // the length of the value
	}
	name := nameLength(text)
	if name == 0 {
		name = len(text) - len(strings.TrimLeft(text, "0123456789"))
	}
	if name == 0 && text != "" && strings.IndexByte("?#$!-", text[0]) >= 0 {
		name = 1
	}
	if name == 0 || name == len(text) {
		return false
	}
	after := text[name:]
	if after[0] == ':' && len(after) > 1 {
		return strings.IndexByte("|*^", after[1]) < 0
	}
	return strings.IndexByte("}[-=+?%#/,^", after[0]) >= 0
}

// plain adds text that no shell changes. A single piece is not copied. Several
// are collected first, because joining them one by one would copy the beginning
// again and again.
func (r *reader) plain(quoting Quoting, text string) {
	if quoting != r.quoting {
		r.endPart()
		r.quoting = quoting
	}
	if r.pending == "" {
		r.pending = text
		return
	}
	if len(r.joined) == 0 {
		r.joined = append(r.joined, r.pending...)
	}
	r.joined = append(r.joined, text...)
}

func (r *reader) endPart() {
	text := r.pending
	if len(r.joined) > 0 {
		text = string(r.joined)
	}
	if text != "" {
		r.addPart(PlainText, r.quoting, text)
	}
	r.pending, r.joined = "", r.joined[:0]
}

// marked adds a part that a shell could change.
func (r *reader) marked(kind PartKind, quoting Quoting, text string) {
	r.endPart()
	r.addPart(kind, quoting, text)
	r.at += len(text)
}

// addPart makes room for a long list in one go, as if the rest of the text had as
// many parts as what was read so far. Growing it in small steps costs more time
// than the reading itself.
func (r *reader) addPart(kind PartKind, quoting Quoting, text string) {
	if have := len(r.parts); have == cap(r.parts) && have >= 64 {
		expected := have * len(r.text) / max(r.at, 1)
		r.parts = slices.Grow(r.parts, max(expected+expected/16-have, have))
	}
	r.parts = append(r.parts, WordPart{Order: len(r.parts) - r.first, Kind: kind, Quoting: quoting, Text: text})
}
