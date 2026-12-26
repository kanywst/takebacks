// Package engine answers whether one command can be undone. It never promises
// more than the quotes of a rule support, and what it cannot decide is DON'T KNOW.
package engine

import (
	"time"

	"github.com/kanywst/takebacks/internal/rules"
)

// Question is one command and the moment that the answer is for.
type Question struct {
	CommandText string
	RanAt       *time.Time // nil: --ran was not given
	Now         time.Time
	Zone        *time.Location
}

// Answer is what is known about the command.
type Answer struct {
	RuleName string // empty: no rule
	RanGiven bool
	Results  []ThingResult // at least one, worst first
}

// Verdict is one of the five answers.
type Verdict int

// The values of Verdict. A forgotten one is DontKnow.
const (
	DontKnow Verdict = iota
	No
	If
	Until
	Yes
)

// Reason says why a verdict was given.
type Reason string

// The reasons that come from an outcome of a rule.
const (
	NoFixedEnd           Reason = "no-fixed-end"
	TimeLimit            Reason = "time-limit"
	DependsOnSetup       Reason = "depends-on-setup"
	DependsOnSomeoneElse Reason = "depends-on-someone-else"
	CanEndEarly          Reason = "can-end-early"
	PartIsLost           Reason = "part-is-lost"
	Documented           Reason = "documented"
	NotMentioned         Reason = "not-mentioned"
	OnlyAChance          Reason = "only-a-chance"
	TimeOver             Reason = "time-over"
	CaseNotCovered       Reason = "case-not-covered"
)

// The reasons of a DON'T KNOW that come from the words. The reasons of a text
// that is not one plain command are the values of shell.UnreadableKind.
const (
	NoRule            Reason = "no-rule"
	UnknownOption     Reason = "unknown-option"
	UnexpectedWord    Reason = "unexpected-word"
	PlaceOption       Reason = "place-option"
	RepeatedOption    Reason = "repeated-option"
	Incomplete        Reason = "incomplete"
	ValueNotAccepted  Reason = "value-not-accepted"
	CommandInVariable Reason = "command-in-variable"
	AssignmentBefore  Reason = "assignment-before"
	OtherProgram      Reason = "other-program"
	SudoOtherAccount  Reason = "sudo-other-account"
	SudoOption        Reason = "sudo-option"
	SudoTwice         Reason = "sudo-twice"
	NotYet            Reason = "not-yet"
)

// Fact is the name of something that is not known.
type Fact string

// The facts that can be unknown.
const (
	FactCondition   Fact = "condition"
	FactPeriod      Fact = "period_seconds"
	FactAtLeast     Fact = "at_least"
	FactUntil       Fact = "until"
	FactUntilLatest Fact = "until_latest"
	FactSecondsLeft Fact = "seconds_left"
	FactCheck       Fact = "check"
	FactUndo        Fact = "undo"
	FactLost        Fact = "lost"
)

// ThingResult is the answer for the things that the command names.
type ThingResult struct {
	Things  []string // as typed. Empty: nothing to name
	Verdict Verdict
	Reason  Reason
	// Part is the piece of the command that led to a DON'T KNOW, as typed. It is
	// empty when something is missing.
	Part string
	// BeforePart is what the first line needs besides Part: the command up to an
	// unexpected word, the option that does not accept a value, or the option or
	// the kind of thing that is missing.
	BeforePart    string
	Condition     string // only for If
	Limit         *Limit
	Checks        []Shown
	UndoSteps     []Shown
	Losses        []string
	Notes         []Shown
	Tried         *rules.Tried
	Sources       []Source
	PagesRead     []rules.PageRead
	CommandQuotes []CommandQuote
	Unknown       []Fact
}

// Limit is how long an undo is possible. End and Left are there only when it is
// known when the command ran.
type Limit struct {
	Period time.Duration
	End    *time.Time
	Left   *time.Duration // zero or less: the time since the end
}

// Shown is a line with a finished command, ready to print.
type Shown struct {
	Text         string
	Command      string
	Moment       rules.Moment // checks only
	ShowsOnlyNow bool         // checks only
}

// Source is a quote under the claim that it supports.
type Source struct {
	Claim    string
	Evidence rules.Evidence
}

// CommandQuote is the quote for a command that is shown, or for its output.
type CommandQuote struct {
	Command   string
	ForOutput bool
	Evidence  rules.Evidence
}
