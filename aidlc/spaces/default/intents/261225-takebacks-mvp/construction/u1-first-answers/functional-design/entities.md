# Entities: `u1-first-answers`

The data that the first unit works with. It makes `components.md` and the contracts C3, C4 and C5 in `contract-summary.md` precise for `unit-of-work.md` U1. Names follow the contracts. Nothing is stored: everything lives for one run, except the rules, which are part of the program.

"Not set" is the first value of every choice and never counts as an answer.

```yaml
entities:
  - name: Invocation
    owner: CommandLine
    description: What the shell handed over
    attributes:
      - {name: arguments, type: list of text, required: true}
      - {name: standardInput, type: bytes, required: false, constraints: read only when there is no command argument and it is not a terminal}
      - {name: inputIsTerminal, type: yes/no, required: true}
      - {name: outputIsTerminal, type: yes/no, required: true}
      - {name: now, type: moment, required: true, constraints: read once}
      - {name: zone, type: time zone, required: true}
      - {name: noColor, type: text, required: false}
      - {name: terminalKind, type: text, required: false}
    constraints:
      - The command text is at most 65536 bytes

  - name: ParsedCommand
    owner: CommandReader
    description: The command text as words, or the first thing that keeps it from being one plain command
    attributes:
      - {name: text, type: text, required: true}
      - {name: words, type: list of Word, required: true, constraints: empty when it cannot be read}
      - {name: unreadableKind, type: Reason, required: false, allowed: [several-commands, pipe, redirect, loop, background-job, command-substitution, assignment-before, unclosed-quote, other-shell-syntax]}
      - {name: unreadableText, type: text, required: false, constraints: as typed}
    constraints:
      - It has either words or an unreadableKind, never both

  - name: Word
    owner: CommandReader
    attributes:
      - {name: position, type: number, required: true, unique: within the command}
      - {name: parts, type: list of WordPart, required: true, constraints: 'may be empty, for an empty word in quotes'}
      - {name: typed, type: text, required: true, constraints: 'the word as typed, with its quotes'}
    constraints:
      - A word is literal when every part is plain text. Its value is then the text of the parts joined

  - name: WordPart
    owner: CommandReader
    attributes:
      - {name: order, type: number, required: true, unique: within the word}
      - {name: text, type: text, required: true}
      - {name: kind, type: choice, required: true, allowed: [text, variable, list, wildcard, braces, home]}
      - {name: quoting, type: choice, required: true, allowed: [none, single, double, backslash]}

  - name: Rule
    owner: RuleCatalogue
    description: What the documentation says about one command. Data only
    attributes:
      - {name: commandName, type: text, required: true, unique: within the catalogue}
      - {name: vendorTool, type: text, required: true, constraints: the first word of commandName}
      - {name: actsOnline, type: yes/no, required: true}
      - {name: options, type: list of Option, required: true, constraints: may be empty}
      - {name: things, type: ThingSource, required: true}
      - {name: supportsDoubleDash, type: yes/no, required: true, constraints: 'no also when it is not known'}
      - {name: joinsShortOptions, type: yes/no, required: true}
      - {name: worseOption, type: choice, required: true, allowed: [none, exists, not-known]}
      - {name: outcomes, type: list of Outcome, required: true, min: 1}

  - name: ThingSource
    owner: RuleCatalogue
    description: Where the names of the things stand and what they look like
    attributes:
      - {name: kind, type: text, required: true, constraints: 'one or two words such as volume or S3 object, used in messages'}
      - {name: takenFrom, type: choice, required: true, allowed: [words, option-value, nowhere]}
      - {name: optionName, type: text, required: only for option-value, references: Option.name}
      - {name: min, type: number, required: true, min: 0}
      - {name: max, type: number, required: true, constraints: 0 means no upper end}
      - {name: patterns, type: list of text, required: true, min: 1, constraints: 'tried in order, the first that fits is used'}
    constraints:
      - 'A named part <x> fits one or more characters other than / and :'
      - 'A named part <x...> may stand only at the end and takes the rest, which is not empty'
      - Everything else in a pattern has to be there as written

  - name: Option
    owner: RuleCatalogue
    attributes:
      - {name: name, type: text, required: true, unique: within the rule}
      - {name: spellings, type: list of text, required: true, min: 1, unique: within the rule}
      - {name: position, type: choice, required: true, allowed: [after-command]}
      - {name: takesValue, type: yes/no, required: true}
      - {name: allowed, type: words or a range of whole numbers with a unit, required: false}
      - {name: defaultValue, type: text, required: false}
      - {name: effect, type: choice, required: true, allowed: [nothing, chooses-outcome, sets-period, names-thing]}
      - {name: selectsPlace, type: yes/no, required: true}
      - {name: carriedOver, type: yes/no, required: only when selectsPlace is yes}

  - name: Outcome
    owner: RuleCatalogue
    description: What is true in one case
    attributes:
      - {name: caseName, type: text, required: true, unique: within the rule}
      - {name: appliesWhen, type: list of Test, required: true, constraints: 'all have to hold, an empty list always holds'}
      - {name: wayBack, type: choice, required: true, allowed: [full, only-if, documented, not-mentioned, only-a-chance, not-certain]}
      - {name: claims, type: list of Claim, required: except for not-certain}
      - {name: period, type: Period, required: false}
      - {name: undoSteps, type: list of UndoStep, required: for full and only-if}
      - {name: checks, type: list of Check, required: for only-if}
      - {name: notes, type: list of Note, required: false}
      - {name: tried, type: Tried, required: when there are undoSteps}
      - {name: pagesRead, type: list of PageRead, required: for not-mentioned}

  - name: Test
    owner: RuleCatalogue
    attributes:
      - {name: kind, type: choice, required: true, allowed: [option-present, option-value, thing-starts-with, thing-named]}
      - {name: option, type: text, required: for the two option kinds, references: Option.name}
      - {name: value, type: text, required: for option-value and thing-starts-with}
      - {name: not, type: yes/no, default: no}
    constraints:
      - thing-starts-with holds when any named part of the thing starts with the value
      - thing-named holds when the command names at least one thing

  - name: Claim
    owner: RuleCatalogue
    attributes:
      - {name: kind, type: choice, required: true, allowed: [way-back, period, setup-condition, someone-else-condition, early-end-condition, loss]}
      - {name: wording, type: text, required: for conditions and losses}
      - {name: wordingForSeveral, type: text, required: for a loss that names the thing, when several are allowed}
      - {name: wordingWithoutName, type: text, required: for a loss that names the thing}
      - {name: sourceHeading, type: text, required: true}
      - {name: appliesWhen, type: choice, required: true, allowed: [always, until-over, when-over, if-condition-fails]}
      - {name: evidence, type: list of Evidence, required: true, min: 1}

  - name: Period
    owner: RuleCatalogue
    attributes:
      - {name: fixed, type: length of time, required: when there is no optionName}
      - {name: optionName, type: text, required: when there is no fixed, references: Option.name}
    constraints:
      - Exactly one of the two is set
      - The option has a range with a unit, and a default

  - name: UndoStep
    owner: RuleCatalogue
    attributes:
      - {name: command, type: CommandTemplate, required: false}
      - {name: sentence, type: text, required: when there is no command}
      - {name: sourceHeading, type: text, required: when there is no command}
      - {name: evidence, type: Evidence, required: when there is no command}

  - name: Check
    owner: RuleCatalogue
    attributes:
      - {name: text, type: text, required: true}
      - {name: command, type: CommandTemplate, required: false, constraints: missing means that nothing can show it}
      - {name: moment, type: choice, required: true, allowed: [before-run, after-run]}
      - {name: showsOnlyToday, type: yes/no, required: true}

  - name: Note
    owner: RuleCatalogue
    attributes:
      - {name: text, type: text, required: true}
      - {name: command, type: CommandTemplate, required: false}
      - {name: shownWhen, type: choice, required: true, allowed: [always, when-ran-missing, until-over, when-over]}

  - name: CommandTemplate
    owner: RuleCatalogue
    attributes:
      - {name: text, type: text, required: true}
      - {name: placeholders, type: list of Placeholder, required: true, constraints: may be empty}
      - {name: isReadOnly, type: yes/no, required: true}
      - {name: commandEvidence, type: Evidence, required: true}
      - {name: outputEvidence, type: Evidence, required: for checks and notes}

  - name: Placeholder
    owner: RuleCatalogue
    attributes:
      - {name: name, type: text, required: true, constraints: 'such as <bucket>'}
      - {name: filledFrom, type: choice, required: true, allowed: [thing-part, option-value, person]}
      - {name: source, type: text, required: except for person, constraints: 'the name of a pattern part, the name of an option, or * for the whole thing'}

  - name: Evidence
    owner: RuleCatalogue
    attributes:
      - {name: quote, type: text, required: true}
      - {name: page, type: link, required: true, constraints: https only}
      - {name: checkedOn, type: date, required: true}

  - name: PageRead
    owner: RuleCatalogue
    attributes:
      - {name: page, type: link, required: true, constraints: https only}
      - {name: readOn, type: date, required: true}

  - name: Tried
    owner: RuleCatalogue
    attributes:
      - {name: state, type: choice, required: true, allowed: ['yes', 'no', not-on-a-real-account]}
      - {name: on, type: date, required: 'only for yes'}
      - {name: with, type: text, required: 'only for yes'}

  - name: Question
    owner: AnswerEngine
    attributes:
      - {name: commandText, type: text, required: true}
      - {name: ranAt, type: moment, required: false, constraints: not after now}
      - {name: now, type: moment, required: true}
      - {name: zone, type: time zone, required: true}

  - name: Answer
    owner: AnswerEngine
    attributes:
      - {name: ruleName, type: text, required: false}
      - {name: ranGiven, type: yes/no, required: true}
      - {name: results, type: list of ThingResult, required: true, min: 1}
    constraints:
      - In U1 there is always exactly one result

  - name: ThingResult
    owner: AnswerEngine
    attributes:
      - {name: things, type: list of text, required: true, constraints: may be empty}
      - {name: verdict, type: choice, required: true, allowed: [dont-know, 'no', if, until, 'yes'], default: dont-know}
      - {name: reason, type: Reason, required: true}
      - {name: part, type: text, required: false, constraints: as typed}
      - {name: beforePart, type: text, required: only for unexpected-word}
      - {name: condition, type: text, required: only for if}
      - {name: limit, type: Limit, required: false}
      - {name: checks, undoSteps and notes, type: lists of Shown, required: false}
      - {name: losses, type: list of text, required: false}
      - {name: tried, type: Tried, required: when undoSteps are shown}
      - {name: sources, type: list of claim and Evidence, required: when a rule gave the answer}
      - {name: pagesRead, type: list of PageRead, required: only for not-mentioned}
      - {name: commandQuotes, type: list of command and Evidence, required: when a command is shown}
      - {name: unknown, type: list of facts, required: true, constraints: may be empty}

  - name: Limit
    owner: AnswerEngine
    attributes:
      - {name: period, type: length of time, required: true}
      - {name: end, type: moment, required: when ranAt is given}
      - {name: left, type: length of time, required: when ranAt is given, constraints: 0 or less when the time is over}

  - name: Shown
    owner: AnswerEngine
    description: A line that is ready to print, with a finished command
    attributes:
      - {name: text, type: text, required: false}
      - {name: command, type: text, required: false}
      - {name: moment, type: choice, required: only for checks}
      - {name: showsOnlyNow, type: yes/no, required: only for checks}

relationships:
  - {from: ParsedCommand, to: Word, cardinality: 1 to many}
  - {from: Word, to: WordPart, cardinality: 1 to many}
  - {from: Rule, to: ThingSource, cardinality: 1 to 1}
  - {from: Rule, to: Option, cardinality: 1 to many}
  - {from: Rule, to: Outcome, cardinality: 1 to many}
  - {from: Outcome, to: Test, cardinality: 1 to many}
  - {from: Outcome, to: Claim, cardinality: 1 to many}
  - {from: Outcome, to: Period, cardinality: 1 to 0 or 1}
  - {from: Outcome, to: UndoStep, cardinality: 1 to many}
  - {from: Outcome, to: Check, cardinality: 1 to many}
  - {from: Outcome, to: Note, cardinality: 1 to many}
  - {from: Outcome, to: PageRead, cardinality: 1 to many}
  - {from: Outcome, to: Tried, cardinality: 1 to 0 or 1}
  - {from: Claim, to: Evidence, cardinality: 1 to many}
  - {from: UndoStep, to: CommandTemplate, cardinality: 1 to 0 or 1}
  - {from: Check, to: CommandTemplate, cardinality: 1 to 0 or 1}
  - {from: Note, to: CommandTemplate, cardinality: 1 to 0 or 1}
  - {from: CommandTemplate, to: Placeholder, cardinality: 1 to many}
  - {from: CommandTemplate, to: Evidence, cardinality: 1 to 1 or 2}
  - {from: Question, to: ParsedCommand, cardinality: 1 to 1}
  - {from: Question, to: Answer, cardinality: 1 to 1}
  - {from: Answer, to: ThingResult, cardinality: 1 to many}
  - {from: ThingResult, to: Limit, cardinality: 1 to 0 or 1}
  - {from: ThingResult, to: Outcome, cardinality: many to 0 or 1}
```

