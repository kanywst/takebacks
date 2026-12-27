package engine

import (
	"reflect"
	"slices"
	"testing"
	"unsafe"

	"github.com/kanywst/takebacks/internal/rules"
)

// eachFieldCounts sets one field after the other. Each has to make a difference,
// so that a new field cannot be forgotten in a comparison.
func eachFieldCounts[T any](t *testing.T, same func(a, b T) bool, except ...string) {
	t.Helper()
	var empty T
	if !same(empty, empty) {
		t.Errorf("%T: two empty ones are not the same", empty)
	}
	of := reflect.TypeFor[T]()
	for i := range of.NumField() {
		var changed, again T
		for _, x := range []*T{&changed, &again} {
			field := reflect.ValueOf(x).Elem().Field(i)
			// The fields of the engine cannot be set from outside otherwise.
			fillIn(t, reflect.NewAt(field.Type(), unsafe.Pointer(field.UnsafeAddr())).Elem())
		}
		name := of.Field(i).Name
		if got, want := !same(empty, changed) && !same(changed, empty), !slices.Contains(except, name); got != want {
			t.Errorf("%T: the field %s makes a difference: %v", empty, name, got)
		}
		if !same(changed, again) {
			t.Errorf("%T: two equal fields %s are not the same", empty, name)
		}
	}
}

func fillIn(t *testing.T, field reflect.Value) {
	t.Helper()
	switch field.Kind() {
	case reflect.String:
		field.SetString("x")
	case reflect.Bool:
		field.SetBool(true)
	case reflect.Int, reflect.Int64:
		field.SetInt(1)
	case reflect.Pointer:
		field.Set(reflect.New(field.Type().Elem()))
	case reflect.Slice:
		field.Set(reflect.MakeSlice(field.Type(), 1, 1))
	case reflect.Struct:
		fillIn(t, field.Field(0))
	default:
		t.Fatalf("nothing is known about %s", field.Type())
	}
}

func TestEachFieldCountsWhenTwoAreCompared(t *testing.T) {
	eachFieldCounts(t, sameCommand)
	eachFieldCounts(t, sameStep)
	eachFieldCounts(t, sameRow)
	eachFieldCounts(t, sameRows)
	eachFieldCounts(t, sameLimit)
	// These are filled from the rows, which are compared by themselves.
	eachFieldCounts(t, sameSoFar, "Things", "Checks", "UndoSteps", "Losses", "Notes", "Tried", "Sources", "PagesRead", "CommandQuotes")
	one, other := rules.CommandTemplate{Text: "a"}, rules.CommandTemplate{Text: "a"}
	if !sameRow(row{command: &one}, row{command: &other}) {
		t.Error("two commands that say the same are not the same")
	}
}
