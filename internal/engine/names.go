package engine

import (
	"slices"
	"strings"

	"github.com/kanywst/takebacks/internal/rules"
)

// thing is one thing that the command names.
type thing struct {
	typed    string
	open     *openWord
	position int
	parts    []namePart // the whole thing comes last, as rules.WholeThing
	// starts has what is known about each named part. Things with the same starts
	// have the same answer.
	starts []rules.PartStarts
}

// namePart is a named part of a pattern with the text that stands there. Without
// isWhole, only the start is known. It has no name when no pattern is certain.
type namePart struct {
	name, text string
	isWhole    bool
}

// nameReader splits names by the patterns of one rule.
type nameReader struct {
	asks     rules.Questions
	patterns [][]string // in pieces
	mostly   int        // the most named parts that a pattern has
	// isCopied is set when an aws command takes the whole thing.
	isCopied bool
}

func newNameReader(rule rules.Rule, asks rules.Questions) nameReader {
	r := nameReader{asks: asks}
	for _, pattern := range rule.Things.Patterns {
		pieces, err := rules.PatternPieces(pattern)
		if err != nil {
			panic("a pattern cannot be read") // the check of the rules finds it before it ships
		}
		r.patterns = append(r.patterns, pieces)
		r.mostly = max(r.mostly, countParts(pieces))
	}
	r.isCopied = slices.ContainsFunc(allTemplates(rule), func(t *rules.CommandTemplate) bool {
		return isOfAWS(t.Text) && slices.ContainsFunc(t.Placeholders, func(p rules.Placeholder) bool {
			return p.FilledFrom == rules.ThingPart && p.Source == rules.WholeThing
		})
	})
	return r
}

func countParts(pieces []string) int {
	count := 0
	for _, piece := range pieces {
		if _, isPart := rules.PartName(piece); isPart {
			count++
		}
	}
	return count
}

// read gives false when no pattern fits, whatever an open name turns out to be.
func (r nameReader) read(name text) (thing, bool) {
	t := thing{typed: name.typed, open: name.open, position: name.position}
	parts, fits := r.parts(name)
	whole := namePart{name: rules.WholeThing, text: name.start(), isWhole: name.open == nil}
	switch {
	case r.isCopied && namesContent(name.start()):
		// Nobody can see what the AWS CLI finds there. This comes before the
		// patterns, because it does accept such a name.
		parts, fits, whole = unknownParts(r.mostly), true, namePart{name: rules.WholeThing}
		if t.open == nil {
			t.open = &openWord{}
		}
	case name.open.mayAddWords():
		parts, whole = unknownParts(len(parts)), namePart{name: rules.WholeThing}
	}
	for _, p := range parts {
		t.starts = append(t.starts, r.asks.StartsOf(p.text, p.isWhole))
	}
	t.parts = append(parts, whole)
	return t, fits
}

func unknownParts(count int) []namePart {
	return make([]namePart, count)
}

// parts splits a name by the first pattern that fits. An open name is split only
// when exactly one pattern can still fit.
func (r nameReader) parts(name text) ([]namePart, bool) {
	var found [][]namePart
	most := 0
	for _, pieces := range r.patterns {
		parts, fits := split(pieces, name.start(), name.open == nil)
		if fits && name.open == nil {
			return parts, true
		}
		if fits {
			found = append(found, parts)
			most = max(most, len(parts))
		}
	}
	switch len(found) {
	case 0:
		return nil, false
	case 1:
		return found[0], true
	}
	return unknownParts(most), true
}

// split goes through the pieces of a pattern. When the text is only a start, the
// part in which it ends is not whole, and nothing is known about the later ones.
func split(pieces []string, rest string, isWhole bool) ([]namePart, bool) {
	var parts []namePart
	ended := false // the known start ended before this piece
	for _, piece := range pieces {
		name, isPart := rules.PartName(piece)
		switch {
		case ended:
			if isPart {
				parts = append(parts, namePart{name: name})
			}
			continue
		case !isPart:
			after, ok := strings.CutPrefix(rest, piece)
			if !ok && (isWhole || !strings.HasPrefix(piece, rest)) {
				return nil, false
			}
			rest, ended = after, !ok
			continue
		}
		end := strings.IndexAny(rest, "/:")
		if end < 0 || rules.TakesRest(piece) {
			end = len(rest)
			ended = !isWhole
		}
		if end == 0 && !ended {
			return nil, false
		}
		parts = append(parts, namePart{name: name, text: rest[:end], isWhole: !ended})
		rest = rest[end:]
	}
	return parts, ended || rest == ""
}

// allTemplates gives every command that a rule can show.
func allTemplates(rule rules.Rule) []*rules.CommandTemplate {
	var all []*rules.CommandTemplate
	for _, o := range rule.Outcomes {
		for _, step := range o.UndoSteps {
			all = append(all, step.Command)
		}
		for _, check := range o.Checks {
			all = append(all, check.Command)
		}
		for _, note := range o.Notes {
			all = append(all, note.Command)
		}
	}
	return slices.DeleteFunc(all, func(t *rules.CommandTemplate) bool { return t == nil })
}

func isOfAWS(command string) bool {
	return strings.HasPrefix(command, "aws ")
}

// namesContent is true for a value in whose place the AWS CLI puts the content of
// a file or a page. A command with it that is pasted would send a local file.
func namesContent(value string) bool {
	start := strings.ToLower(value[:min(len(value), len("https://"))])
	return slices.ContainsFunc([]string{"file://", "fileb://", "http://", "https://"}, func(prefix string) bool {
		return strings.HasPrefix(start, prefix)
	})
}
