package presenttest

import (
	"strings"
	"testing"
)

// The JSON here is the first example of the contract, on fewer lines. The text is
// the example of the functional specification, with month/b in the second place.
const (
	goodText = `NO the documentation says it cannot be undone (never/a)

never/a:

  lost    the thing never/a
  source  it cannot be undone:
          "Things of the kind never cannot be recovered."
          https://example.com/demo/delete
          checked 2026-12-26

month/b: UNTIL 30 days after you run it

  undo    demo restore month/b
  tried   no
  source  it can be undone:
          "Things of the kind month can be restored for 30 days."
          https://example.com/demo/delete
          checked 2026-12-26

Already ran it? Add --ran 2h to see the time left.

Information from vendor documentation, not a guarantee.
`
	goodJSON = `{
  "format": 1, "answer": "NO", "reason": "documented", "part": null,
  "first_line": "NO the documentation says it cannot be undone (never/a)",
  "results": [
    {
      "things": ["never/a"], "answer": "NO", "reason": "documented", "part": null, "condition": null,
      "period_seconds": null, "at_least": null, "until": null, "until_latest": null, "seconds_left": null,
      "check": null, "undo": null, "lost": ["the thing never/a"], "note": null,
      "tried": null, "tried_on": null, "tried_with": null,
      "sources": [{"claim": "it cannot be undone", "quote": "Things of the kind never cannot be recovered.",
        "page": "https://example.com/demo/delete", "checked": "2026-12-26"}],
      "pages_read": null, "command_quotes": null, "unknown": []
    },
    {
      "things": ["month/b"], "answer": "UNTIL", "reason": "time-limit", "part": null, "condition": null,
      "period_seconds": 2592000, "at_least": false, "until": null, "until_latest": null, "seconds_left": null,
      "check": null, "undo": [{"text": null, "command": "demo restore month/b"}], "lost": null, "note": null,
      "tried": "no", "tried_on": null, "tried_with": null,
      "sources": [{"claim": "it can be undone", "quote": "Things of the kind month can be restored for 30 days.",
        "page": "https://example.com/demo/delete", "checked": "2026-12-26"}],
      "pages_read": null,
      "command_quotes": [{"command": "demo restore month/b", "supports": "command", "quote": "demo restore <thing>",
        "page": "https://example.com/demo/restore", "checked": "2026-12-26"}],
      "unknown": ["until", "seconds_left"]
    }
  ],
  "report": null, "notice": "Information from vendor documentation, not a guarantee."
}
`
)

