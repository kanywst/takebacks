# Contract Summary

What other people and other units may rely on. Built on `unit-of-work.md`, `unit-of-work-dependency.md`, `components.md`, `requirements.md` and `interaction-spec.md`. Q1 to Q6 are the answers in `contract-design-questions.md`.

There are two kinds. C1 and C2 are public: scripts and agents outside the project use them, so a change can break someone we do not know. C3 to C7 are between our own units and may change in one pull request, as long as all users are changed with them.

## Contracts

| # | Provider Unit | Consumer | Mechanism | Owner |
| --- | --- | --- | --- | --- |
| C1 | `u1-first-answers`; `u3-exact-answers` adds `--json`, `u6-more-rules` adds the list | External: people, scripts, agents | Command line, standard streams, exit codes | U1 |
| C2 | `u3-exact-answers` | External: scripts, agents. `u5-release` shows it in the README | One JSON object on standard output | U3 |
| C3 | `u1-first-answers`, completed by `u3-exact-answers` | `u3-exact-answers`, `u4-release-rules`, `u5-release`, `u6-more-rules` | Go types and functions in one program | U1, from U3 on U3 |
| C4 | `u1-first-answers`, completed by `u3-exact-answers` | The text output in U1, the JSON output in U3 | Go types and one function call | U1, from U3 on U3 |
| C5 | `u1-first-answers` | `u2-quote-check` | Go function that returns a list | U1 |
| C6 | `u2-quote-check` | `u5-release`, the maintainer | GitHub Actions workflow that another workflow can call, and an exit code | U2 |
| C7 | `u1-first-answers` | `u5-release` | Place of the program in the module, and its version | U1 |

Every edge of the dependency graph has a contract:

| Edge | Contract |
| --- | --- |
| U2 needs U1 | C5 |
| U3 needs U1 | C3, C4 |
| U4 needs U3 | C3 |
| U5 needs U2 | C6 |
| U5 needs U3 | C1, C2 |
| U5 needs U4 | C3: the list of rules shows whether there are at least 25 and all eleven tools |
| U6 needs U4 | C3: the list of rules shows which commands are still missing |

U5 also uses C7. That needs no edge of its own, because U3 already needs U1.

## C1 Command Line

```yaml
program: takebacks
usage:
  - "takebacks 'COMMAND' [--ran TIME] [--json]"
  - "echo 'COMMAND' | takebacks [--ran TIME] [--json]"
  - "takebacks --help"
  - "takebacks --version"
input:
  command: one argument, or standard input when there is no argument and it is not a terminal
  max_bytes: 65536
options:
  --ran:
    value: "30m, 2h, 8d, 1d12h, or 2026-12-26T03:10 with an optional offset or Z"
    since: u1-first-answers
  --json:
    value: none
    since: u3-exact-answers
  --help: {value: none, only_alone: true, since: u1-first-answers}
  --version: {value: none, only_alone: true, since: u1-first-answers}
environment:
  NO_COLOR: no colour when set and not empty
  TERM: no colour when it is "dumb"
  TZ: local time, as the system defines it
exit_codes:
  0: YES or UNTIL. Everything comes back
  1: internal failure. Not an answer about the command
  2: wrong usage
  3: IF
  4: NO
  5: DON'T KNOW
streams:
  answer: standard output, nothing on standard error
  help_and_version: standard output
  wrong_usage_and_internal_failure: standard error, nothing on standard output, also with --json
never:
  - runs the command or any other program
  - opens a network connection
  - reads credentials
  - writes a file
```

**What is promised.** The options, the exit codes, the streams and the list under `never`. The text output is written for people and its wording may change in any version. A script uses the exit code or C2.

**When things go wrong.** Exit codes 1 and 2 carry no answer, so a script must treat every code other than 0 as "stop". There is nothing to retry: the same input gives the same result.

## C2 JSON Output

The schema below is written as YAML and follows JSON Schema 2020-12. U3 puts it into the repository as a file, and a test checks the output of every rule against it.

