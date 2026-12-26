# Components

Built on `requirements.md`, `stories.md` and `team-practices.md`, with the output from `mockups.md` and `interaction-spec.md`. Q1 to Q5 are the answers in `domain-design-questions.md`. The reasons for each choice are in `decisions.md`.

A person's question goes one way through the tool: CommandLine takes it, AnswerEngine decides with the help of CommandReader and RuleCatalogue, Presenter writes it out. QuoteChecker is a separate program that shares only RuleCatalogue.

## Catalogue

```yaml
components:
  - name: CommandLine
    summary: Takes the question from the shell and ends with the right exit code
    behaviour: >
      Reads the arguments, or standard input when there is no argument and it is
      not a terminal. Refuses wrong usage at once: no command, more than one
      argument, an unknown or repeated own option, more than 64 KiB, a --ran
      value that cannot be read, is in the future or does not exist in the local
      time zone. Reads the clock and the time zone once and passes them on.
      Writes answers to standard output and problems to standard error, never
      both. Prints nothing until the whole output is ready. Turns any internal
      failure into exit code 1 with a message that it is not an answer.
      Chooses colour only for a terminal without NO_COLOR.
    responsibilities:
      - Own options, --help and --version
      - Reading --ran and turning it into one moment in time
      - Exit codes
      - Error messages for wrong usage and internal failures
    depends_on:
      - component: AnswerEngine
        interaction: asks the question and gets the answer
        style: sync
      - component: Presenter
        interaction: turns the answer into text or JSON
        style: sync
      - component: RuleCatalogue
        interaction: gets the shipped rules, hands them to AnswerEngine, and lists the known commands (US5.4)
        style: sync
    dependents: []
    external_dependencies:
      - name: Shell environment
        kind: other
        purpose: arguments, standard streams, clock, time zone, NO_COLOR and TERM
    entities: []

  - name: CommandReader
    summary: Splits the command text into words without running or expanding anything
    behaviour: >
      Follows POSIX shell quoting. Joins lines that end with a backslash. Keeps
      each word as a row of parts, because one word can be quoted only in part,
      as in a"$X"$Y. Each part says what it is (plain text, variable, list such
      as "$@", wildcard, braces or ~) and how it was quoted. Finds what one plain command cannot have, such as a
      second command, a pipe, a redirect, a loop, command substitution, a
      background job, an assignment in front or an unclosed quote, and reports
      it by name instead of guessing. Knows nothing about any vendor.
    responsibilities:
      - Splitting the text into words
      - Marking what the shell could still change
      - Naming what it cannot read
    depends_on: []
    dependents:
      - component: AnswerEngine
        interaction: has the command text read
    external_dependencies: []
    entities:
      - name: ParsedCommand
        identifier: text
        attributes: [text, words, unreadableKind, unreadableText]
      - name: Word
        identifier: position in the command
        attributes: [position, parts]
      - name: WordPart
        identifier: order within the word
        attributes: [order, text, kind, quoting]

  - name: RuleCatalogue
    summary: Holds what the documentation says about each command, with the evidence
    behaviour: >
      Each rule is data without code of its own. It names its command, its
      options, its outcomes, and whether any option could make the answer worse,
      or that this is not known. It says whether the command supports -- and
      whether short options may be written together, as in rm -rf. It says where
      its things come from (the words after the command, or a named option), what
      kind they are, and whether there may be none, one or several. A thing can
      have a pattern with named parts, such as s3://<bucket>/<key>, in which the
      last part takes the rest. An option lists every spelling that is
      accepted, where it may stand (before or after the subcommand), whether it
      takes a value, the values the vendor allows, the default, what it does to
      the answer and whether it selects the place. An outcome states what is
      true when all its facts are known. It applies when its tests hold, and a
      test can look only at three things: whether an option is present, the
      value of an option, and how the name of the thing starts. A period is
      either fixed, or taken from an option, or known only by its shortest and
      longest length. When it is taken from an option, the range and the default
      stand only at the option. It can also be marked as one that may start later than
      the command, so that its end is only the earliest one. A usual period, such as the 30 days of git, is kept
      apart from it: it is never a limit and appears only in notes. A note can
      be tied to one state: always, before the usual period ends, after it ends,
      or when the time is over. Each claim (can or cannot be undone, the period,
      a condition, a loss, an early end) carries its own quotes and two
      wordings: one for the first line or the lost row, and one for the heading
      in source. A loss says when it applies: always, only if the condition
      fails, or only after the time is over. Its wording has three forms: for
      one name, for several names, and without a name. An undo step is a command
      template, or a sentence with its own quote for a step done by hand, such
      as one on a settings page. The commands of checks and notes are command
      templates too. Each template has a quote that shows the command, and for a
      check or a note also one about its output. Each placeholder says what
      fills it: a part of the thing, the value of an option, or something the
      person has to find. An outcome for "no way back is mentioned" lists the pages read
      with their dates. A rule that lacks any of this, that states a range twice,
      or that has a loss that always applies under YES or UNTIL, is refused by a
      check that runs in the tests, so it cannot ship. A catalogue is a value that is
      handed over, so tests can use one that holds test rules, which are never
      part of the shipped one.
    responsibilities:
      - The form of a rule
      - The shipped rules
      - The check that a rule is complete
      - Listing rules, all of them or those of one tool such as aws
    depends_on: []
    dependents:
      - component: AnswerEngine
        interaction: gets the rules of one tool and reads their facts
      - component: CommandLine
        interaction: gets the shipped rules and the list of known commands
      - component: QuoteChecker
        interaction: reads every quote and its page
      - component: Presenter
        interaction: uses the form of quotes and pages inside the answer, and calls nothing
    external_dependencies: []
    entities:
      - name: Rule
        identifier: commandName
        attributes: [commandName, vendorTool, actsOnline, options, things, supportsDoubleDash, joinsShortOptions, worseOption, outcomes]
      - name: ThingSource
        identifier: the rule it belongs to
        attributes: [kind, takenFrom, optionName, howMany, pattern]
      - name: Option
        identifier: name within the rule
        attributes: [name, spellings, position, takesValue, allowedValues, defaultValue, effect, selectsPlace]
      - name: Outcome
        identifier: caseName within the rule
        attributes: [caseName, appliesWhen, wayBack, claims, period, usualPeriod, undoSteps, checks, notes, tried, pagesRead]
      - name: Claim
        identifier: kind and sourceHeading within the outcome
        attributes: [kind, wording, wordingForSeveral, wordingWithoutName, sourceHeading, appliesWhen, evidence]
      - name: UndoStep
        identifier: order within the outcome
        attributes: [order, command, sentence, evidence]
      - name: Period
        identifier: the outcome it belongs to
        attributes: [fixedLength, optionName, shortest, longest, mayStartLater]
      - name: Check
        identifier: text within the outcome
        attributes: [text, command, moment, showsOnlyToday]
      - name: Note
        identifier: text within the outcome
        attributes: [text, command, shownWhen]
      - name: CommandTemplate
        identifier: text
        attributes: [text, placeholders, isReadOnly, commandEvidence, outputEvidence]
      - name: Placeholder
        identifier: name within the command template
        attributes: [name, filledFrom]
      - name: Evidence
        identifier: quote and page
        attributes: [quote, page, checkedOn]
      - name: PageRead
        identifier: page within the outcome
        attributes: [page, readOn]

  - name: AnswerEngine
    summary: Decides the best answer that is certain
    behaviour: >
      Matches the words to a rule first: the first word gives the tool, options
      that may stand before the subcommand are set aside, and the words left
      have to be the command name of a rule. What follows is matched to the
      options of that rule and to its things. A word that is neither, or one
      thing too many, is an unexpected word. Splits each thing by the pattern of
      the rule. A value that does not fit the pattern gives DON'T KNOW. The only place where an
      answer is lowered. Starts from what the rule says when everything is
      known, and lowers it for every part that is not: a variable, an unknown or
      repeated option, an unexpected word, a path in front of the command, sudo
      before a command that acts online. When a variable leaves open which
      outcome applies, the worst of the possible ones is taken. Never raises an
      answer. Works out one result for each thing the command names. There is
      always at least one, also for a command that names no thing, has no rule or
      cannot be read. Shows a loss only when it applies. Puts the results
      in order from worst to best and takes the first as the answer. Merges
      results only when every row is equal apart from the names, and then keeps
      the commands of each thing. Uses the time it is given and never reads a
      clock: limits before, at and after their end, shortest and longest
      periods, the time left, and quotes checked more than 180 days ago. Adds a
      note that names a variable which hides a value, with the range the vendor
      allows. Copies only plain names into commands and losses and carries over the options that select
      the place, or gives DON'T KNOW if it cannot. Says for each fact whether it
      has a value, does not apply or is not known. Everything that is not
      covered ends in DON'T KNOW, with the part that caused it.
    responsibilities:
      - Matching words to a rule, its options and the things
      - Choosing the outcome that applies
      - Lowering an answer to what is certain
      - Order, merging and tie-break for several things
      - Time limits and the time left
      - The notes about old quotes and about variables
      - Splitting a thing into its parts
      - Filling names and place options into commands
      - The reason for every answer, and which facts are not known
    depends_on:
      - component: CommandReader
        interaction: has the command text split into words
        style: sync
      - component: RuleCatalogue
        interaction: gets the rules of one tool and reads their facts
        style: sync
    dependents:
      - component: CommandLine
        interaction: asks the question and gets the answer
      - component: Presenter
        interaction: uses the form of the answer and calls nothing
    external_dependencies: []
    entities:
      - name: Question
        identifier: commandText, ranAt and now
        attributes: [commandText, ranAt, now, timeZone]
        references:
          - entity: ParsedCommand
            owned_by: CommandReader
            relationship: each Question is read into one ParsedCommand
      - name: Answer
        identifier: the Question it answers
        attributes: [verdict, reason, uncertainPart, wasRanGiven, results, ruleName]
        references:
          - entity: Rule
            owned_by: RuleCatalogue
            relationship: each Answer rests on at most one Rule
      - name: UncertainPart
        identifier: the Answer or ThingResult it belongs to
        attributes: [kind, text]
      - name: ThingResult
        identifier: things within the answer
        attributes: [things, verdict, reason, uncertainPart, condition, limit, checks, undoSteps, losses, notes, tried, claims, pagesRead, unknownFacts]
        references:
          - entity: Outcome
            owned_by: RuleCatalogue
            relationship: each ThingResult comes from at most one Outcome
          - entity: Evidence
            owned_by: RuleCatalogue
            relationship: each ThingResult shows the Evidence for its claims and commands
      - name: Limit
        identifier: the ThingResult it belongs to
        attributes: [period, longestPeriod, isAtLeast, end, latestEnd, timeLeft]

  - name: Presenter
    summary: Writes an answer as text or as JSON
    behaviour: >
      Text and JSON are made from the same answer, so they cannot disagree.
      Puts the rows in their fixed order and leaves out empty ones. Keeps each
      command and link on one line and other text within 80 columns. Never
      prints a control character from the input. Adds the notice whenever a
      source or an undo step is shown, and the line about --ran when a limit has
      no date. Shows the results in the order they come in, each under its name
      when there is more than one. Decides nothing about the command and calls
      no other part: CommandLine hands it the finished answer.
    responsibilities:
      - The first line, the rows and the lines at the end
      - The JSON object and its format version
      - Colour codes when it is told to use them
    depends_on:
      - component: AnswerEngine
        interaction: uses the form of the answer (Answer, ThingResult, Limit) and calls nothing
        style: sync
      - component: RuleCatalogue
        interaction: uses the form of quotes and pages inside the answer (Claim, Evidence, PageRead), and calls nothing
        style: sync
    dependents:
      - component: CommandLine
        interaction: has the answer turned into text or JSON
    external_dependencies: []
    entities: []

  - name: QuoteChecker
    summary: Looks up every quote on its page, as a separate program
    behaviour: >
      Fetches each page once per run, with up to three tries of 30 seconds.
      Ignores HTML tags, line breaks, repeated spaces and typographic quote
      marks, but not letter case. Gives each quote one of three results: found,
      missing or page not read. Not read is never shown as found. Lists every
      problem and fails when there is one. Changes no file and opens no issue.
    responsibilities:
      - Fetching the pages
      - Comparing quotes with pages
      - The report of a run
    depends_on:
      - component: RuleCatalogue
        interaction: reads every quote and its page
        style: sync
    dependents: []
    external_dependencies:
      - name: Vendor documentation pages
        kind: other
        purpose: the text that the quotes are looked up in
    entities:
      - name: QuoteResult
        identifier: quote and page
        attributes: [quote, page, result, detail]
        references:
          - entity: Evidence
            owned_by: RuleCatalogue
            relationship: each QuoteResult is about one Evidence
```