func shipped(t *testing.T) Schema {
	t.Helper()
	schema, err := ShippedSchema()
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func replace(t *testing.T, text, old, changed string) string {
	t.Helper()
	if !strings.Contains(text, old) {
		t.Fatalf("%q is not there", old)
	}
	return strings.Replace(text, old, changed, 1)
}

func TestTheGoodExampleFits(t *testing.T) {
	if err := (Output{"demo delete never/a month/b", goodText, goodJSON}).Check(shipped(t)); err != nil {
		t.Error(err)
	}
}

func TestObjectsThatMustNotFit(t *testing.T) {
	schema := shipped(t)
	for _, test := range []struct{ name, old, changed, place string }{
		{"a field is missing at the top", `"report": null, `, "", "report: expected this field"},
		{"a field is missing in a result", `"tried": "no", `, "", "results[1].tried: expected this field"},
		{"a text for a number", "2592000", `"2592000"`, "results[1].period_seconds: expected the type"},
		{"an answer that does not exist", `"answer": "UNTIL"`, `"answer": "MAYBE"`, "results[1].answer: expected one of"},
		{"an entry twice", `["until", "seconds_left"]`, `["until", "until"]`, "results[1].unknown[1]: expected each entry once"},
		{"a date that is none", `"checked": "2026-12-26"}],
      "pages_read": null, "command_quotes": null`, `"checked": "yesterday"}],
      "pages_read": null, "command_quotes": null`, "results[0].sources[0].checked: expected a text like"},
		{"a moment without an offset", `"at_least": false, "until": null`, `"at_least": false, "until": "2027-01-02T03:10:00"`, "results[1].until: expected the format date-time"},
		{"a check without its command", `"seconds_left": null,
      "check": null, "undo": [`, `"seconds_left": null,
      "check": {"before": null, "after": [{"text": "is it on?", "shows_only_now": false}]}, "undo": [`, "results[1].check.after[0].command: expected this field"},
	} {
		object := replace(t, goodJSON, test.old, test.changed)
		Keep(t, "fits-not", object)
		err := schema.Fits([]byte(object))
		if err == nil || !strings.HasPrefix(err.Error(), test.place) {
			t.Errorf("%s: got %v, want %s", test.name, err, test.place)
		}
	}
	start, _, _ := strings.Cut(goodJSON, `"results"`)
	object := start + `"results": [], "report": null, "notice": null}`
	Keep(t, "fits-not", object)
	if err := schema.Fits([]byte(object)); err == nil || err.Error() != "results: expected at least 1 entries, got 0" {
		t.Errorf("no results: got %v", err)
	}
	for _, object := range []string{"", "{", goodJSON + "{}", `[]`} {
		if schema.Fits([]byte(object)) == nil {
			t.Errorf("%.20q fits", object)
		}
	}
}

func TestSchemasThatAreRefused(t *testing.T) {
	for schema, want := range map[string]string{
		`{"properties": {"a": {"maxLength": 3}}}`:            "#/properties/a: this check does not know the word maxLength",
		`{"$defs": {"b": {"items": {"$ref": "#/$defs/a"}}}}`: "the $ref #/$defs/a leads nowhere",
		`{"$ref": "https://example.com/other.json"}`:         "the $ref https://example.com/other.json leads nowhere",
		`{"oneOf": [{"type": "null"}, {"not": {}}]}`:         "#/oneOf/1: this check does not know the word not",
		`{"format": "email"}`:                                "#/format: nothing is known about the format email",
		`{"items": true}`:                                    "#/items: it is no schema",
		`{"properties": []}`:                                 "#/properties: it is no object",
		`{"pattern": "("}`:                                   "error parsing regexp",
		`[]`:                                                 "the schema is no object",
		`{"type": "null"`:                                    "it is not JSON",
	} {
		if _, err := ReadSchema([]byte(schema)); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", schema, err, want)
		}
	}
}

// Each word of the schema has to do something.
func TestEachWordOfTheSchemaIsChecked(t *testing.T) {
	for _, test := range []struct{ schema, fits, fitsNot string }{
		{`{"type": "integer"}`, `3`, `3.5`},
		{`{"type": "number"}`, `3.5`, `"3"`},
		{`{"type": ["boolean", "null"]}`, `null`, `0`},
		{`{"type": "array"}`, `[]`, `{}`},
		{`{"type": "object"}`, `{}`, `[]`},
		{`{"const": 1}`, `1`, `2`},
		{`{"enum": ["a", null]}`, `null`, `"b"`},
		{`{"pattern": "^a$"}`, `"a"`, `"ab"`},
		{`{"format": "uri"}`, `"https://example.com/a#b"`, `"example.com"`},
		{`{"format": "date-time"}`, `"2026-12-26T05:10:00+00:00"`, `"2026-12-26"`},
		{`{"required": ["a"]}`, `{"a": 1}`, `{"b": 1}`},
		{`{"properties": {"a": {"type": "null"}}}`, `{"b": 1}`, `{"a": 1}`},
		{`{"items": {"type": "null"}}`, `[null]`, `[null, 1]`},
		{`{"minItems": 2}`, `[1, 1]`, `[1]`},
		{`{"uniqueItems": true}`, `[1, 2]`, `[1, 1]`},
		{`{"minimum": 1}`, `1`, `0`},
		{`{"oneOf": [{"type": "string"}, {"const": "a"}]}`, `"b"`, `"a"`},
		{`{"$ref": "#/$defs/a", "$defs": {"a": {"const": 1}}}`, `1`, `2`},
	} {
		schema, err := ReadSchema([]byte(test.schema))
		if err != nil {
			t.Fatal(err)
		}
		if err := schema.Fits([]byte(test.fits)); err != nil {
			t.Errorf("%s: %v", test.schema, err)
		}
		if schema.Fits([]byte(test.fitsNot)) == nil {
			t.Errorf("%s: %s fits", test.schema, test.fitsNot)
		}
	}
}

