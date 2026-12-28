// Package rules holds what the documentation of the vendors says about each
// command, with the quote for every statement. A rule is data only.
package rules

import (
	"fmt"
	"time"
)

// The first value of every named type means "not set". Problems reports it, so
// that a forgotten field cannot turn into a claim.

// YesNo is an answer that has to be given.
type YesNo int

// The values of YesNo.
const (
	yesNoNotSet YesNo = iota
	Yes
	No
)

// WorseOption says whether an option of the command could make the answer worse.
type WorseOption int

// The values of WorseOption.
const (
	worseOptionNotSet WorseOption = iota
	None
	Exists
	NotKnown
	ShorterPeriod // the option that sets the period is the only one
)

// TakenFrom says where the names of the things stand.
type TakenFrom int

// The values of TakenFrom.
const (
	takenFromNotSet TakenFrom = iota
	Words
	TakenFromOptionValue
	Nowhere
)

// Position says where an option may stand.
type Position int

// The values of Position.
const (
	positionNotSet Position = iota
	AfterCommand
	BeforeSubcommand // directly after the tool
	Anywhere         // directly after the tool, or after the whole command name
)

// Effect says what an option does to the answer.
type Effect int

// The values of Effect.
const (
	effectNotSet Effect = iota
	Nothing
	ChoosesOutcome
	SetsPeriod
	NamesThing
)

// WayBack says what the documentation supports.
type WayBack int

// The values of WayBack.
const (
	wayBackNotSet WayBack = iota
	Full
	OnlyIf
	Documented
	NotMentioned
	OnlyAChance
	NotCertain
)

// TestKind says what a Test looks at.
type TestKind int

// The values of TestKind.
const (
	testKindNotSet TestKind = iota
	OptionPresent
	OptionValueIs
	ThingStartsWith
	ThingNamed
)

// ClaimKind says what a Claim is about.
type ClaimKind int

// The values of ClaimKind.
const (
	claimKindNotSet ClaimKind = iota
	WayBackClaim
	PeriodClaim
	SetupCondition
	SomeoneElseCondition
	EarlyEndCondition
	Loss
)

// ClaimWhen says when a Claim applies.
type ClaimWhen int

// The values of ClaimWhen.
const (
	claimWhenNotSet ClaimWhen = iota
	Always
	UntilOver
	WhenOver
	IfConditionFails
)

// Moment says whether a Check is for before or after the command ran.
type Moment int

// The values of Moment.
const (
	momentNotSet Moment = iota
	BeforeRun
	AfterRun
)

// NoteWhen says when a Note is shown.
type NoteWhen int

// The values of NoteWhen.
const (
	noteWhenNotSet NoteWhen = iota
	NoteAlways
	WhenRanMissing
	NoteUntilOver
	NoteWhenOver
	BeforeUsualEnd // only with --ran, as the next one
	AfterUsualEnd
)

// FilledFrom says where the text for a Placeholder comes from.
type FilledFrom int

// The values of FilledFrom.
const (
	filledFromNotSet FilledFrom = iota
	ThingPart
	FilledFromOptionValue
	Person
	FirstWord // only in a rule that has ThingSource.FirstWord
)

// TriedState says whether the undo was tried for real.
type TriedState int

// The values of TriedState.
const (
	triedNotSet TriedState = iota
	TriedYes
	TriedNo
	NotOnARealAccount
)

// WholeThing is the source of a placeholder that takes the thing as it was typed.
const WholeThing = "*"

// Rule is what the documentation says about one command.
type Rule struct {
	CommandName        string // "aws s3 rm"
	VendorTool         string // "aws", the first word of CommandName
	VendorName         string // "AWS", as a person writes it
	ActsOnline         YesNo
	Options            []Option
	Things             ThingSource
	SupportsDoubleDash YesNo // No also when it is not known
	JoinsShortOptions  YesNo
	WorseOption        WorseOption
	Outcomes           []Outcome // the first one whose tests hold applies
}