## Component Diagram

```mermaid
graph TD
  CommandLine -->|asks the question| AnswerEngine
  CommandLine -->|has the answer written| Presenter
  CommandLine -->|gets the shipped rules| RuleCatalogue
  AnswerEngine -->|has the text split| CommandReader
  AnswerEngine -->|reads the facts| RuleCatalogue
  Presenter -.->|uses the form of the answer| AnswerEngine
  Presenter -.->|uses the form of quotes and pages| RuleCatalogue
  QuoteChecker -->|reads every quote| RuleCatalogue
```

In words: CommandLine is at the top and calls AnswerEngine, Presenter and RuleCatalogue. AnswerEngine calls CommandReader and RuleCatalogue. Presenter calls nothing: its two dotted arrows only mean that it uses the form of the answer, which AnswerEngine defines, and of the quotes and pages in it, which RuleCatalogue defines. QuoteChecker stands apart and uses RuleCatalogue. CommandReader and RuleCatalogue depend on nothing, and there is no cycle.

## Component Summary

| Component | Purpose | Depends On | Dependents | Entities Owned |
| --- | --- | --- | --- | --- |
| CommandLine | Takes the question, sets the exit code | AnswerEngine, Presenter, RuleCatalogue | None | None |
| CommandReader | Splits the text into words, runs nothing | None | AnswerEngine | ParsedCommand, Word, WordPart |
| RuleCatalogue | Rules and their evidence | None | AnswerEngine, CommandLine, QuoteChecker, Presenter | Rule, ThingSource, Option, Outcome, Claim, UndoStep, Period, Check, Note, CommandTemplate, Placeholder, Evidence, PageRead |
| AnswerEngine | Decides the best answer that is certain | CommandReader, RuleCatalogue | CommandLine, Presenter | Question, Answer, UncertainPart, ThingResult, Limit |
| Presenter | Writes text and JSON | AnswerEngine and RuleCatalogue, for their forms only | CommandLine | None |
| QuoteChecker | Looks up quotes on their pages | RuleCatalogue | None | QuoteResult |

