package presenttest

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// jsonFolder names a folder for every JSON that the tests make. Another program
// can check them there against the schema, which is done by hand.
const jsonFolder = "TAKEBACKS_JSON_FOLDER"

// Output is one answer in both forms, with the command that it is for.
type Output struct {
	Command, Text, JSON string
}

// Check looks at everything that has to be true for each output: the JSON fits
// the schema, is safe to print and says what the text says.
func (o Output) Check(schema Schema) error {
	if err := schema.Fits([]byte(o.JSON)); err != nil {
		return fmt.Errorf("%.200q: the JSON does not fit the schema: %w", o.Command, err)
	}
	if err := safeToPrint(o.JSON); err != nil {
		return fmt.Errorf("%.200q: %w", o.Command, err)
	}
	// The text shows a byte that is not UTF-8 as a sign such as \xff. The JSON
	// cannot say which byte it was, so there is nothing to compare.
	if !utf8.ValidString(o.Command) {
		return nil
	}
	if err := Agree(o.Text, o.JSON); err != nil {
		return fmt.Errorf("%.200q: text and JSON differ: %w", o.Command, err)
	}
	return nil
}

func safeToPrint(content string) error {
	if !utf8.ValidString(content) {
		return fmt.Errorf("the JSON is not valid UTF-8")
	}
	for i, r := range content {
		if r != '\n' && (unicode.Is(unicode.C, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) ||
			unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || unicode.Is(unicode.Variation_Selector, r)) {
			return fmt.Errorf("the JSON has %U at %d", r, i)
		}
	}
	if !strings.HasSuffix(content, "}\n") || strings.HasSuffix(content, "\n\n") {
		return fmt.Errorf("the JSON does not end with one line break")
	}
	return nil
}

// CheckOutput fails a test when the two forms of an answer are not right.
func CheckOutput(t *testing.T, o Output) {
	t.Helper()
	schema, err := ShippedSchema()
	if err != nil {
		t.Fatal(err)
	}
	if err := o.Check(schema); err != nil {
		t.Error(err)
	}
	Keep(t, "fits", o.JSON)
}

// Keep writes a JSON into the folder for the check by hand. It does nothing when
// no folder is named. The name comes from the content, so each stands there once.
func Keep(t *testing.T, kind, content string) {
	t.Helper()
	folder := os.Getenv(jsonFolder)
	if folder == "" {
		return
	}
	folder = filepath.Join(folder, kind)
	if err := os.MkdirAll(folder, 0o750); err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("%x.json", sha256.Sum256([]byte(content)))
	if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
