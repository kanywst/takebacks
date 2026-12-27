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

// IsOneWord says whether the command is the tool alone, without a subcommand.
func (r Rule) IsOneWord() bool { return r.CommandName == r.VendorTool }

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

// AcceptsStart says whether the vendor accepts any value that starts like this.
func (a Allowed) AcceptsStart(start string) bool {
	if len(a.Words) > 0 {
		return slices.ContainsFunc(a.Words, func(word string) bool { return strings.HasPrefix(word, start) })
	}
	if !a.hasRange() {
		return true
	}
	for number := a.Min; number <= a.Max; number++ {
		if strings.HasPrefix(strconv.Itoa(number), start) {
			return true
		}
	}
	return false
}

func (a Allowed) hasRange() bool {
	return a.Min != 0 || a.Max != 0 || a.Unit != 0
}

// Length gives the length of time that an accepted value stands for.
func (a Allowed) Length(value string) (time.Duration, bool) {
	number, ok := wholeNumber(value)
	return time.Duration(number) * a.Unit, ok && a.Unit > 0
}

// ShortestAndLongest gives both ends of the range, or false when it is no range
// of lengths.
func (a Allowed) ShortestAndLongest() (shortest, longest time.Duration, ok bool) {
	return time.Duration(a.Min) * a.Unit, time.Duration(a.Max) * a.Unit, a.Unit > 0
}

// StandsBefore says whether the option may stand directly after the tool.
func (o Option) StandsBefore() bool {
	return o.Position == BeforeSubcommand || o.Position == Anywhere
}

// StandsAfter says whether the option may stand after the command name.
func (o Option) StandsAfter() bool {
	return o.Position == AfterCommand || o.Position == Anywhere
}

// Placeholder gives what a command shows when the value cannot be copied.
func (o Option) Placeholder() string {
	if o.ValueName != "" {
		return "<" + o.ValueName + ">"
	}
	return "<" + strings.TrimLeft(o.Name, "-") + ">"
}

// wholeNumber reads a number that has only digits and no leading zero.
func wholeNumber(text string) (int, bool) {
	if text == "" || len(text) > 1 && text[0] == '0' || strings.Trim(text, "0123456789") != "" {
		return 0, false
	}
	number, err := strconv.Atoi(text)
	return number, err == nil
}