```yaml
$schema: https://json-schema.org/draft/2020-12/schema
title: takebacks answer, format 1
type: object
required: [format, answer, reason, part, first_line, results, report, notice]
properties:
  format: {const: 1}
  answer: {$ref: "#/$defs/answer"}
  reason: {type: string}
  part: {type: [string, "null"]}
  first_line: {type: string}
  results:
    type: array
    minItems: 1
    items: {$ref: "#/$defs/result"}
  report: {type: [string, "null"]}
  notice: {type: [string, "null"]}
$defs:
  answer: {enum: ["YES", "UNTIL", "IF", "NO", "DON'T KNOW"]}
  date: {type: string, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}$"}
  result:
    type: object
    required: [things, answer, reason, part, condition, period_seconds, at_least, until, until_latest, seconds_left, check, undo, lost, note, tried, tried_on, tried_with, sources, pages_read, command_quotes, unknown]
    properties:
      things: {type: array, items: {type: string}}
      answer: {$ref: "#/$defs/answer"}
      reason: {type: string}
      part: {type: [string, "null"]}
      condition: {type: [string, "null"]}
      period_seconds: {type: [integer, "null"], minimum: 1}
      at_least: {type: [boolean, "null"]}
      until: {type: [string, "null"], format: date-time}
      until_latest: {type: [string, "null"], format: date-time}
      seconds_left: {type: [integer, "null"], minimum: 0}
      check:
        type: [object, "null"]
        required: [before, after]
        properties:
          before: {$ref: "#/$defs/checks"}
          after: {$ref: "#/$defs/checks"}
      undo: {type: [array, "null"], minItems: 1, items: {$ref: "#/$defs/step"}}
      lost: {type: [array, "null"], minItems: 1, items: {type: string}}
      note: {type: [array, "null"], minItems: 1, items: {$ref: "#/$defs/note"}}
      tried: {enum: ["yes", "no", "not-on-a-real-account", null]}
      tried_on: {oneOf: [{$ref: "#/$defs/date"}, {type: "null"}]}
      tried_with: {type: [string, "null"]}
      sources:
        type: [array, "null"]
        minItems: 1
        items:
          type: object
          required: [claim, quote, page, checked]
          properties:
            claim: {type: string}
            quote: {type: string}
            page: {type: string, format: uri}
            checked: {$ref: "#/$defs/date"}
      pages_read:
        type: [array, "null"]
        minItems: 1
        items:
          type: object
          required: [page, read]
          properties:
            page: {type: string, format: uri}
            read: {$ref: "#/$defs/date"}
      command_quotes:
        type: [array, "null"]
        minItems: 1
        items:
          type: object
          required: [command, supports, quote, page, checked]
          properties:
            command: {type: string}
            supports: {enum: [command, output]}
            quote: {type: string}
            page: {type: string, format: uri}
            checked: {$ref: "#/$defs/date"}
      unknown: {type: array, uniqueItems: true, items: {type: string}}
  checks:
    type: [array, "null"]
    minItems: 1
    items:
      type: object
      required: [text, command, shows_only_now]
      properties:
        text: {type: string}
        command: {type: [string, "null"]}
        shows_only_now: {type: boolean}
  step:
    type: object
    required: [text, command]
    properties:
      text: {type: [string, "null"]}
      command: {type: [string, "null"]}
  note:
    type: object
    required: [text, command]
    properties:
      text: {type: string}
      command: {type: [string, "null"]}
```

### The Overall Answer and the Results

- `results` always has at least one entry (Q2). Things for which every fact is the same share one entry, with all their names in `things`. `things` is empty when the command names nothing or cannot be read.
- The entries are in the order that `components.md` sets, worst first. `answer`, `reason` and `part` at the top are those of the first entry, and the exit code belongs to them.
- `first_line` is the first line of the text, unbroken. It ends with the name in brackets only when the entries would have different first lines, as in mockup 4e. Entries that differ only in a later row, such as a loss, get no name there.
- `report` and `notice` are about the whole output, so they stand at the top only.

