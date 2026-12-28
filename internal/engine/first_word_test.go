package engine

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kanywst/takebacks/internal/demo"
	"github.com/kanywst/takebacks/internal/rules"
)

// placedRule is a rule whose first word says where, with what it shows by hand.
type placedRule struct {
	rule rules.Rule
	ask  func(string, *time.Time) Answer
	most int // the most names that it takes
	// shows gives the commands for a place and names, without other options.
	shows func(place string, names []string) []string
	// showsNothing has the options with which nothing is shown.
	showsNothing []string
	// refused has the options that lead to another place, so there is no answer.
	refused []string
	// needed is the option without which the rule covers nothing. It is in every
	// call, and is typed right after the name when the call is about another option.
	needed string
}

func placedRules() []placedRule {
	find := func(c rules.Catalogue, name string) rules.Rule {
		all := c.All()
		return all[slices.IndexFunc(all, func(r rules.Rule) bool { return r.CommandName == name })]
	}
	push := placedRule{
		rule: find(rules.Shipped(), "git push"), ask: askShipped, most: 1, shows: pushCommands, refused: []string{"--git-dir", "--work-tree"},
	}
	leased := push
	push.needed, leased.needed = "--force", "--force-with-lease"
	return []placedRule{
		{rule: find(demo.Second(), "demo clear"), ask: askSecond, most: 2, shows: clearCommands, showsNothing: []string{"--purge"}},
		push, leased,
	}
}

func pushCommands(remote string, _ []string) []string {
	return []string{
		"git ls-remote " + remote, "git show --no-patch <old-commit>", "git push " + remote + " <old-commit>:refs/heads/rescue",
	}
}

func clearCommands(shelf string, names []string) []string {
	commands := []string{"demo describe " + shelf}
	for _, name := range names {
		commands = append(commands, "demo restore "+name+" --from "+shelf)
	}
	if len(names) == 0 {
		commands = append(commands, "demo restore --from "+shelf)
	}
	return commands
}

// typedOption is an option as it is typed, and what it adds to each command.
type typedOption struct {
	typed                 string
	isBefore              bool // it is typed before the subcommand
	addsBefore, addsAfter string
	showsNothing          bool
	isRefused             bool
	needed                string // an option that is typed too
}

// typedOptions gives every option that the rule knows, in every form, once for
// each side of the subcommand where it may stand.
func (p placedRule) typedOptions() []typedOption {
	all := []typedOption{{needed: p.needed}}
	for _, option := range p.rule.Options {
		for _, spelling := range option.Spellings {
			forms := []string{spelling}
			if option.TakesValue == rules.Yes {
				value := "west"
				if len(option.Allowed.Words) > 0 {
					value = option.Allowed.Words[0]
				}
				forms = []string{spelling + " " + value, spelling + "=" + value}
			}
			for _, form := range forms {
				o := typedOption{typed: form, showsNothing: slices.Contains(p.showsNothing, option.Name), isRefused: slices.Contains(p.refused, option.Name)}
				if option.Name != p.needed {
					o.needed = p.needed
				}
				if option.SelectsPlace == rules.Yes {
					o.addsAfter = " " + option.Name + " west"
				}
				if option.Position == rules.BeforeSubcommand {
					o.addsBefore, o.addsAfter = o.addsAfter, ""
				}
				if option.StandsAfter() {
					all = append(all, o)
				}
				if option.StandsBefore() {
					o.isBefore = true
					all = append(all, o)
				}
			}
		}
	}
	return all
}

// calls gives the call with the option in every position where it may stand.
func (o typedOption) calls(name string, words []string) []string {
	if o.needed != "" {
		name += " " + o.needed
	}
	tool, rest, _ := strings.Cut(name, " ")
	if o.isBefore {
		return []string{strings.Join(append([]string{tool, o.typed, rest}, words...), " ")}
	}
	if o.typed == "" {
		return []string{strings.Join(append([]string{name}, words...), " ")}
	}
	var all []string
	for position := range len(words) + 1 {
		all = append(all, name+" "+insertAt(words, position, o.typed))
	}
	return all
}

