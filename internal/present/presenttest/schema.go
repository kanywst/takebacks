package presenttest

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Schema is a JSON Schema that uses only the words that this check knows. Any
// other word is an error, so nothing in the file is skipped in silence.
type Schema struct {
	root map[string]any
}

// ReadSchema looks at every word of a schema before it is used.
func ReadSchema(content []byte) (Schema, error) {
	value, err := readOne(content)
	if err != nil {
		return Schema{}, err
	}
	root, ok := value.(map[string]any)
	if !ok {
		return Schema{}, errors.New("the schema is no object")
	}
	s := Schema{root: root}
	return s, s.checkWords("#", root)
}

// ShippedSchema reads the file that people get. A test runs in the folder of its
// package, so the file is looked for from there upwards.
func ShippedSchema() (Schema, error) {
	folder, err := os.Getwd()
	if err != nil {
		return Schema{}, fmt.Errorf("the schema cannot be found: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(folder, "go.mod")); err == nil {
			break
		}
		if folder == filepath.Dir(folder) {
			return Schema{}, errors.New("no folder above has a go.mod")
		}
		folder = filepath.Dir(folder)
	}
	content, err := os.ReadFile(filepath.Join(folder, "docs", "answer.schema.json"))
	if err != nil {
		return Schema{}, fmt.Errorf("the schema cannot be read: %w", err)
	}
	return ReadSchema(content)
}

// readOne reads exactly one JSON value. Numbers stay as they are written.
func readOne(content []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("it is not JSON: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("something follows after the JSON")
	}
	return value, nil
}