### Fields That Need a Word

| Field | Rule |
| --- | --- |
| `part` | The piece of the command that led to a `DON'T KNOW`, as it was typed and not cut. `null` for every other answer, and when the cause is not in the command |
| `condition` | Only for `IF`: the condition in the first line, without `IF` and without the limit |
| `undo` | Steps in order. A command has `text` `null`. A step by hand has `command` `null` and its quote in `sources`. After `may-be-over`, the steps are worth trying now |
| `check` | Only for `IF`. With `--ran`, `before` is `null`. A check that nothing can answer has `command` `null`. `shows_only_now` is true when it shows today's setting and not the one at the time of the command |
| `tried` | `null` when no undo is shown. `not-on-a-real-account` is for cloud commands. `tried_on` and `tried_with` are set only for `yes` |
| `pages_read` | Only for `reason` `not-mentioned` |
| `note` | Also holds the safety lines of a `DON'T KNOW`, so that the JSON has every fact of the text (FR6.2) |

### Values of `reason`

| Answer | Values |
| --- | --- |
| `YES` | `no-fixed-end` |
| `UNTIL` | `time-limit` |
| `IF` | `depends-on-setup`, `depends-on-someone-else`, `can-end-early`, `part-is-lost`. It is the one that the first line names |
| `NO` | `documented`, `not-mentioned`, `only-a-chance`, `time-over` |
| `DON'T KNOW` | The values in the next table |

| `reason` for `DON'T KNOW` | When | `part`, for example | `report` |
| --- | --- | --- | --- |
| `no-rule` | No rule for this command | `foo destroy` | Link |
| `unknown-option` | An option that the rule does not list, also a shortened one | `--fast` | Link |
| `unexpected-word` | A word or a thing too many | `now` | Link |
| `place-option` | An option that selects the place and cannot be carried over | `--endpoint-url` | Link |
| `case-not-covered` | The rule knows the command, but its quotes do not settle this case | `mrk-1234` | Link |
| `variable-decides` | The answer depends on a variable, and no answer is true for every value it may have | `$MODE` | `null` |
| `repeated-option` | An option given twice | `--key-id` | `null` |
| `incomplete` | An option without its value, or a thing or option that the command needs is missing | `--key-id` | `null` |
| `value-not-accepted` | A value that the vendor does not accept, or a thing that does not fit its pattern | `5` | `null` |
| `unquoted-variable` | A variable without quotes that could add options | `$KEY` | `null` |
| `list-variable` | A list such as `"$@"` that could add options | `"$@"` | `null` |
| `wildcard` | A wildcard that could add options | `pg*` | `null` |
| `braces` | Braces that could add words | `{a,b}` | `null` |
| `variable-as-option` | A quoted variable on its own that could be an option | `"$NAME"` | `null` |
| `command-in-variable` | The command itself is in a variable | `$CMD` | `null` |
| `several-commands` | `&&`, `\|\|`, `;` or a line break | `&&` | `null` |
| `pipe` | A pipe | `\|` | `null` |
| `redirect` | A redirect | `>` | `null` |
| `loop` | A loop | `for` | `null` |
| `background-job` | A single `&` | `&` | `null` |
| `command-substitution` | A command inside the command | `$( )` | `null` |
| `assignment-before` | A variable is set in front of the command | `AWS_PROFILE` | `null` |
| `unclosed-quote` | A quote is not closed | `'` | `null` |
| `other-shell-syntax` | Any other shell syntax that is not one plain command | `if` | `null` |
| `other-program` | A path in front of the command | `/tmp/rm` | `null` |
| `sudo-other-account` | `sudo` before a command that acts online | `sudo` | `null` |
| `sudo-option` | `sudo` with an option of its own | `-u` | `null` |
| `sudo-twice` | `sudo` more than once | `sudo` | `null` |
| `may-be-over` | The shortest period is over, and the longest is not or is not documented | `$DAYS`, or `null` | `null` |

