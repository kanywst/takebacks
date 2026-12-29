package shell

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

// harmless are texts that are one plain command, with the words that a shell
// makes of them. None of them holds anything that a shell would expand.
var harmless = []struct {
	text  string
	words []string
}{
	{"one", []string{"one"}},
	{"one two  three", []string{"one", "two", "three"}},
	{" \t one\ttwo \t", []string{"one", "two"}},
	{"\n\n one two\n", []string{"one", "two"}},
	{"one two ; \n", []string{"one", "two"}},
	{`one 'two three' four`, []string{"one", "two three", "four"}},
	{`one "two three" four`, []string{"one", "two three", "four"}},
	{`one two\ three four`, []string{"one", "two three", "four"}},
	{`o'n'"e" "t"\ w'o'`, []string{"one", "t wo"}},
	{`one '' "" two`, []string{"one", "", "", "two"}},
	{`one ''two""`, []string{"one", "two"}},
	{`one 'a\b' "a\b" a\b`, []string{"one", `a\b`, `a\b`, "ab"}},
	{`one "a\"b\\c\$d` + "\\`" + `"`, []string{"one", "a\"b\\c$d`"}},
	{`one '$HOME' '*' "*" "~" \* \$HOME`, []string{"one", "$HOME", "*", "*", "~", "*", "$HOME"}},
	{"one \\\ntwo", []string{"one", "two"}},
	{"one t\\\nwo", []string{"one", "two"}},
	{"one \"t\\\nwo\"", []string{"one", "two"}},
	{"one 't\\\nwo'", []string{"one", "t\\\nwo"}},
	{"one 'two\nthree' \"four\nfive\"", []string{"one", "two\nthree", "four\nfive"}},
	{`one a#b a~b`, []string{"one", "a#b", "a~b"}},
	{`one $ a$ "$" "a$ b" $%`, []string{"one", "$", "a$", "$", "a$ b", "$%"}},
	{`one ';' "&&" \| '>' "<" \& "(" ')'`, []string{"one", ";", "&&", "|", ">", "<", "&", "(", ")"}},
	{`one a=b --x=y a:b @ % + , ] ^ !`, []string{"one", "a=b", "--x=y", "a:b", "@", "%", "+", ",", "]", "^", "!"}},
	{`one if for while "case" done`, []string{"one", "if", "for", "while", "case", "done"}},
	{"one a\rb", []string{"one", "a\rb"}},
	{"one é 'ü' \"漢字\"", []string{"one", "é", "ü", "漢字"}},
	{`one two \\`, []string{"one", "two", `\`}},
	{"one \\\\\\\n two", []string{"one", `\`, "two"}},
}

func literals(t *testing.T, command ParsedCommand) []string {
	t.Helper()
	var words []string
	for _, word := range command.Words {
		value, ok := word.Literal()
		if !ok {
			t.Errorf("the word %q is not literal", word.Typed)
		}
		words = append(words, value)
	}
	return words
}

func TestWordsAreSplitByTheRulesOfQuoting(t *testing.T) {
	for _, test := range harmless {
		t.Run(test.text, func(t *testing.T) {
			command := Read(test.text)
			if command.UnreadableKind != "" {
				t.Fatalf("refused as %s (%q)", command.UnreadableKind, command.UnreadableText)
			}
			if got := literals(t, command); !slices.Equal(got, test.words) {
				t.Errorf("got %q, want %q", got, test.words)
			}
		})
	}
}

// The shell here can do nothing: it has no search path, and the only thing it
// starts is a function that prints its arguments.
func TestWordsAreTheSameAsInARealShell(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range harmless {
		t.Run(test.text, func(t *testing.T) {
			cmd := exec.Command(sh, "-c", "one() { printf '%s\\0' one \"$@\"; }\n"+test.text)
			cmd.Env = []string{"PATH="}
			cmd.Dir = t.TempDir()
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("sh failed: %v: %s", err, output)
			}
			shell := strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
			if got := literals(t, Read(test.text)); !slices.Equal(got, shell) {
				t.Errorf("the reader gives %q, sh gives %q", got, shell)
			}
		})
	}
}

func part(kind PartKind, quoting Quoting, text string) WordPart {
	return WordPart{Kind: kind, Quoting: quoting, Text: text}
}

func TestWhatTheShellCouldChangeIsMarked(t *testing.T) {
	tests := []struct {
		text string
		want []WordPart
	}{
		{`$NAME`, []WordPart{part(Variable, Unquoted, "$NAME")}},
		{`"$NAME"`, []WordPart{part(Variable, Double, "$NAME")}},
		{`${NAME}`, []WordPart{part(Variable, Unquoted, "${NAME}")}},
		{`"${NAME:-a b}"`, []WordPart{part(Variable, Double, "${NAME:-a b}")}},
		{`${A:-${B}}`, []WordPart{part(Variable, Unquoted, "${A:-${B}}")}},
		{`${A:-"}"}x`, []WordPart{part(Variable, Unquoted, `${A:-"}"}`), part(PlainText, Unquoted, "x")}},
		{`"${A:-"${B}"}"`, []WordPart{part(Variable, Double, `${A:-"${B}"}`)}},
		{`${A:-'}'}`, []WordPart{part(Variable, Unquoted, `${A:-'}'}`)}},
		{`${A:-\}}`, []WordPart{part(Variable, Unquoted, `${A:-\}}`)}},
		{`$1`, []WordPart{part(Variable, Unquoted, "$1")}},
		{`$10`, []WordPart{part(Variable, Unquoted, "$1"), part(PlainText, Unquoted, "0")}},
		{`$?`, []WordPart{part(Variable, Unquoted, "$?")}},
		{`$#`, []WordPart{part(Variable, Unquoted, "$#")}},
		{`$$`, []WordPart{part(Variable, Unquoted, "$$")}},
		{`$!`, []WordPart{part(Variable, Unquoted, "$!")}},
		{`$-`, []WordPart{part(Variable, Unquoted, "$-")}},
		{`"$@"`, []WordPart{part(List, Double, "$@")}},
		{`$*`, []WordPart{part(List, Unquoted, "$*")}},
		{`"${list[@]}"`, []WordPart{part(List, Double, "${list[@]}")}},
		{`${list[*]}`, []WordPart{part(List, Unquoted, "${list[*]}")}},
		{`$=X`, []WordPart{part(List, Unquoted, "$=X")}},
		{`"$=X"`, []WordPart{part(List, Double, "$=X")}},
		{`"$^X"`, []WordPart{part(List, Double, "$^X")}},
		{`"$~X"`, []WordPart{part(List, Double, "$~X")}},
		{`"$+X"`, []WordPart{part(List, Double, "$+X")}},
		{`"$[0-1]"`, []WordPart{part(List, Double, "$["), part(PlainText, Double, "0-1]")}},
		{`"$list[@]"`, []WordPart{part(List, Double, "$list[@]")}},
		{`"$list[$i]"`, []WordPart{part(List, Double, "$list["), part(Variable, Double, "$i"), part(PlainText, Double, "]")}},
		{`"$引数[@]"`, []WordPart{part(List, Double, "$引数[@]")}},
		{`"$clé2[@]"`, []WordPart{part(List, Double, "$clé2[@]")}},
		{`"${X:-$引数[@]}"`, []WordPart{part(List, Double, "${X:-$引数[@]}")}},
		{`$引数`, []WordPart{part(Variable, Unquoted, "$引数")}},
		{`a$引数/b`, []WordPart{part(PlainText, Unquoted, "a"), part(Variable, Unquoted, "$引数"), part(PlainText, Unquoted, "/b")}},
		{`"$HOMEのx"`, []WordPart{part(Variable, Double, "$HOMEのx")}},
		{`"${=X}"`, []WordPart{part(List, Double, "${=X}")}},
		{`"${^X}"`, []WordPart{part(List, Double, "${^X}")}},
		{`"${~X}"`, []WordPart{part(List, Double, "${~X}")}},
		{`"${(@)X}"`, []WordPart{part(List, Double, "${(@)X}")}},
		{`"${(s: :)X}"`, []WordPart{part(List, Double, "${(s: :)X}")}},
		{`"${!X}"`, []WordPart{part(List, Double, "${!X}")}},
		{`"${X:-$@}"`, []WordPart{part(List, Double, "${X:-$@}")}},
		{`"${X:-$list[@]}"`, []WordPart{part(List, Double, "${X:-$list[@]}")}},
		{`"${X:-${=Y}}"`, []WordPart{part(List, Double, "${X:-${=Y}}")}},
		{`"${X:-$=Y}"`, []WordPart{part(List, Double, "${X:-$=Y}")}},
		{`"${X:^list}"`, []WordPart{part(List, Double, "${X:^list}")}},
		{`"${#X}"`, []WordPart{part(Variable, Double, "${#X}")}},
		{`"${X%/*}"`, []WordPart{part(Variable, Double, "${X%/*}")}},
		{`"${X:0:3}"`, []WordPart{part(Variable, Double, "${X:0:3}")}},
		{`"${X//a/$Y}"`, []WordPart{part(Variable, Double, "${X//a/$Y}")}},
		{`"${list[1]}"`, []WordPart{part(Variable, Double, "${list[1]}")}},
		{`"${1}"`, []WordPart{part(Variable, Double, "${1}")}},
		{`"${?}"`, []WordPart{part(Variable, Double, "${?}")}},
		{`!$`, []WordPart{part(List, Unquoted, "!"), part(PlainText, Unquoted, "$")}},
		{`a!!`, []WordPart{part(PlainText, Unquoted, "a"), part(List, Unquoted, "!"), part(PlainText, Unquoted, "!")}},
		{`"!x"`, []WordPart{part(List, Double, "!"), part(PlainText, Double, "x")}},
		{`"!!"`, []WordPart{part(List, Double, "!"), part(PlainText, Double, "!")}},
		{`!\'`, []WordPart{part(List, Unquoted, "!"), part(PlainText, Backslash, "'")}},
		{`"$!x"`, []WordPart{part(List, Double, "$!"), part(PlainText, Double, "x")}},
		{`"$!"`, []WordPart{part(Variable, Double, "$!")}},
		{`"${X:-!!}"`, []WordPart{part(List, Double, "${X:-!!}")}},
		{`"${X:-!$}"`, []WordPart{part(List, Double, "${X:-!$}")}},
		{`"${X:-\!x}"`, []WordPart{part(Variable, Double, `${X:-\!x}`)}},
		{`"${X:?not set!}"`, []WordPart{part(Variable, Double, "${X:?not set!}")}},
		{`"${X^^}"`, []WordPart{part(Variable, Double, "${X^^}")}},
		{`"${X:^Y}"`, []WordPart{part(List, Double, "${X:^Y}")}},
		{`"a!"`, []WordPart{part(PlainText, Double, "a!")}},
		{`"a!=b"`, []WordPart{part(PlainText, Double, "a!=b")}},
		{`"\!x"`, []WordPart{part(PlainText, Double, `\!x`)}},
		{`\!x`, []WordPart{part(PlainText, Backslash, "!"), part(PlainText, Unquoted, "x")}},
		{`'!x'`, []WordPart{part(PlainText, Single, "!x")}},
		{`pg*`, []WordPart{part(PlainText, Unquoted, "pg"), part(Wildcard, Unquoted, "*")}},
		{`a?`, []WordPart{part(PlainText, Unquoted, "a"), part(Wildcard, Unquoted, "?")}},
		{`[ab]`, []WordPart{part(Wildcard, Unquoted, "["), part(PlainText, Unquoted, "ab]")}},
		{`{a,b}`, []WordPart{part(Braces, Unquoted, "{"), part(PlainText, Unquoted, "a,b"), part(Braces, Unquoted, "}")}},
		{`~/x`, []WordPart{part(Home, Unquoted, "~"), part(PlainText, Unquoted, "/x")}},
		{`x~`, []WordPart{part(PlainText, Unquoted, "x~")}},
		{`a"$X"$Y`, []WordPart{part(PlainText, Unquoted, "a"), part(Variable, Double, "$X"), part(Variable, Unquoted, "$Y")}},
		{`a'b'"c"\d`, []WordPart{
			part(PlainText, Unquoted, "a"), part(PlainText, Single, "b"),
			part(PlainText, Double, "c"), part(PlainText, Backslash, "d"),
		}},
		{`''`, nil},
		{`$%`, []WordPart{part(PlainText, Unquoted, "$%")}},
	}
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			command := Read("command " + test.text)
			if command.UnreadableKind != "" || len(command.Words) != 2 {
				t.Fatalf("got %+v, want two words", command)
			}
			word := command.Words[1]
			for i := range test.want {
				test.want[i].Order = i
			}
			if !slices.Equal(word.Parts, test.want) {
				t.Errorf("got  %+v\nwant %+v", word.Parts, test.want)
			}
			if word.Typed != test.text || word.Position != 1 {
				t.Errorf("got the word %q at %d, want it as typed at 1", word.Typed, word.Position)
			}
			_, literal := word.Literal()
			onlyText := !slices.ContainsFunc(test.want, func(p WordPart) bool { return p.Kind != PlainText })
			if literal != onlyText {
				t.Errorf("literal is %t, want %t", literal, onlyText)
			}
		})
	}
}

