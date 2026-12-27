package engine

import (
	"fmt"
	"time"
)

// realAnswer is the answer for a command without an open word.
type realAnswer struct {
	command string
	result  ThingResult
}

// betterAnswer is the message for a change that made an answer better.
func betterAnswer(rule, first, second string, ran *time.Time, before, after ThingResult) string {
	return fmt.Sprintf("the rule %s gives a better answer after a change, %s\n%s\n%s",
		rule, ranText(ran), answerText(first, before), answerText(second, after))
}

// promisesTooMuch compares the answer for an open word with the real ones. The
// message names a real value that shows the mistake. Without one it is empty.
func promisesTooMuch(rule, command string, ran *time.Time, open ThingResult, real []realAnswer) string {
	var results []ThingResult
	for _, r := range real {
		results = append(results, r.result)
	}
	why := contradicts(open, results)
	if why == "" {
		return ""
	}
	// The first value with which the same is wrong is the one that shows it.
	shows := real[len(real)-1]
	for i := range results {
		if contradicts(open, results[:i+1]) == why {
			shows = real[i]
			break
		}
	}
	return fmt.Sprintf("the rule %s promises too much for an open word, %s: %s\n%s\n%s",
		rule, ranText(ran), why, answerText(command, open), answerText(shows.command, shows.result))
}

func ranText(ran *time.Time) string {
	if ran == nil {
		return "without --ran"
	}
	return "with --ran " + ran.Format(time.RFC3339)
}

func answerText(command string, r ThingResult) string {
	verdict := map[Verdict]string{Yes: "YES", Until: "UNTIL", If: "IF", No: "NO", DontKnow: "DON'T KNOW"}[r.Verdict]
	limit := "no limit"
	switch {
	case r.Limit != nil && r.Limit.AtLeast:
		limit = "limit at least " + r.Limit.Period.String()
	case r.Limit != nil:
		limit = "limit " + r.Limit.Period.String()
	}
	return fmt.Sprintf("%q: %s %s, %s", command, verdict, r.Reason, limit)
}