func TestTextAndJSONThatDiffer(t *testing.T) {
	for _, test := range []struct{ name, text, content, want string }{
		{
			"a line that has no field", replace(t, goodText, "  tried   no\n", "  tried   no\n          it is quick\n"), goodJSON,
			`the JSON does not have the line "it is quick" of the row "tried"`,
		},
		{
			"another command", replace(t, goodText, "demo restore month/b", "demo restore month/c"), goodJSON,
			`the JSON does not have the line "demo restore month/c" of the row "undo"`,
		},
		{
			"a paragraph that has no field", replace(t, goodText, "\nAlready", "\nSee also the page.\n\nAlready"), goodJSON,
			`the JSON does not have the line "See also the page."`,
		},
		{
			"a fact is missing in the text", replace(t, goodText, "  lost    the thing never/a\n", ""), goodJSON,
			`the text does not have "the thing never/a" of the row "lost"`,
		},
		{
			"another first line", goodText, replace(t, goodJSON, "undone (never/a)", "undone"),
			"the first line of the text is",
		},
		{
			"another period", goodText, replace(t, goodJSON, "2592000", "2678400"),
			`the line "UNTIL 30 days after you run it" does not say "31 days after you run it"`,
		},
		{
			"at least is missing", goodText, replace(t, goodJSON, `"at_least": false`, `"at_least": true`),
			"at_least is true",
		},
		{
			"another name", goodText, replace(t, goodJSON, `["month/b"]`, `["month/c"]`),
			`the line "month/b: UNTIL 30 days after you run it" is not the heading of results[1]`,
		},
		{
			"no notice", goodText, replace(t, goodJSON, `"notice": "Information from vendor documentation, not a guarantee."`, `"notice": null`),
			"the JSON does not have the line",
		},
		{
			"another reason at the top", goodText, replace(t, goodJSON, `"reason": "documented"`, `"reason": "not-mentioned"`),
			"the top of the JSON is not its first result",
		},
		{
			"a field that is not known", goodText, replace(t, goodJSON, `"report": null`, `"report": null, "more": 1`),
			"the JSON cannot be read",
		},
	} {
		if err := Agree(test.text, test.content); err == nil || !strings.HasPrefix(err.Error(), test.want) {
			t.Errorf("%s:\ngot  %v\nwant %s", test.name, err, test.want)
		}
	}
}

func TestTheMessagesNameTheCommand(t *testing.T) {
	schema := shipped(t)
	for want, output := range map[string]Output{
		`"demo delete a": the JSON does not fit the schema: results[1].undo[0].command: expected this field`: {
			"demo delete a", goodText, replace(t, goodJSON, `"text": null, "command": "demo restore month/b"`, `"text": null`),
		},
		`"demo delete a": text and JSON differ: the JSON does not have the line "demo"`: {
			"demo delete a", replace(t, goodText, "demo restore month/b", "demo"), goodJSON,
		},
		`"demo delete a": the JSON has U+202E`:                       {"demo delete a", goodText, replace(t, goodJSON, "month/b", "month/\u202eb")},
		`"demo delete a": the JSON does not end with one line break`: {"demo delete a", goodText, goodJSON + "\n"},
	} {
		if err := output.Check(schema); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("got  %v\nwant %s", err, want)
		}
	}
}
