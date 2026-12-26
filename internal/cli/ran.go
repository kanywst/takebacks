package cli

import (
	"strconv"
	"strings"
	"time"
)

const (
	digits     = "0123456789"
	maxMinutes = 36500 * 24 * 60
)

// readRan gives the moment that --ran stands for, or nothing without --ran.
func readRan(value *string, now time.Time, zone *time.Location) (*time.Time, *usageProblem) {
	if value == nil {
		return nil, nil
	}
	quoted := `--ran "` + shortened(*value) + `"`
	if strings.Trim(*value, digits+"dhm") == "" {
		ago, ok := howLongAgo(*value)
		if !ok {
			return nil, &usageProblem{problem: "cannot read " + quoted, help: ranForms}
		}
		moment := now.Add(-ago)
		return &moment, nil
	}
	clock, offset, ok := dateAndTime(*value)
	if !ok {
		return nil, &usageProblem{problem: "cannot read " + quoted, help: ranForms}
	}
	moment := clock.Add(-offset.fromUTC)
	if !offset.given {
		var before time.Duration
		if moment, before, ok = localMoment(clock, zone); !ok {
			return nil, &usageProblem{
				problem: quoted + " does not exist in your time zone",
				help:    "add an offset, such as " + *value + offsetText(before) + "\n",
			}
		}
	}
	if moment.After(now) {
		return nil, &usageProblem{problem: quoted + " is in the future", help: ranForms}
	}
	return &moment, nil
}

// howLongAgo reads days, hours and minutes in this order, such as 1d12h.
func howLongAgo(text string) (time.Duration, bool) {
	minutes := 0
	rest := text
	for _, unit := range []struct {
		letter  string
		minutes int
	}{{"d", 24 * 60}, {"h", 60}, {"m", 1}} {
		number, after, found := strings.Cut(rest, unit.letter)
		if !found {
			continue
		}
		count, ok := wholeNumber(number)
		if !ok || count > maxMinutes/unit.minutes {
			return 0, false
		}
		minutes += count * unit.minutes
		rest = after
	}
	if rest != "" || text == "" || minutes > maxMinutes {
		return 0, false
	}
	return time.Duration(minutes) * time.Minute, true
}

func wholeNumber(text string) (int, bool) {
	if text == "" || strings.Trim(text, digits) != "" {
		return 0, false
	}
	number, err := strconv.Atoi(text)
	return number, err == nil
}

type offset struct {
	given   bool
	fromUTC time.Duration
}

// dateAndTime reads YYYY-MM-DDTHH:MM with optional seconds and an optional
// offset. The time is given as if it were in UTC.
func dateAndTime(text string) (time.Time, offset, bool) {
	const form = "2006-01-02T15:04"
	if len(text) < len(form) {
		return time.Time{}, offset{}, false
	}
	clock, rest := text[:len(form)], text[len(form):]
	if len(rest) >= 3 && rest[0] == ':' {
		clock, rest = clock+rest[:3], rest[3:]
	} else {
		clock += ":00"
	}
	// Parse checks the days of each month. It would also take a comma or a
	// fraction, which cannot come in because the length is fixed.
	parsed, err := time.Parse(form+":05", clock)
	if err != nil || parsed.Year() < 1970 {
		return time.Time{}, offset{}, false
	}
	from, ok := readOffset(rest)
	return parsed, from, ok
}

func readOffset(text string) (offset, bool) {
	switch {
	case text == "":
		return offset{}, true
	case text == "Z":
		return offset{given: true}, true
	case len(text) != len("+09:00") || text[3] != ':' || text[0] != '+' && text[0] != '-':
		return offset{}, false
	}
	hours, hoursOK := wholeNumber(text[1:3])
	minutes, minutesOK := wholeNumber(text[4:])
	if !hoursOK || !minutesOK || hours > 23 || minutes > 59 {
		return offset{}, false
	}
	from := time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute
	if text[0] == '-' {
		from = -from
	}
	return offset{given: true, fromUTC: from}, true
}

// localMoment gives the moment at which the clocks showed this time. Of two it
// gives the earlier one, because that leaves less time. When there is none, it
// gives the offset that was used before the clocks went forward.
func localMoment(clock time.Time, zone *time.Location) (moment time.Time, before time.Duration, ok bool) {
	// No place is more than two days away from UTC, so every offset that could
	// belong to this time is used at some point between these two.
	const margin = 48 * time.Hour
	last := clock.Add(margin)
	for at := clock.Add(-margin); ; {
		_, seconds := at.In(zone).Zone()
		used := time.Duration(seconds) * time.Second
		candidate := clock.Add(-used)
		start, end := at.In(zone).ZoneBounds()
		switch {
		case !start.IsZero() && candidate.Before(start):
			// The time was already skipped when this offset came into use.
			return time.Time{}, before, false
		case end.IsZero() || candidate.Before(end):
			return candidate, used, true
		case end.After(last):
			return time.Time{}, used, false
		}
		at, before = end, used
	}
}

func offsetText(d time.Duration) string {
	return time.Time{}.In(time.FixedZone("", int(d/time.Second))).Format("-07:00")
}