When more than one applies, the first one in the order in which the command is read is given. Functional Design of U1 fixes that order. Shell syntax comes before everything that needs a rule.

### Known, Unknown and Not Applicable

Every field is always there. A field that applies but whose value is not known is `null` and named in `unknown`. A field that is `null` and not named there does not apply. This table is complete:

| Case | `period_seconds` | `at_least` | `until` | `until_latest` | `seconds_left` | `unknown` |
| --- | --- | --- | --- | --- | --- | --- |
| A limit, without `--ran` | Value | Value | `null` | `null` | `null` | `until`, `seconds_left` |
| A limit, with `--ran` | Value | Value | Value | `null` | Value | Empty |
| `time-over` | Value | `false` | Value, in the past | `null` | 0 | Empty |
| `may-be-over`, longest period documented | The shortest | `true` | End of the shortest, in the past | Value | `null` | `seconds_left` |
| `may-be-over`, no longest period | The shortest | `true` | End of the shortest, in the past | `null` | `null` | `until_latest`, `seconds_left` |
| `YES`, `NO` without a limit, `IF` without a limit | `null` | `null` | `null` | `null` | `null` | Empty |
| Every other `DON'T KNOW` | `null` | `null` | `null` | `null` | `null` | `condition`, `period_seconds`, `at_least`, `until`, `until_latest`, `seconds_left`, `check`, `undo`, `lost` |

- "A limit" is `UNTIL`, or `IF` with a time.
- When the period is in a variable and even the longest one is over, `period_seconds` and `until` belong to the longest one.
- For every other `DON'T KNOW`, nothing from a rule is shown. So `tried`, `sources`, `pages_read` and `command_quotes` do not apply.

### Form

UTF-8, indented by 2 spaces, one line break at the end, no colour, fields in the order of the schema (NFR6). `<`, `>` and `&` are written as they are. Control characters are escaped as JSON requires, and so are DEL and U+0080 to U+009F, which JSON would allow (FR5.12). Bytes that are not valid UTF-8 become U+FFFD.

### Example: Two Things, Two Answers

`demo delete` is a test rule. The call is `takebacks 'demo delete never/a month/b' --json`, with exit code 4.

```json
{
  "format": 1,
  "answer": "NO",
  "reason": "documented",
  "part": null,
  "first_line": "NO the documentation says it cannot be undone (never/a)",
  "results": [
    {
      "things": ["never/a"],
      "answer": "NO",
      "reason": "documented",
      "part": null,
      "condition": null,
      "period_seconds": null,
      "at_least": null,
      "until": null,
      "until_latest": null,
      "seconds_left": null,
      "check": null,
      "undo": null,
      "lost": ["the thing never/a"],
      "note": null,
      "tried": null,
      "tried_on": null,
      "tried_with": null,
      "sources": [
        {
          "claim": "it cannot be undone",
          "quote": "Things of the kind never cannot be recovered.",
          "page": "https://example.com/demo/delete",
          "checked": "2026-12-26"
        }
      ],
      "pages_read": null,
      "command_quotes": null,
      "unknown": []
    },
    {
      "things": ["month/b"],
      "answer": "UNTIL",
      "reason": "time-limit",
      "part": null,
      "condition": null,
      "period_seconds": 2592000,
      "at_least": false,
      "until": null,
      "until_latest": null,
      "seconds_left": null,
      "check": null,
      "undo": [
        {"text": null, "command": "demo restore month/b"}
      ],
      "lost": null,
      "note": null,
      "tried": "no",
      "tried_on": null,
      "tried_with": null,
      "sources": [
        {
          "claim": "it can be undone",
          "quote": "Things of the kind month can be restored for 30 days.",
          "page": "https://example.com/demo/delete",
          "checked": "2026-12-26"
        }
      ],
      "pages_read": null,
      "command_quotes": [
        {
          "command": "demo restore month/b",
          "supports": "command",
          "quote": "demo restore <thing>",
          "page": "https://example.com/demo/restore",
          "checked": "2026-12-26"
        }
      ],
      "unknown": ["until", "seconds_left"]
    }
  ],
  "report": null,
  "notice": "Information from vendor documentation, not a guarantee."
}
```