// addTo gives the commands with what the option adds to each of them.
func (o typedOption) addTo(commands []string) []string {
	if o.showsNothing {
		return nil
	}
	var all []string
	for _, command := range commands {
		tool, rest, _ := strings.Cut(command, " ")
		all = append(all, tool+o.addsBefore+" "+rest+o.addsAfter)
	}
	return all
}

// firstWords are places as they are typed, and as a command may have them. Empty
// means that the placeholder stays.
var firstWords = []struct{ typed, shown string }{
	{"north", "north"}, {"'north'", "north"}, {`"nor"th`, "north"}, {"../north", "../north"}, {"nor:th", "nor:th"}, {"git@host:r.git", "git@host:r.git"},
	{"https://host/r.git", "https://host/r.git"},
	{"'nor*th'", ""}, {"'no rth'", ""}, {"'north;x'", ""}, {"''", ""}, {`"nor$X"`, ""}, {`nor"$X"th`, ""}, {"~/north", ""},
	{"https://user:s3cret@host/r.git", ""},
}

func TestTheFirstWordIsAlwaysThePlace(t *testing.T) {
	asked := 0
	for _, p := range placedRules() {
		name, placeholder := p.rule.CommandName, p.rule.Things.FirstWord
		check := func(option typedOption, words []string, place string, names []string) {
			for _, call := range option.calls(name, words) {
				asked++
				got := onlyResult(t, p.ask(call, nil))
				if option.isRefused {
					if got.Reason != PlaceOption || len(commandsOf(got)) > 0 {
						t.Errorf("%s: got %v %q with %q", call, got.Verdict, got.Reason, commandsOf(got))
					}
					continue
				}
				if want := option.addTo(p.shows(place, names)); !slices.Equal(commandsOf(got), want) {
					t.Errorf("%s: got %v %q with\n%q\nwant\n%q", call, got.Verdict, got.Reason, commandsOf(got), want)
				}
				if !slices.Equal(got.Things, names) {
					t.Errorf("%s: got the things %q, want %q", call, got.Things, names)
				}
			}
		}
		for _, option := range p.typedOptions() {
			check(option, nil, placeholder, nil)
			for _, first := range firstWords {
				place := first.shown
				if place == "" {
					place = placeholder
				}
				for _, names := range [][]string{nil, {"lamp"}, {"lamp", "vase"}}[:p.most+1] {
					check(option, append([]string{first.typed}, names...), place, names)
				}
			}
		}
	}
	if asked < 500 {
		t.Errorf("only %d calls were asked", asked)
	}
}

func TestAFirstWordThatIsRefused(t *testing.T) {
	checkRefusals(t, askSecond, []badCall{
		{"demo clear $S lamp", "unquoted-variable", "$S", ""},
		{`demo clear "$S" lamp`, "variable-as-option", `"$S"`, ""},
		{`demo clear "$S"`, "variable-as-option", `"$S"`, ""},
		{`demo clear "$@" lamp`, "list-variable", `"$@"`, ""},
		{"demo clear n* lamp", "wildcard", "n*", ""},
		{"demo clear {a,b} lamp", "braces", "{a,b}", ""},
		{"demo clear --north lamp", "unknown-option", "--north", ""},
		{"demo clear -- north lamp", "unexpected-word", "--", "demo clear"},
		// The value could be the place, and nobody would see it.
		{"demo clear --place $P lamp", "unquoted-variable", "$P", ""},
		{"demo clear --place=$P lamp", "unquoted-variable", "--place=$P", ""},
		{"demo clear north lamp vase cup", "unexpected-word", "cup", "demo clear north lamp vase"},
	})
	// This one stays a value, so the next word is the place.
	got := onlyResult(t, askSecond(`demo clear --place "$P" lamp`, nil))
	want := []string{"demo describe lamp --place <place>", "demo restore --from lamp --place <place>"}
	if !slices.Equal(commandsOf(got), want) || len(got.Things) > 0 {
		t.Errorf("got %q for %q, want %q", commandsOf(got), got.Things, want)
	}
}

