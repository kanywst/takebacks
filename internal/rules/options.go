package rules

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// Option gives the option with this name.
func (r Rule) Option(name string) (Option, bool) {
	i := slices.IndexFunc(r.Options, func(o Option) bool { return o.Name == name })
	if i < 0 {
		return Option{}, false
	}
	return r.Options[i], true
}

// Accepts says whether the vendor accepts a value.
func (a Allowed) Accepts(value string) bool {
	if len(a.Words) > 0 {
		return slices.Contains(a.Words, value)
	}
	if !a.hasRange() {
		return true
	}
	number, ok := wholeNumber(value)
	return ok && a.Min <= number && number <= a.Max
}

func (a Allowed) hasRange() bool {
	return a.Min != 0 || a.Max != 0 || a.Unit != 0
}

// Length gives the length of time that an accepted value stands for.
func (a Allowed) Length(value string) (time.Duration, bool) {
	number, ok := wholeNumber(value)
	return time.Duration(number) * a.Unit, ok && a.Unit > 0
}

// wholeNumber reads a number that has only digits and no leading zero.
func wholeNumber(text string) (int, bool) {
	if text == "" || len(text) > 1 && text[0] == '0' || strings.Trim(text, "0123456789") != "" {
		return 0, false
	}
	number, err := strconv.Atoi(text)
	return number, err == nil
}