### Example: Not One Plain Command

The call is `takebacks 'aws s3 rm s3://my-bucket/a && echo done' --json`, with exit code 5.

```json
{
  "format": 1,
  "answer": "DON'T KNOW",
  "reason": "several-commands",
  "part": "&&",
  "first_line": "DON'T KNOW it has more than one command (&&)",
  "results": [
    {
      "things": [],
      "answer": "DON'T KNOW",
      "reason": "several-commands",
      "part": "&&",
      "condition": null,
      "period_seconds": null,
      "at_least": null,
      "until": null,
      "until_latest": null,
      "seconds_left": null,
      "check": null,
      "undo": null,
      "lost": null,
      "note": [
        {
          "text": "This does not mean it is safe. Check the documentation before you run it.",
          "command": null
        }
      ],
      "tried": null,
      "tried_on": null,
      "tried_with": null,
      "sources": null,
      "pages_read": null,
      "command_quotes": null,
      "unknown": ["condition", "period_seconds", "at_least", "until", "until_latest", "seconds_left", "check", "undo", "lost"]
    }
  ],
  "report": null,
  "notice": null
}
```

## C3 Rule Form

The names below are fixed for U4 and U6. Names inside a unit are free. "U3" marks what U1 may leave out.

```go
package rules // internal/rules

// Catalogue is a value that is handed over. Tests build their own.
type Catalogue struct{ /* unexported */ }

func New(rs ...Rule) Catalogue
func Shipped() Catalogue

func (c Catalogue) All() []Rule                // by command name, A to Z
func (c Catalogue) ForTool(tool string) []Rule // such as "aws"
func (c Catalogue) Problems() []error          // empty when every rule is complete
func (c Catalogue) Quotes() []QuoteUse         // C5
func (c Catalogue) PagesRead() []PageUse       // C5

type Rule struct {
    CommandName        string // "aws s3 rm"
    VendorTool         string // "aws"
    ActsOnline         YesNo
    Options            []Option
    Things             ThingSource
    SupportsDoubleDash YesNo
    JoinsShortOptions  YesNo
    WorseOption        WorseOption // None, Exists, NotKnown
    Outcomes           []Outcome   // the first one whose tests hold applies
}

type ThingSource struct {
    Kind       string    // "bucket"
    TakenFrom  TakenFrom // Words, OptionValue, Nowhere
    OptionName string
    Min, Max   int    // Max 0: no upper end
    Pattern    string // "s3://<bucket>/<key>"
}

type Option struct {
    Name         string
    Spellings    []string
    Position     Position // AfterCommand, BeforeSubcommand (U3), Anywhere (U3)
    TakesValue   YesNo
    Allowed      Allowed
    DefaultValue string
    Effect       Effect // Nothing, ChoosesOutcome, SetsPeriod, NamesThing
    SelectsPlace YesNo
    CarriedOver  YesNo // needed when SelectsPlace is yes
}

type Allowed struct {
    Words    []string
    Min, Max int
    Unit     time.Duration // 24 * time.Hour for days
}

type Outcome struct {
    CaseName    string
    AppliesWhen []Test // all have to hold
    WayBack     WayBack // Full, OnlyIf, Documented, NotMentioned, OnlyAChance, NotCertain
    Claims      []Claim
    Period      *Period
    UsualPeriod *Period // U3
    UndoSteps   []UndoStep
    Checks      []Check
    Notes       []Note
    Tried       Tried
    PagesRead   []PageRead
}

type Test struct {
    Kind   TestKind // OptionPresent, OptionValue, ThingStartsWith
    Option string
    Value  string
    Not    bool
}

type Claim struct {
    Kind               ClaimKind // WayBackClaim, PeriodClaim, SetupCondition, SomeoneElseCondition, EarlyEndCondition, Loss
    Wording            string
    WordingForSeveral  string
    WordingWithoutName string
    SourceHeading      string
    AppliesWhen        ClaimWhen // Always, UntilOver, WhenOver, IfConditionFails
    Evidence           []Evidence
}

type Period struct {
    Fixed             time.Duration
    OptionName        string
    Shortest, Longest time.Duration // U3. Longest 0: not documented
    MayStartLater     bool
}

type UndoStep struct {
    Command *CommandTemplate // nil: a step by hand, which needs the other three
    Sentence      string
    SourceHeading string // "how to restore it on the settings page"
    Evidence      *Evidence
}

type Check struct {
    Text           string
    Command        *CommandTemplate // nil: nothing can show it
    Moment         Moment           // BeforeRun, AfterRun
    ShowsOnlyToday bool
}

type Note struct {
    Text      string
    Command   *CommandTemplate
    ShownWhen NoteWhen // Always, WhenRanMissing, UntilOver, WhenOver, BeforeUsualEnd (U3), AfterUsualEnd (U3)
}

type CommandTemplate struct {
    Text            string // "aws kms enable-key --key-id <key-id>"
    Placeholders    []Placeholder
    IsReadOnly      YesNo
    CommandEvidence Evidence
    OutputEvidence  *Evidence // needed for checks and notes
}

type Placeholder struct {
    Name       string     // "<key-id>"
    FilledFrom FilledFrom // ThingPart, OptionValue, Person
    Source     string     // the part of the pattern, or the option
}

type Evidence struct {
    Quote, Page string
    CheckedOn   Date
}

type PageRead struct {
    Page   string
    ReadOn Date
}

type Tried struct {
    State TriedState // Yes, No, NotOnARealAccount
    On    Date
    With  string // "git 2.52.0"
}
```

