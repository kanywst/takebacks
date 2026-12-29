package demo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/kanywst/takebacks/internal/rules"
)

// choices reads the values of the types that have a fixed list of them, such as
// WayBack. The first value of each means "not set" and is none.
func choices(t *testing.T) map[string][]string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "../rules/form.go", nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	all := map[string][]string{}
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		of := ""
		for _, spec := range group.Specs {
			value := spec.(*ast.ValueSpec)
			if named, ok := value.Type.(*ast.Ident); ok {
				of = named.Name
			}
			if of != "" {
				all[of] = append(all[of], value.Names[0].Name)
			}
		}
	}
	return all
}

// parts notes what is there and what is used, as Period.Longest for a field and as
// WayBack: OnlyIf for a choice.
type parts struct {
	choices map[string][]string
	used    map[string]bool // false: it exists, and no rule uses it
}

func (p parts) use(name string, isUsed bool) { p.used[name] = p.used[name] || isUsed }

// form notes every field and every choice that a type has.
func (p parts) form(of reflect.Type) {
	switch of.Kind() {
	case reflect.Slice, reflect.Pointer:
		p.form(of.Elem())
	case reflect.Struct:
		for field := range of.Fields() {
			p.use(of.Name()+"."+field.Name, false)
			p.form(field.Type)
		}
	case reflect.Int:
		if all := p.choices[of.Name()]; len(all) > 0 {
			for _, name := range all[1:] {
				p.use(of.Name()+": "+name, false)
			}
		}
	}
}

// look notes what a value uses.
func (p parts) look(value reflect.Value) {
	of := value.Type()
	switch of.Kind() {
	case reflect.Slice:
		for i := range value.Len() {
			p.look(value.Index(i))
		}
	case reflect.Pointer:
		if !value.IsNil() {
			p.look(value.Elem())
		}
	case reflect.Struct:
		for field := range of.Fields() {
			x := value.FieldByIndex(field.Index)
			p.use(of.Name()+"."+field.Name, !x.IsZero())
			p.look(x)
		}
	case reflect.Int:
		if all := p.choices[of.Name()]; len(all) > 0 && !value.IsZero() {
			p.use(of.Name()+": "+all[value.Int()], true)
		}
	}
}

func (p parts) unused() []string {
	var all []string
	for name, isUsed := range p.used {
		if !isUsed {
			all = append(all, name)
		}
	}
	slices.Sort(all)
	return all
}

func partsOf(t *testing.T, all ...rules.Rule) parts {
	t.Helper()
	p := parts{choices: choices(t), used: map[string]bool{}}
	p.form(reflect.TypeFor[rules.Rule]())
	for _, rule := range all {
		p.look(reflect.ValueOf(rule))
	}
	return p
}

// A later rule must never be the first one to use a part of the form.
func TestTheTestRulesUseEveryPartOfTheForm(t *testing.T) {
	for _, name := range partsOf(t, slices.Concat(First().All(), Second().All())...).unused() {
		t.Errorf("no test rule uses %s", name)
	}
}

func TestPartsThatNoRuleUsesAreNamed(t *testing.T) {
	all := slices.Concat(First().All(), Second().All())
	for i := range all {
		all[i].Outcomes = slices.Clone(all[i].Outcomes)
		for j, outcome := range all[i].Outcomes {
			if outcome.WayBack == rules.OnlyAChance {
				all[i].Outcomes[j].WayBack = rules.Documented
			}
			if outcome.Period != nil {
				period := *outcome.Period
				period.Longest, period.MayEndLater = 0, 0
				all[i].Outcomes[j].Period = &period
			}
		}
	}
	if got := partsOf(t, all...).unused(); !slices.Equal(got, []string{"Period.Longest", "Period.MayEndLater", "WayBack: OnlyAChance"}) {
		t.Errorf("got %q", got)
	}
	// Without any rule, all of it is missing. So the test sees the whole form.
	got := partsOf(t).unused()
	for _, want := range []string{"Date.Day", "Evidence.Quote", "NoteWhen: AfterUsualEnd", "Option.ValueName", "Rule.VendorName", "YesNo: Yes"} {
		if !slices.Contains(got, want) {
			t.Errorf("%s is not a part of the form", want)
		}
	}
	for _, name := range got {
		if strings.HasSuffix(name, "NotSet") {
			t.Errorf("%s is no choice", name)
		}
	}
}
