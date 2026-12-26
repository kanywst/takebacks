package present

import (
	"fmt"
	"strings"
	"time"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/safe"
)

// statement gives the first line without the answer word. What does not belong
// together is a mistake in the program and is never shown.
func statement(answer engine.Answer, r engine.ThingResult) string {
	switch r.Verdict {
	case engine.Yes:
		if r.Reason == engine.NoFixedEnd {
			return "no fixed end"
		}
	case engine.Until:
		if r.Reason == engine.TimeLimit {
			return untilWhen(*r.Limit)
		}
	case engine.If:
		if r.Limit != nil {
			return r.Condition + ", until " + untilWhen(*r.Limit)
		}
		return r.Condition
	case engine.No:
		return whyNot(r)
	case engine.DontKnow:
		return whyNotKnown(answer, r)
	}
	panic("the answer and its reason do not fit")
}

func whyNot(r engine.ThingResult) string {
	switch r.Reason {
	case engine.Documented:
		return "the documentation says it cannot be undone"
	case engine.NotMentioned:
		return "way back is mentioned in the documentation"
	case engine.OnlyAChance:
		return "dependable way back, only a chance to recover some of it"
	case engine.TimeOver:
		return "the time to undo it ended " + moment(*r.Limit.End) + " (" + timeAgo(-*r.Limit.Left) + ")"
	}
	panic("a no without a reason")
}

func whyNotKnown(answer engine.Answer, r engine.ThingResult) string {
	part, before := safe.Cut(r.Part).String(), safe.Cut(r.BeforePart).String()
	switch r.Reason {
	case engine.NoRule:
		return "no rule for " + inQuotes(part)
	case engine.UnknownOption:
		return fmt.Sprintf(`the option %s is not in the rule for "%s"`, part, answer.RuleName)
	case engine.UnexpectedWord:
		return inQuotes(part) + " is not expected after " + inQuotes(before)
	case engine.PlaceOption:
		return part + " may lead to another place"
	case engine.CaseNotCovered:
		return "the rule does not cover " + inQuotes(part)
	case engine.RepeatedOption:
		return part + " is given twice"
	case engine.Incomplete:
		return whatIsMissing(part, before)
	case engine.ValueNotAccepted:
		if before != "" {
			return inQuotes(part) + " is not a value that " + before + " accepts"
		}
		return inQuotes(part) + " is not the kind of name this command needs"
	case engine.CommandInVariable:
		return "the command itself is in " + part
	case engine.AssignmentBefore:
		return "it sets " + part + " before the command"
	case engine.OtherProgram:
		return otherProgram(r.Part)
	case engine.SudoOtherAccount:
		tool, _, _ := strings.Cut(answer.RuleName, " ")
		return "sudo may make " + tool + " act on another account"
	case engine.SudoOption:
		return "sudo is given with " + inQuotes(part)
	case engine.SudoTwice:
		return "sudo is given twice"
	case engine.NotYet:
		return "this version cannot judge " + inQuotes(part) + " yet"
	}
	return notOneCommand(r)
}

func whatIsMissing(option, needed string) string {
	switch {
	case option != "":
		return option + " has no value"
	case strings.HasPrefix(needed, "-"):
		return "the command needs " + needed
	}
	return "the command names no " + needed
}

func otherProgram(path string) string {
	statement := inQuotes(safe.Cut(path).String()) + " may be another program"
	if name := path[strings.LastIndexByte(path, '/')+1:]; name != "" {
		statement += " than " + safe.Cut(name).String()
	}
	return statement
}

// notOneCommand is for the reasons that come from the reader of the text.
func notOneCommand(r engine.ThingResult) string {
	found := safe.Cut(r.Part).String()
	switch r.Part {
	case "\n":
		found = "a line break"
	case "$(":
		found = "$( )"
	case "`":
		found = "` `"
	}
	form := map[engine.Reason]string{
		"several-commands":     "it has more than one command",
		"pipe":                 "it has a pipe",
		"redirect":             "it has a redirect",
		"loop":                 "it has a loop",
		"background-job":       "it runs in the background",
		"command-substitution": "it has a command inside the command",
		"unclosed-quote":       "a quote is not closed",
		"other-shell-syntax":   "it is not one plain command",
	}[r.Reason]
	switch {
	case form == "":
		panic("a don't know without a reason")
	case r.Reason == "unclosed-quote" || found == "":
		return form
	}
	return form + " (" + found + ")"
}

// inQuotes puts a part in double quotes, unless it was typed with them.
func inQuotes(part string) string {
	if len(part) > 1 && part[0] == '"' && part[len(part)-1] == '"' {
		return part
	}
	return `"` + part + `"`
}

func untilWhen(l engine.Limit) string {
	if l.End == nil {
		return period(l.Period) + " after you run it"
	}
	return moment(*l.End) + " (" + timeLeft(*l.Left) + ")"
}

// moment cuts to the minute, so the end is never shown too late.
func moment(t time.Time) string {
	return t.Format("2006-01-02 15:04 -07:00")
}

const day = 24 * time.Hour

var units = []struct {
	length time.Duration
	name   string
}{{day, "day"}, {time.Hour, "hour"}, {time.Minute, "minute"}}

func count(d, unit time.Duration, name string) string {
	number := d / unit
	if number == 1 {
		return "1 " + name
	}
	return fmt.Sprintf("%d %ss", number, name)
}

// period is given in the largest unit that is exact.
func period(d time.Duration) string {
	for _, unit := range units {
		if d%unit.length == 0 {
			return count(d, unit.length, unit.name)
		}
	}
	return count(d, time.Minute, "minute")
}

func timeLeft(d time.Duration) string {
	if d < time.Minute {
		return "less than 1 minute left"
	}
	return twoUnits(d) + " left"
}

func timeAgo(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	}
	return twoUnits(d) + " ago"
}

// twoUnits rounds down to the two largest units. A second one of zero is left out.
func twoUnits(d time.Duration) string {
	for i, unit := range units {
		if d < unit.length {
			continue
		}
		largest := count(d, unit.length, unit.name)
		if i+1 < len(units) {
			if second := units[i+1]; d%unit.length >= second.length {
				return largest + " " + count(d%unit.length, second.length, second.name)
			}
		}
		return largest
	}
	return count(d, time.Minute, "minute")
}