## Summary

| Group | Entities | In one sentence |
| --- | --- | --- |
| Input | Invocation, Question, ParsedCommand, Word, WordPart | The command as text, split into words that remember what the shell could still change |
| Rules | Rule, ThingSource, Option, Outcome, Test, Claim, Period, UndoStep, Check, Note, CommandTemplate, Placeholder, Evidence, PageRead, Tried | What the documentation says, with the quote for each statement |
| Result | Answer, ThingResult, Limit, Shown | The answer with everything that is printed, already decided |

## What U3 Adds

These parts of the contracts stay out of U1: options before the subcommand, a shortest and a longest period, a period that may start later, a usual period, the notes tied to it, and the latest end of a limit. No name here changes when they come.

## Differences From the Contract

C3 left one point open and said that it is settled here. U1 owns C3, so the form becomes:

| C3 | Now | Why |
| --- | --- | --- |
| One `Pattern` | A list `Patterns` | A KMS key is named by its ID or its ARN, and a repository in four ways |
| "The last part takes the rest" | Only a part written `<x...>` does | Otherwise `<key-id>` would also accept `alias/my-key`, which AWS does not |
| Three kinds of test | A fourth one, whether a thing is named | `gh repo archive` without a name works on the current repository and needs its own undo step |
| `Placeholder.Source` is a part or an option | Also `*` for the whole thing | The undo of a KMS key takes the ID or the ARN as it was typed |
