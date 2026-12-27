package engine

import (
	"slices"

	"github.com/kanywst/takebacks/internal/rules"
)

// The functions here compare by what is said, and not by where it stands in
// memory. A field that is forgotten fails a test.

func samePointer[T any](a, b *T, same func(a, b T) bool) bool {
	if a == nil || b == nil {
		return a == b
	}
	return same(*a, *b)
}

func sameValue[T comparable](a, b T) bool { return a == b }

func sameCommand(a, b rules.CommandTemplate) bool {
	return a.Text == b.Text && slices.Equal(a.Placeholders, b.Placeholders) && a.IsReadOnly == b.IsReadOnly &&
		a.CommandEvidence == b.CommandEvidence && samePointer(a.OutputEvidence, b.OutputEvidence, sameValue)
}

func sameStep(a, b rules.UndoStep) bool {
	return samePointer(a.Command, b.Command, sameCommand) && a.Sentence == b.Sentence &&
		a.SourceHeading == b.SourceHeading && samePointer(a.Evidence, b.Evidence, sameValue)
}

func sameRow(a, b row) bool {
	return a.text == b.text && samePointer(a.command, b.command, sameCommand) &&
		a.moment == b.moment && a.showsOnlyNow == b.showsOnlyNow
}

func sameRows(a, b rows) bool {
	return slices.Equal(a.losses, b.losses) && slices.EqualFunc(a.checks, b.checks, sameRow) &&
		slices.EqualFunc(a.steps, b.steps, sameRow) && slices.EqualFunc(a.notes, b.notes, sameRow) &&
		samePointer(a.tried, b.tried, sameValue) && slices.Equal(a.sources, b.sources) && slices.Equal(a.pages, b.pages)
}

func sameLimit(a, b Limit) bool {
	return a.Period == b.Period && a.AtLeast == b.AtLeast && a.MayStartLater == b.MayStartLater &&
		samePointer(a.End, b.End, sameValue) && samePointer(a.LatestEnd, b.LatestEnd, sameValue) &&
		samePointer(a.Left, b.Left, sameValue)
}

// sameSoFar compares what a result has before its rows are filled.
func sameSoFar(a, b ThingResult) bool {
	return a.Verdict == b.Verdict && a.Reason == b.Reason && a.Part == b.Part && a.BeforePart == b.BeforePart &&
		a.Condition == b.Condition && samePointer(a.Limit, b.Limit, sameLimit) && slices.Equal(a.Unknown, b.Unknown)
}
