package rules

import "testing"

// withFirstWord makes the rule take its first word as the place <shelf>.
func withFirstWord(r *Rule) {
	r.Things.FirstWord = "<shelf>"
	undo := r.Outcomes[1].UndoSteps[0].Command
	undo.Text += " --from <shelf>"
	undo.Placeholders = append(undo.Placeholders, Placeholder{Name: "<shelf>", FilledFrom: FirstWord})
}

func TestProblemsOfAFirstWord(t *testing.T) {
	for _, worse := range []WorseOption{Exists, NotKnown} {
		good := fullRule()
		withFirstWord(&good)
		good.WorseOption = worse
		for _, problem := range New(good).Problems() {
			t.Errorf("a complete rule: %v", problem)
		}
	}
	const last = 2 // the placeholder that is filled from it
	for _, test := range []struct {
		name   string
		change func(*Rule)
		want   string
	}{
		{"names from an option", func(r *Rule) {
			r.Options[1].Effect = NamesThing
			r.Things.TakenFrom, r.Things.OptionName = TakenFromOptionValue, "--region"
		}, "the names do not come from words"},
		{"no names", func(r *Rule) { r.Things.TakenFrom = Nowhere }, "the names do not come from words"},
		{"the name of a part", func(r *Rule) { r.Things.FirstWord = "<kind>" }, "is a part of a pattern"},
		{"no signs around it", func(r *Rule) { r.Things.FirstWord = "shelf" }, "is no placeholder"},
		{"one sign around it", func(r *Rule) { r.Things.FirstWord = "<shelf" }, "is no placeholder"},
		{"nothing between the signs", func(r *Rule) { r.Things.FirstWord = "<>" }, "is no placeholder"},
		{"a space in it", func(r *Rule) { r.Things.FirstWord = "<the shelf>" }, "is no placeholder"},
		{"no worse option", func(r *Rule) { r.WorseOption = None }, "a worse option"},
		{"only a shorter period", func(r *Rule) { r.WorseOption = ShorterPeriod }, "a worse option"},
		{"a place that the rule does not have", func(r *Rule) { r.Things.FirstWord = "" }, "<shelf> is filled from the first word"},
		{"another place", func(r *Rule) { r.Things.FirstWord = "<remote>" }, "<shelf> is filled from the first word"},
		{"a place with a source", func(r *Rule) { r.Outcomes[1].UndoSteps[0].Command.Placeholders[last].Source = "kind" }, "it has no source"},
	} {
		t.Run(test.name, func(t *testing.T) {
			expectProblem(t, func(r *Rule) { withFirstWord(r); test.change(r) }, test.want)
		})
	}
}

func TestProblemsOfSigns(t *testing.T) {
	for signs, want := range map[string]string{
		"*+*": "twice", "*a": `"a" cannot be`, "Z": `"Z" cannot be`, "7": `"7" cannot be`, "é": `"é" cannot be`,
		"/": `"/" cannot be`, "<": `"<" cannot be`, ">": `">" cannot be`, " ": `" " cannot be`,
	} {
		expectProblem(t, func(r *Rule) { r.Things.SignsNotCovered = signs }, want)
	}
	for pattern, sign := range map[string]string{"<kind>:<name>": ":", "s3+x/<name>": "+", "<kind>/x@": "@"} {
		expectProblem(t, func(r *Rule) {
			r.Things.Patterns = append(r.Things.Patterns, pattern)
			r.Things.SignsNotCovered = "*" + sign
		}, `the sign "`+sign+`" stands in the pattern`)
	}
	good := fullRule()
	good.Things.SignsNotCovered = ":*+^~"
	for _, problem := range New(good).Problems() {
		t.Errorf("signs that no pattern has: %v", problem)
	}
}