**Rules of use:**

- The first value of every named type, `YesNo` included, means "not set". `Problems` reports it, so a forgotten field cannot turn into a claim.
- `Problems` is called in the tests, and one problem fails them. Nothing that has a problem can be merged.
- A rule holds data only. A function in a rule is not possible, because no field takes one.
- An option that selects the place is copied into every command shown when `CarriedOver` is yes. When it is no, the answer is `DON'T KNOW` with `place-option`.
- `UntilOver` means: shown unless the answer is `time-over`. The KMS note about finishing both steps and the quote about enabling the key are of this kind, so neither appears once the time is over.
- When no outcome applies, or the one that applies has `NotCertain`, the answer is `DON'T KNOW` with `case-not-covered`. With `NotCertain` a rule can name a case that its quotes do not settle, such as a KMS key that may be a multi-Region one. Such an outcome needs no claims.
- `WhenRanMissing` closes design finding R-21. `ThingStartsWith` also has to see the part of a KMS ARN that names the key (R-24). For that, `Value` is compared with each named part of the `Pattern`, and the KMS rule may have more than one pattern. How that is written is settled in Functional Design of U1.

## C4 Question and Answer

```go
package engine // internal/engine

// Ask never fails. What it cannot decide is DON'T KNOW.
func Ask(q Question, c rules.Catalogue) Answer

type Question struct {
    CommandText string
    RanAt       *time.Time // nil: --ran was not given
    Now         time.Time
    Zone        *time.Location
}

type Answer struct {
    RuleName string // empty: no rule
    RanGiven bool
    Results  []ThingResult // at least one, worst first
}

type ThingResult struct {
    Things        []string // as typed. Empty: nothing to name
    Verdict       Verdict  // Yes, Until, If, No, DontKnow
    Reason        Reason   // the values of C2
    Part          string   // as typed
    BeforePart    string   // as typed: the command up to an unexpected word
    Condition     string
    Limit         *Limit
    Checks        []Shown
    UndoSteps     []Shown
    Losses        []string
    Notes         []Shown
    Tried         *rules.Tried
    Sources       []Source
    PagesRead     []rules.PageRead
    CommandQuotes []CommandQuote
    Unknown       []Fact // the names in "unknown" of C2
}

type Limit struct {
    Period    time.Duration
    AtLeast   bool
    End       *time.Time
    LatestEnd *time.Time
    Left      *time.Duration // to End. Below zero: the time since the end
}

// Shown is a line with a finished command, ready to print.
type Shown struct {
    Text         string
    Command      string
    Moment       rules.Moment // checks only
    ShowsOnlyNow bool         // checks only
}

type Source struct {
    Claim    string
    Evidence rules.Evidence
}

type CommandQuote struct {
    Command   string
    ForOutput bool
    Evidence  rules.Evidence
}
```

