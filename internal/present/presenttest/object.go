package presenttest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Object is what a program reads from the JSON. It is written from the contract
// and not from the code of the program, so both can be compared.
type Object struct {
	Format    int      `json:"format"`
	Answer    string   `json:"answer"`
	Reason    string   `json:"reason"`
	Part      *string  `json:"part"`
	FirstLine string   `json:"first_line"`
	Results   []Result `json:"results"`
	Report    *string  `json:"report"`
	Notice    *string  `json:"notice"`
}

// Result is the answer for some of the things.
type Result struct {
	Things        []string `json:"things"`
	Answer        string   `json:"answer"`
	Reason        string   `json:"reason"`
	Part          *string  `json:"part"`
	Condition     *string  `json:"condition"`
	PeriodSeconds *int64   `json:"period_seconds"`
	AtLeast       *bool    `json:"at_least"`
	Until         *string  `json:"until"`
	UntilLatest   *string  `json:"until_latest"`
	SecondsLeft   *int64   `json:"seconds_left"`
	Check         *struct {
		Before []CheckLine `json:"before"`
		After  []CheckLine `json:"after"`
	} `json:"check"`
	Undo      []Line   `json:"undo"`
	Lost      []string `json:"lost"`
	Note      []Line   `json:"note"`
	Tried     *string  `json:"tried"`
	TriedOn   *string  `json:"tried_on"`
	TriedWith *string  `json:"tried_with"`
	Sources   []struct {
		Claim   string `json:"claim"`
		Quote   string `json:"quote"`
		Page    string `json:"page"`
		Checked string `json:"checked"`
	} `json:"sources"`
	PagesRead []struct {
		Page string `json:"page"`
		Read string `json:"read"`
	} `json:"pages_read"`
	CommandQuotes []struct {
		Command  string `json:"command"`
		Supports string `json:"supports"`
		Quote    string `json:"quote"`
		Page     string `json:"page"`
		Checked  string `json:"checked"`
	} `json:"command_quotes"`
	Unknown []string `json:"unknown"`
}

// Line is a step or a note.
type Line struct {
	Text    *string `json:"text"`
	Command *string `json:"command"`
}

// CheckLine is a check.
type CheckLine struct {
	Text         string  `json:"text"`
	Command      *string `json:"command"`
	ShowsOnlyNow bool    `json:"shows_only_now"`
}

// Read is strict: one object, no unknown field, and nothing behind it.
func Read(content string) (Object, error) {
	var object Object
	decoder := json.NewDecoder(bytes.NewReader([]byte(content)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&object); err != nil {
		return Object{}, fmt.Errorf("the JSON cannot be read: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return Object{}, errors.New("something follows after the JSON")
	}
	return object, nil
}