func TestThePlaceDoesNotCountAsAName(t *testing.T) {
	rule := placedRules()[0].rule
	rule.Things.Min = 1
	ask := func(command string, ranAt *time.Time) Answer {
		return Ask(Question{CommandText: command, RanAt: ranAt, Now: now, Zone: zone}, rules.New(rule))
	}
	checkRefusals(t, ask, []badCall{
		{"demo clear", "incomplete", "", "thing"},
		{"demo clear north", "incomplete", "", "thing"},
	})
	if got := onlyResult(t, ask("demo clear north lamp", nil)); got.Verdict != If {
		t.Errorf("with a name: got %v %q", got.Verdict, got.Reason)
	}
	got := onlyResult(t, askSecond("demo clear north lamp --purge", nil))
	if want := []string{"the thing lamp"}; !slices.Equal(got.Losses, want) {
		t.Errorf("got the losses %q, want %q", got.Losses, want)
	}
	if got := onlyResult(t, askSecond("demo clear lamp lamp", nil)); !slices.Equal(got.Things, []string{"lamp"}) {
		t.Errorf("a name that is also the place: got %q", got.Things)
	}
}

func TestAPlaceWithAPasswordIsNotCopied(t *testing.T) {
	for typed, isCopied := range map[string]bool{
		"https://user:s3cret@host/r.git": false, "https://s3cret@host/r.git": false, "ssh://git@host/r.git": false,
		"HTTPS://user:s3cret@host/r.git": false, "https://host/s3cret@r.git": false, "x://a://s3cret@host": false,
		"git@host:r.git": true, "https://host/r.git": true, "a@b://host/r.git": true,
	} {
		place := "<shelf>"
		if isCopied {
			place = typed
		}
		for _, names := range [][]string{nil, {"lamp"}} {
			call := strings.Join(append([]string{"demo clear", typed}, names...), " ")
			if got := commandsOf(onlyResult(t, askSecond(call, nil))); !slices.Equal(got, clearCommands(place, names)) {
				t.Errorf("%s: got %q", call, got)
			}
		}
	}
}

// In each call, FIRST stands for the first word.
var callsWithAPlace = []string{
	"demo clear FIRST", "demo clear FIRST lamp vase", "demo clear --place west FIRST lamp", "demo -C ../site clear FIRST lamp --place west",
}

func TestAHostileFirstWordInARealShell(t *testing.T) {
	p := newPaster(t)
	hostile := append(slices.Clone(hostileNames), "https://user:s3cret@host/r.git", "https://x;>proof@host", "$(>proof)", "../x>proof", "<shelf>", "")
	for _, call := range callsWithAPlace {
		plain := commandsOf(onlyResult(t, askSecond(strings.Replace(call, "FIRST", "zz-north", 1), nil)))
		if len(plain) < 2 {
			t.Fatalf("%s: got only %q", call, plain)
		}
		var want []string
		for _, command := range plain {
			if got := p.paste(t, command); !slices.Equal(got, strings.Fields(command)) || !strings.Contains(command, "zz-north") {
				t.Errorf("%q arrived as %q", command, got)
			}
			want = append(want, strings.ReplaceAll(command, "zz-north", "<shelf>"))
		}
		for _, first := range hostile {
			typed := strings.Replace(call, "FIRST", inSingleQuotes(first), 1)
			got := commandsOf(onlyResult(t, askSecond(typed, nil)))
			if !slices.Equal(got, want) {
				t.Errorf("%q: got %q, want %q", typed, got, want)
			}
			for _, command := range got {
				if arrived := p.paste(t, command); arrived != nil {
					t.Errorf("%q started a tool with %q", command, arrived)
				}
			}
		}
	}
}