- `Shown`, `Source` and `CommandQuote` close design finding R-22. The output has nothing left to decide.
- The first value of `Verdict` is `DontKnow`, so a forgotten field never gives a better answer.
- The overall answer is `Results[0]`. `Answer` does not repeat it.
- `Limit.Left` below zero gives "(1 day ago)" in the first line for `time-over`. The JSON shows 0 there, and for `may-be-over` it follows the table in C2, not `Left`.
- Until U3 exists, the cases listed under Boundary for U1 in `unit-of-work.md` have the reason `not-yet`. It never appears in the JSON, because U3 brings the JSON and removes that reason in the same unit.
- `Part`, `BeforePart` and `Things` hold the input as typed. Only the output makes them safe to print. Commands in `Shown` hold plain names only.
- A panic inside `Ask` is an internal failure. CommandLine catches it and ends with exit code 1.

U1 fills every field that its five rules need. U3 fills the rest and changes no name.

## C5 List of Quotes

```go
package rules // internal/rules

type QuoteUse struct {
    Evidence
    CommandName string // the rule it belongs to
    Supports    string // the claim, or the command it shows
}

type PageUse struct {
    PageRead
    CommandName string
}
```

- `Quotes` returns every quote of every rule, with command quotes and the quotes of steps by hand. `PagesRead` returns every page behind "no way back is mentioned" (R-23).
- The same quote can come more than once, with another use each time. QuoteChecker fetches each page once.
- A test in U1 builds a rule that has a quote in every place of the form and expects all of them in the list. U3 extends that test when it adds a place.

## C6 Quote Check

```yaml
program: quotecheck            # cmd/quotecheck, never released
exit_codes:
  0: every quote was found and every page was read
  1: at least one quote is missing or one page was not read
  2: it could not run, or the list of quotes is empty
output: one line for each problem with the result, the rule, the quote and the page, then the totals
pages:
  tries: 3
  timeout_seconds: 30
workflow:
  file: .github/workflows/quote-check.yml
  triggers: [schedule, workflow_dispatch, workflow_call]
  schedule: once a week
  permissions: {contents: read}
  inputs:
    ref: optional, for workflow_dispatch and workflow_call. A commit, tag or branch
  checks_out: ref, or the commit of the run when ref is not given
  log: the full hash of the commit that was checked
  secrets: none
```

- The release workflow calls it as its first job, and every other job needs that job (Q6). A workflow called from the same repository with `./` comes from the same commit as its caller ([GitHub: reuse workflows](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows)), so without `ref` the check and the build look at the same commit. The release workflow does not set `ref`.
- When the draft is older than 24 hours at the time of publishing, the check runs again with the version tag as `ref`, and the draft is published only when it passes.
- A page that cannot be read counts as a failure and never as found. The three tries are the only retry. If a site is down for longer, the maintainer starts the release again.

## C7 Program and Version

```yaml
module: github.com/kanywst/takebacks
program: cmd/takebacks
install: go install github.com/kanywst/takebacks/cmd/takebacks@v0.1.0
version_output: "takebacks 0.1.0"      # the tag without v
version_of_a_build_without_a_tag: "takebacks devel"
needs_cgo: false
targets: [linux/amd64, linux/arm64, darwin/amd64, darwin/arm64]
```

Both ways to install show the same version, the same rules and the same dates next to the quotes, because all of them are part of the source at that tag (AC6.2.3).

## Contract Ownership Rules