## Entity Ownership

| Entity | Owning Component | Identifier | Attributes | References |
| --- | --- | --- | --- | --- |
| ParsedCommand | CommandReader | text | text, words, unreadableKind, unreadableText | None |
| Word | CommandReader | position in the command | position, parts | None |
| WordPart | CommandReader | order within the word | order, text, kind, quoting | None |
| Rule | RuleCatalogue | commandName | commandName, vendorTool, actsOnline, options, things, supportsDoubleDash, joinsShortOptions, worseOption, outcomes | None |
| ThingSource | RuleCatalogue | the rule it belongs to | kind, takenFrom, optionName, howMany, pattern | None |
| Option | RuleCatalogue | name within the rule | name, spellings, position, takesValue, allowedValues, defaultValue, effect, selectsPlace | None |
| Outcome | RuleCatalogue | caseName within the rule | caseName, appliesWhen, wayBack, claims, period, usualPeriod, undoSteps, checks, notes, tried, pagesRead | None |
| Claim | RuleCatalogue | kind and sourceHeading within the outcome | kind, wording, wordingForSeveral, wordingWithoutName, sourceHeading, appliesWhen, evidence | None |
| UndoStep | RuleCatalogue | order within the outcome | order, command, sentence, evidence | None |
| Period | RuleCatalogue | the outcome it belongs to | fixedLength, optionName, shortest, longest, mayStartLater | None |
| Check | RuleCatalogue | text within the outcome | text, command, moment, showsOnlyToday | None |
| Note | RuleCatalogue | text within the outcome | text, command, shownWhen | None |
| CommandTemplate | RuleCatalogue | text | text, placeholders, isReadOnly, commandEvidence, outputEvidence | None |
| Placeholder | RuleCatalogue | name within the command template | name, filledFrom | None |
| Evidence | RuleCatalogue | quote and page | quote, page, checkedOn | None |
| PageRead | RuleCatalogue | page within the outcome | page, readOn | None |
| Question | AnswerEngine | commandText, ranAt and now | commandText, ranAt, now, timeZone | ParsedCommand |
| Answer | AnswerEngine | the Question it answers | verdict, reason, uncertainPart, wasRanGiven, results, ruleName | Rule |
| UncertainPart | AnswerEngine | the Answer or ThingResult it belongs to | kind, text | None |
| ThingResult | AnswerEngine | things within the answer | things, verdict, reason, uncertainPart, condition, limit, checks, undoSteps, losses, notes, tried, claims, pagesRead, unknownFacts | Outcome, Evidence |
| Limit | AnswerEngine | the ThingResult it belongs to | period, longestPeriod, isAtLeast, end, latestEnd, timeLeft | None |
| QuoteResult | QuoteChecker | quote and page | quote, page, result, detail | Evidence |