// The reader keeps the parts of all words in one list, which has to grow here.
func TestPartsOfManyWordsAreNotMixedUp(t *testing.T) {
	const pieces = 50
	var text strings.Builder
	for word := range 20 {
		if word > 0 {
			text.WriteByte(' ')
		}
		for range pieces {
			fmt.Fprintf(&text, `w%d"$X"`, word)
		}
	}
	command := Read(text.String())
	if len(command.Words) != 20 {
		t.Fatalf("got %d words", len(command.Words))
	}
	for position, word := range command.Words {
		var want []WordPart
		for range pieces {
			want = append(want, part(PlainText, Unquoted, fmt.Sprintf("w%d", position)), part(Variable, Double, "$X"))
		}
		for order := range want {
			want[order].Order = order
		}
		if word.Position != position || !slices.Equal(word.Parts, want) {
			t.Errorf("word %d: got %v", position, word.Parts)
		}
	}
}

func TestWhatIsNotOnePlainCommandIsRefusedByName(t *testing.T) {
	tests := []struct {
		text string
		kind UnreadableKind
		part string
	}{
		{"a && b", SeveralCommands, "&&"},
		{"a&&b", SeveralCommands, "&&"},
		{"a || b", SeveralCommands, "||"},
		{"a ; b", SeveralCommands, ";"},
		{"a\nb", SeveralCommands, "\n"},
		{"; a", SeveralCommands, ";"},
		{"a &\\\n& b", SeveralCommands, "&&"},
		{"a | b", Pipe, "|"},
		{"a |& b", Pipe, "|&"},
		{"a > b", Redirect, ">"},
		{"a < b", Redirect, "<"},
		{"a >> b", Redirect, ">>"},
		{"a << b", Redirect, "<<"},
		{"a <<< b", Redirect, "<<<"},
		{"a <(b)", Redirect, "<("},
		{"a >(b)", Redirect, ">("},
		{"a &> b", Redirect, "&>"},
		{"a 2> b", Redirect, "2>"},
		{"a b2> c", Redirect, ">"},
		{"a &", BackgroundJob, "&"},
		{"a & b", BackgroundJob, "&"},
		{"a $(b)", CommandSubstitution, "$("},
		{"a \"$(b)\"", CommandSubstitution, "$("},
		{"a \"x $(b \"c\") y\"", CommandSubstitution, "$("},
		{"a `b`", CommandSubstitution, "`"},
		{"a \"`b`\"", CommandSubstitution, "`"},
		{"a ${b:-$(c)}", CommandSubstitution, "$("},
		{"a \"${b:-`c`}\"", CommandSubstitution, "`"},
		{"for x in a b", Loop, "for"},
		{"while a", Loop, "while"},
		{"until a", Loop, "until"},
		{"select x in a", Loop, "select"},
		{"for x in a; do b; done", Loop, "for"},
		{"A=b c", AssignmentBefore, "A"},
		{"A=b _C1=d e", AssignmentBefore, "A"},
		{"A=$(b) c", AssignmentBefore, "A"},
		{"A='b c", AssignmentBefore, "A"},
		{"A= c", AssignmentBefore, "A"},
		{"A=b", AssignmentBefore, "A"},
		{"a 'b", UnclosedQuote, "'"},
		{`a "b`, UnclosedQuote, `"`},
		{`a "$(b`, UnclosedQuote, `"`},
		{`a "${b`, UnclosedQuote, `"`},
		{`a "b\"`, UnclosedQuote, `"`},
		{"if a", OtherShellSyntax, "if"},
		{"case a in", OtherShellSyntax, "case"},
		{"function a", OtherShellSyntax, "function"},
		{"time a", OtherShellSyntax, "time"},
		{"coproc a", OtherShellSyntax, "coproc"},
		{"! a", OtherShellSyntax, "!"},
		{`a "b!$(c)"`, CommandSubstitution, "$("},
		{"a $b[c&&d]", SeveralCommands, "&&"},
		{"a $b[;c;]", SeveralCommands, ";"},
		{"a $b[c|d]", Pipe, "|"},
		{"a \"b!`c`\"", CommandSubstitution, "`"},
		{`a "b!\"`, UnclosedQuote, `"`},
		{`a "$!$(c)"`, CommandSubstitution, "$("},
		{"{ a; }", OtherShellSyntax, "{"},
		{"[[ a ]]", OtherShellSyntax, "[["},
		{"(a)", OtherShellSyntax, "("},
		{"a )", OtherShellSyntax, ")"},
		{"a $((1))", OtherShellSyntax, "$(("},
		{"a \"$((1))\"", OtherShellSyntax, "$(("},
		{"a $'b'", OtherShellSyntax, "$'"},
		{"a $\"b\"", OtherShellSyntax, "$\""},
		{"a ;; b", OtherShellSyntax, ";;"},
		{"a #b", OtherShellSyntax, "#"},
		{"#a", OtherShellSyntax, "#"},
		{"a ${b", OtherShellSyntax, "${"},
		{"a ${b:-$(c)", OtherShellSyntax, "${"},
		{`a \`, OtherShellSyntax, `\`},
		{";", OtherShellSyntax, ";"},
		{" \\\n ", OtherShellSyntax, ""},
	}
	for _, test := range tests {
		t.Run(test.text, func(t *testing.T) {
			command := Read(test.text)
			if command.UnreadableKind != test.kind || command.UnreadableText != test.part {
				t.Errorf("got %q with %q, want %q with %q", command.UnreadableKind, command.UnreadableText, test.kind, test.part)
			}
			if len(command.Words) != 0 {
				t.Errorf("a refused text has the words %+v", command.Words)
			}
			if command.Text != test.text {
				t.Errorf("the text is %q", command.Text)
			}
		})
	}
}

func TestTheFirstFromTheLeftIsNamed(t *testing.T) {
	tests := []struct {
		text string
		kind UnreadableKind
	}{
		{"a | b && c", Pipe},
		{"a && b | c", SeveralCommands},
		{"a > b 'c", Redirect},
		{"a 'b > c", UnclosedQuote},
		{"if a; then b", OtherShellSyntax},
		{"if; b", OtherShellSyntax},
		{"a $(b) | c", CommandSubstitution},
		{"A=b if c", AssignmentBefore},
	}
	for _, test := range tests {
		if got := Read(test.text).UnreadableKind; got != test.kind {
			t.Errorf("%q is refused as %q, want %q", test.text, got, test.kind)
		}
	}
}

func TestReservedWordsCountOnlyAsTheFirstWord(t *testing.T) {
	for _, text := range []string{`'if' a`, `i\f a`, "a if", "ifs a", "sudo if a", "a for"} {
		if got := Read(text).UnreadableKind; got != "" {
			t.Errorf("%q is refused as %q", text, got)
		}
	}
}

func TestManyNestedSigns(t *testing.T) {
	for sign, kind := range map[string]UnreadableKind{
		"${a:-":  OtherShellSyntax,
		`"${a:-`: UnclosedQuote,
		"$(":     CommandSubstitution,
		"(":      OtherShellSyntax,
		"'\"":    "",
		"{":      "",
	} {
		text := "a " + strings.Repeat(sign, 60000/len(sign))
		if got := Read(text).UnreadableKind; got != kind {
			t.Errorf("many %q are refused as %q, want %q", sign, got, kind)
		}
	}
	closed := "a " + strings.Repeat("${a:-", 9000) + strings.Repeat("}", 9000)
	if command := Read(closed); len(command.Words) != 2 {
		t.Errorf("deeply nested signs give %q and %d words, want 2 words", command.UnreadableKind, len(command.Words))
	}
}