- The owner in the first table keeps the contract right. A pull request that changes a contract changes this file, all its users and their tests together.
- **C1 and C2 are promises from the first release on.** Until then they may change freely.
- **What does not raise `format` (Q4):** a new field, and a new value of `reason`. So a program that reads the JSON ignores fields it does not know, and when it does not know a `reason`, it goes by `answer`.
- **What raises `format`:** a field that is removed, renamed, gets another type or another meaning, a new value of `answer`, and a value of `reason` that is removed or renamed. The release notes name it (FR6.5).
- Any other field with a fixed set of values (`tried`, `supports`) counts like `answer`: a new value raises `format`.
- A changed exit code, option or stream is a breaking change of C1. After `v1.0.0` it needs a new major version. Before that, the release notes name it.
- C3 to C7 are internal. All Go code sits under `internal/` or `cmd/`, so nobody outside can import it (Q1).

## Changes to Approved Documents

These replace what `mockups.md` and `interaction-spec.md` say about JSON. The text output stays as approved, apart from the last row.

| Before | Now | Why |
| --- | --- | --- |
| One flat object with `about` | A list `results`. `about` is gone, the names are in `things` | Q2, finding R-03 |
| `not-readable` | One value for each case, and `part` | Q3, finding R-01 |
| A new `reason` raises the version | It does not | Q4 |
| `undo` is a list of text | A list of `text` and `command` | Q5 |
| `tried` is `yes` or `no` | Also `not-on-a-real-account` | Q5, finding R-10 |
| `seconds_left` is 0 when the time may be over | `null`, and named in `unknown` | Q5, finding R-02 |
| `unknown` shown by two samples | One table for every case | Finding R-02 |
| `pages_read` has `page` and `checked` | `page` and `read` | The text says `read` |
| No field for "this shows the setting now" | `shows_only_now` | FR6.2 |
| `--help` on standard input stands among the cases without a link | It is `no-rule` like any other command without a rule, with the link in text and JSON | Finding R-01 asked which one it is |

## Alternatives Rejected

| Decision | Rejected | Why |
| --- | --- | --- |
| A list of results | A flat object with a list `others` | A script would need two ways to read the same facts, and could miss the second one |
| Exact reasons | One value and `part` | A program would have to guess the kind of problem from the text |
| Data in Go types between units | A file format such as YAML for the rules | ADR-002 already decided it: the compiler finds mistakes, and nothing has to be read at the start |
| The release runs the check itself | Looking up an earlier run | It would need permission to read runs, and a mistake in the lookup could let an old result pass |

## Security

| Boundary | Risk | Answer |
| --- | --- | --- |
| C1, C2 | Input with control characters changes what a person sees in the terminal | They are escaped in text and JSON |
| C2 | A program runs a command from `undo` without a person looking | Commands hold plain names only. `answer` and `reason` say whether they are certain. The README says that a person should look first |
| C2 | A program takes an unknown state as good | `unknown` names it, and the exit code is 0 only for `YES` and `UNTIL` |
| C6 | A page from outside tries to change the build | The program only searches the text. The workflow can only read the repository and has no secrets |

No personal data crosses any boundary, and nothing is stored (NFR3).

## Open Questions

| Contract | Question | Blocks |
| --- | --- | --- |
| C1 | Whether `--ran=2h` is accepted as well as `--ran 2h`. No approved document says | U1, Functional Design |
| C1 | The name of the option that lists the commands (US5.4). A new option breaks nobody | U6, Functional Design |
| C2 | The first lines of `DON'T KNOW` that no mockup shows: `incomplete`, `value-not-accepted`, `place-option`, `list-variable`, `wildcard`, `braces`, `variable-as-option`, `variable-decides`, `case-not-covered`, `other-shell-syntax`, and `not-yet` inside U1 | U1 and U3, Functional Design |
| C3 | How a rule has more than one pattern for its thing, for a KMS key ID and its ARN | U1, Functional Design |
| C6 | How the 24 hours are measured when a draft is published | U5, Functional Design |