Nothing is stored. All entities live for one run, except the rules, which are part of the program.

What the parts of a rule point to:

| From | To | What for |
| --- | --- | --- |
| `Outcome.claims` | Claim, then Evidence | The way back or its absence, the period, each condition, each loss, an early end. This is what `source` shows |
| `Outcome.undoSteps` | UndoStep, then CommandTemplate or, for a step by hand, Evidence | The way back |
| `Check.command`, `Note.command` | CommandTemplate | Commands that only read |
| `CommandTemplate.commandEvidence`, `outputEvidence` | Evidence | The command quotes. The second one is needed for checks and notes only |
| `Outcome.pagesRead` | PageRead | "No way back is mentioned" |

The completeness check, QuoteChecker and the note about old quotes all follow these links, so none of them keeps a list of its own.

How the first five rules fit this form:

| Rule | Things | Period and losses |
| --- | --- | --- |
| `gh repo archive` | One word, a repository. None means the current one | No period, no loss |
| `aws kms schedule-key-deletion` | The value of `--key-id`, one | Period from `--pending-window-in-days`: range 7 to 30 days, default 30, both kept at the option. The key is a loss only after the time is over |
| `aws s3 rm` | One word with the pattern `s3://<bucket>/<key>`. Both parts fill the commands | Two losses, only if the condition fails |
| `aws sqs purge-queue` | The value of `--queue-url`, one | The messages are always lost |
| `docker volume rm` | One or more words, volumes. `lost` has a form for one, for several and without a name | The volumes are always lost |