// ThingSource says where the names of the things stand and what they look like.
type ThingSource struct {
	Kind       string // "volume", used in messages
	TakenFrom  TakenFrom
	OptionName string
	Min, Max   int // Max 0: no upper end
	// Patterns are tried in order. <x> fits one or more characters other than
	// / and :, and <x...> stands only at the end and takes the rest.
	Patterns []string
	// SignsNotCovered are signs with a meaning of their own to the tool, such as *.
	// The rule does not cover a name with one of them. A variable can hide such a
	// sign, so the answer has to be true for these names too. Only the undo steps
	// may not fit them.
	SignsNotCovered string
	// FirstWord is set when the first word is no thing, but says where, as the
	// remote of a git push. It is the name of the placeholder for it: "<remote>".
	FirstWord string
}

// Option is an option that the rule knows.
type Option struct {
	Name         string // the spelling that is used in commands
	Spellings    []string
	Position     Position
	TakesValue   YesNo
	Allowed      Allowed
	DefaultValue string
	Effect       Effect
	SelectsPlace YesNo
	CarriedOver  YesNo // needed when SelectsPlace is Yes
	// ValueName is the placeholder for a value that cannot be copied, without its
	// signs. When it is empty, the name without its dashes is taken.
	ValueName string
}

// Allowed holds the values that the vendor accepts: words, or whole numbers from
// Min to Max. When it is empty, every value is accepted.
type Allowed struct {
	Words    []string
	Min, Max int
	Unit     time.Duration // 24 * time.Hour for days
}

// Outcome is what is true in one case.
type Outcome struct {
	CaseName    string
	AppliesWhen []Test // all have to hold, and an empty list always holds
	WayBack     WayBack
	Claims      []Claim
	Period      *Period
	UsualPeriod time.Duration // never a limit, only for notes
	UndoSteps   []UndoStep
	Checks      []Check
	Notes       []Note
	Tried       Tried
	PagesRead   []PageRead
}

// Test looks at one fact of the command.
type Test struct {
	Kind   TestKind
	Option string
	Value  string
	Not    bool
}

// Claim is a statement with its quotes.
type Claim struct {
	Kind ClaimKind
	// Wording is for the first line or the row of losses. In a loss, <name>
	// stands for the thing, and <names> in WordingForSeveral for all of them.
	Wording            string
	WordingForSeveral  string
	WordingWithoutName string
	SourceHeading      string
	AppliesWhen        ClaimWhen
	Evidence           []Evidence
}

// Period is how long an undo is possible. Exactly one of Fixed, OptionName and
// Shortest is set.
type Period struct {
	Fixed         time.Duration
	OptionName    string
	Shortest      time.Duration
	Longest       time.Duration // only with Shortest. Zero: none is documented
	MayStartLater bool          // it can start after the command ran
	MayEndLater   time.Duration // the vendor can take this much longer than Fixed or the option says
}

// UndoStep is a command, or a step by hand, which needs the other three fields.
type UndoStep struct {
	Command       *CommandTemplate
	Sentence      string
	SourceHeading string
	Evidence      *Evidence
}

// Check is a question whose answer settles a condition.
type Check struct {
	Text           string           // empty when there is no command
	Command        *CommandTemplate // nil: nothing can show it
	Moment         Moment
	ShowsOnlyToday bool
}

// Note is something else that a person should know.
type Note struct {
	Text      string
	Command   *CommandTemplate
	ShownWhen NoteWhen
}

// CommandTemplate is a command with places that are filled in later.
type CommandTemplate struct {
	Text            string
	Placeholders    []Placeholder
	IsReadOnly      YesNo
	CommandEvidence Evidence
	OutputEvidence  *Evidence // needed for checks and notes
}

// Placeholder is a place in a command.
type Placeholder struct {
	Name       string // "<bucket>"
	FilledFrom FilledFrom
	Source     string // the part of the pattern, the option, or WholeThing
}

// Evidence is a quote, where it stands, and when it was last seen there.
type Evidence struct {
	Quote, Page string
	CheckedOn   Date
}

// PageRead is a page that was read and mentions no way back.
type PageRead struct {
	Page   string
	ReadOn Date
}

// Tried says whether the undo was tried for real.
type Tried struct {
	State TriedState
	On    Date
	With  string // "git 2.52.0"
}

// Date is a day without a time zone.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// String gives the date in the form 2026-12-27.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, int(d.Month), d.Day)
}