func (s Schema) checkWords(place string, schema map[string]any) error {
	for _, word := range slices.Sorted(maps.Keys(schema)) {
		at := place + "/" + word
		var err error
		switch value := schema[word]; word {
		case "$schema", "title", "type", "const", "enum", "required", "minItems", "uniqueItems", "minimum":
		case "pattern":
			text, _ := value.(string)
			_, err = regexp.Compile(text)
		case "format":
			if value != "date-time" && value != "uri" {
				err = fmt.Errorf("%s: nothing is known about the format %v", at, value)
			}
		case "$ref":
			_, err = s.follow(value)
		case "items":
			err = s.checkSchema(at, value)
		case "properties", "$defs":
			named, ok := value.(map[string]any)
			if !ok {
				return fmt.Errorf("%s: it is no object", at)
			}
			for _, name := range slices.Sorted(maps.Keys(named)) {
				if err := s.checkSchema(at+"/"+name, named[name]); err != nil {
					return err
				}
			}
		case "oneOf":
			all, _ := value.([]any)
			for i, one := range all {
				if err := s.checkSchema(fmt.Sprintf("%s/%d", at, i), one); err != nil {
					return err
				}
			}
		default:
			err = fmt.Errorf("%s: this check does not know the word %s", place, word)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s Schema) checkSchema(place string, value any) error {
	schema, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: it is no schema", place)
	}
	return s.checkWords(place, schema)
}

func (s Schema) follow(reference any) (map[string]any, error) {
	text, _ := reference.(string)
	name, ok := strings.CutPrefix(text, "#/$defs/")
	all, _ := s.root["$defs"].(map[string]any)
	schema, found := all[name].(map[string]any)
	if !ok || !found {
		return nil, fmt.Errorf("the $ref %v leads nowhere", reference)
	}
	return schema, nil
}

// Fits gives the first place where a JSON text is not as the schema says, and
// what was expected there.
func (s Schema) Fits(content []byte) error {
	value, err := readOne(content)
	if err != nil {
		return err
	}
	return s.fits("", s.root, value)
}

func (s Schema) fits(place string, schema map[string]any, value any) error {
	expected := func(what string, x any) error {
		if place == "" {
			place = "the whole object"
		}
		return fmt.Errorf("%s: expected %s %v, got %.80v", place, what, x, value)
	}
	if reference, ok := schema["$ref"]; ok {
		target, err := s.follow(reference)
		if err != nil {
			return err
		}
		if err := s.fits(place, target, value); err != nil {
			return err
		}
	}
	if want, ok := schema["type"]; ok && !isOfType(want, value) {
		return expected("the type", want)
	}
	if want, ok := schema["const"]; ok && !reflect.DeepEqual(want, value) {
		return expected("the value", want)
	}
	if want, ok := schema["enum"].([]any); ok && !slices.ContainsFunc(want, func(x any) bool { return reflect.DeepEqual(x, value) }) {
		return expected("one of", want)
	}
	if all, ok := schema["oneOf"].([]any); ok {
		fitting := 0
		for _, one := range all {
			if s.fits(place, one.(map[string]any), value) == nil {
				fitting++
			}
		}
		if fitting != 1 {
			return expected("exactly one of", all)
		}
	}
	switch value := value.(type) {
	case string:
		if pattern, ok := schema["pattern"].(string); ok && !regexp.MustCompile(pattern).MatchString(value) {
			return expected("a text like", pattern)
		}
		if format, ok := schema["format"].(string); ok && !hasFormat(format, value) {
			return expected("the format", format)
		}
	case json.Number:
		if least, ok := schema["minimum"].(json.Number); ok && asNumber(value) < asNumber(least) {
			return expected("at least", least)
		}
	case []any:
		return s.fitsList(place, schema, value)
	case map[string]any:
		return s.fitsObject(place, schema, value)
	}
	return nil
}

func (s Schema) fitsList(place string, schema map[string]any, value []any) error {
	if least, ok := schema["minItems"].(json.Number); ok && float64(len(value)) < asNumber(least) {
		return fmt.Errorf("%s: expected at least %s entries, got %d", place, least, len(value))
	}
	for i, x := range value {
		at := fmt.Sprintf("%s[%d]", place, i)
		if schema["uniqueItems"] == true && slices.ContainsFunc(value[:i], func(y any) bool { return reflect.DeepEqual(x, y) }) {
			return fmt.Errorf("%s: expected each entry once, got %v again", at, x)
		}
		if items, ok := schema["items"].(map[string]any); ok {
			if err := s.fits(at, items, x); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s Schema) fitsObject(place string, schema, value map[string]any) error {
	if place != "" {
		place += "."
	}
	required, _ := schema["required"].([]any)
	for _, name := range required {
		if _, ok := value[name.(string)]; !ok {
			return fmt.Errorf("%s%s: expected this field, and it is missing", place, name)
		}
	}
	properties, _ := schema["properties"].(map[string]any)
	for _, name := range slices.Sorted(maps.Keys(properties)) {
		if x, ok := value[name]; ok {
			if err := s.fits(place+name, properties[name].(map[string]any), x); err != nil {
				return err
			}
		}
	}
	return nil
}

func isOfType(want, value any) bool {
	if all, ok := want.([]any); ok {
		return slices.ContainsFunc(all, func(one any) bool { return isOfType(one, value) })
	}
	switch value := value.(type) {
	case nil:
		return want == "null"
	case string:
		return want == "string"
	case bool:
		return want == "boolean"
	case json.Number:
		_, err := strconv.ParseInt(value.String(), 10, 64)
		return want == "number" || want == "integer" && err == nil
	case []any:
		return want == "array"
	case map[string]any:
		return want == "object"
	}
	return false
}

func asNumber(n json.Number) float64 {
	number, err := n.Float64()
	if err != nil {
		panic(err) // the reader has let it through as a number
	}
	return number
}

var uri = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:[A-Za-z0-9._~:/?#\[\]@!$&'()*+,;=%-]+$`)

func hasFormat(format, value string) bool {
	if format == "uri" {
		return uri.MatchString(value)
	}
	_, err := time.Parse(time.RFC3339, value)
	return err == nil
}