`unknownFacts` names the facts that apply but are not known. A fact that is missing and not named there does not apply. `UncertainPart.text` is kept as it was typed, and Presenter alone makes it safe to print.

## Several Things in One Command

AnswerEngine makes one ThingResult for each thing, or a single one without a name when there is no thing to name, and then does three steps.

1. **Merge.** Results become one only when every row is equal apart from the names. The commands of each thing are kept, one after the other, and the names are joined in `lost`. If anything else differs, even only a loss or a check, the results stay apart.
2. **Order.** Worst first: `NO`, `DON'T KNOW`, `IF`, `UNTIL`, `YES`. With the same answer, one with a limit comes before one without, and the shorter limit comes first. If they are still equal, the order in the command decides.
3. **Answer.** The first result gives the first line and the exit code.

The result does not depend on the order in the command when the answers or the limits differ (AC2.3.2, AC2.3.3).

## External Dependencies

| Component | Dependency | Kind | Purpose |
| --- | --- | --- | --- |
| CommandLine | Shell environment | other | Arguments, standard streams, clock, time zone, `NO_COLOR` and `TERM` |
| QuoteChecker | Vendor documentation pages | other | The text that the quotes are looked up in |

The four other components touch nothing outside the program. A test can check that the released tool holds no network code, because QuoteChecker is not part of it (NFR2).

## Rationale

| Component | Why it is separate |
| --- | --- |
| CommandLine | The only part that touches the shell. Everything below it can be tested with plain values and a fixed clock |
| CommandReader | It changes with shell syntax, not with vendors. It takes any input at all, so it gets the random-input test (NFR4) |
| RuleCatalogue | It changes most often and for another reason: vendors change their pages. Adding a command touches this part only |
| AnswerEngine | It holds the one promise that matters most, never better than certain. In one place it can be tested against every rule (NFR5) |
| Presenter | The wording and the JSON change without changing any decision |
| QuoteChecker | It needs the network and runs on a schedule. The released tool must not hold either |

**Alternatives Rejected.** Three larger parts would put the splitting of text and the promise about certainty into one block, and neither could be tested alone. One part for each vendor would repeat the promise in each of them, so one forgotten case could break it. Details are in ADR-001.

## How a Change Travels

| Change | Parts touched |
| --- | --- |
| A new command | RuleCatalogue |
| A vendor changes a period | RuleCatalogue |
| A rule needs a kind of fact that does not exist yet | RuleCatalogue and AnswerEngine, and Presenter if it is shown |
| Another word in the output | Presenter |
| A new option of takebacks | CommandLine |
| Shell syntax that was read wrongly | CommandReader |

## Open Questions

| Question | Settled in |
| --- | --- |
| Mockup finding R-01: the values of `reason` in the JSON | Contract Design. `UncertainPart.kind` tells the cases apart |
| Mockup finding R-02: the contents of `unknown` in the JSON | Contract Design. `unknownFacts` holds them |
| Mockup finding R-03: the rows for several things with different answers | The data and the order are settled here. The JSON form is settled in Contract Design, the text in Functional Design |
| Mockup finding R-04: a multi-Region KMS key whose period starts later | When the KMS rule is written. Both answers can be built: a `Note` shown only when the time is over, or an outcome that looks at how the key name starts and has a `Period` that may start later |
| How the JSON shows an undo step that is a sentence and not a command. The mockups have commands only | Contract Design |
| Whether to write the splitting of shell text or to use a library | Functional Design. Only CommandReader is affected |
