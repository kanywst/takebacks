# Business Rules: `u3-exact-answers`

What this unit decides, and how. The data is in `entities.md`, and the order of the steps is in `functional-spec.md`. The numbers go on after BR11.5 of `u1-first-answers`, so one number never means two rules of `takebacks`. All rules of U1 stay in force, except where a rule here says that it replaces one.

An "open" word is one whose text nobody can know from the command alone. "Rule" in the text of a statement means a rule about a vendor's command.

```yaml
rules:
  # 12. Words that a shell could still change
  - id: BR12.1
    statement: Before the command name is complete, an open word stops the answer
    category: validation
    applies_to: Word
    trigger: an open word among the tool, the options before the subcommand and the command name
    logic: >
      IF it is the value of an option before the subcommand and cannot add words THEN go on, as BR12.5 says.
      IF it is such a value and can add words THEN stop with its cause (BR12.2), whatever the rule says,
      because the command itself could change.
      IF it stands for the tool or for a word of the command name THEN command-in-variable, naming the word,
      also when it is a wildcard or has braces.
      IF the tool starts with ~ THEN other-program, because it is a path.
      As in BR4.3, docker ps "$X" stays no-rule, because no name goes on after docker ps.
    violation: DON'T KNOW with that reason, exit code 5
    replaces: the not-yet parts of BR4.2 and BR4.3
    source: [FR2.4, FR2.8]
  - id: BR12.2
    statement: A word that can add words stops the answer when an option could make it worse
    category: validation
    applies_to: OpenWord
    trigger: after the command name, a list, or a variable, a wildcard or braces without quotes
    logic: >
      The first such piece from the left gives the reason: list-variable, unquoted-variable, wildcard or braces.
      IF worseOption is exists or not-known THEN stop with that reason, naming the word.
      IF it is shorter-period THEN stop too, except for a variable without quotes that is the value of the option
      that sets the period. There the shortest period is taken anyway (BR14.4).
      IF it is none THEN go on. The word stands for any number of things, none included.
      It is still a word: IF the rule takes no more things from words, because it has as many as it takes or finds
      its thing in an option, THEN BR4.9 gives unexpected-word. Alone it counts as naming enough things (BR4.11),
      because the command fails when it turns out to be empty and a thing is needed.
      This also holds after -- and for the value of an option.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR2.8, NFR5]
  - id: BR12.3
    statement: A quoted variable on its own can be an option until --
    category: validation
    applies_to: OpenWord
    trigger: before --, an open word that cannot add words and is not the value of an option
    logic: >
      IF it has no known start THEN it is a thing when worseOption is none, otherwise variable-as-option, naming it.
      IF its known start begins with - and has no = THEN variable-as-option whatever worseOption is, because it
      is an option that nobody can name.
      IF its known start begins with - and has a = THEN it is that option with an open value.
      IF its known start is anything else, or it comes after --, THEN it is a thing.
      ~ at the start of a word is a folder name and counts as a known start.
    violation: DON'T KNOW with variable-as-option, exit code 5
    source: [FR2.5, FR2.8]
  - id: BR12.4
    statement: The first question that stops the answer gives the reason
    category: policy
    applies_to: ThingResult.reason
    trigger: more than one problem in one word
    logic: >
      For each word from the left: can it add words (BR12.2), can it be an option (BR12.3), then BR4.5 to BR4.9.
      Then BR4.11, and only then the outcomes (BR14.1).
    violation: none
    replaces: the place of BR4.10 in BR4.12
    source: [NFR6]
  - id: BR12.5
    statement: An open value is judged by what the option does
    category: calculation
    applies_to: Option
    trigger: the value of an option is open and nothing has stopped the answer
    logic: >
      nothing: the answer stays. names-thing: it is an open name (BR13.1). sets-period: BR14.4.
      chooses-outcome: BR14.1. An option that selects the place shows a placeholder (BR13.4).
      The checks of BR4.5, BR4.6 and BR4.8 still apply to the option itself.
    violation: none
    source: [FR2.4, FR2.5]
  - id: BR12.6
    statement: Options may stand before the subcommand when their rule says so
    category: validation
    applies_to: Option
    trigger: the word after the tool starts with -
    logic: >
      Set aside every option directly after the tool that any rule of this tool allows there, with its value.
      Then find the rule by the words that are left (BR4.3).
      IF the tool has no rule at all THEN BR4.3 applies as before and gives no-rule.
      IF it has rules, but none allows the option there, THEN unknown-option, and the first line names the tool.
      IF the rule that is found does not know a set-aside option THEN unknown-option, as in BR4.5.
      An option with after-command counts as unknown there, and one with before-subcommand counts as unknown
      after the command name. Given once before and once after is given twice (BR4.6).
      An option between two words of the command name is not set aside, so no name fits.
    violation: DON'T KNOW with unknown-option or no-rule, exit code 5
    source: [FR2.1, FR2.2, FR2.3]

  # 13. Names
  - id: BR13.1
    statement: An open name keeps what is certain about it
    category: calculation
    applies_to: ThingName
    trigger: a thing whose word is open
    logic: >
      Take the patterns that some text could still fit, given the known start.
      IF there is none THEN value-not-accepted, naming the word.
      IF there is exactly one THEN the parts that lie completely in the known start are whole, the part in which it
      ends has a known start, and all later ones are open.
      IF there are several THEN no part is known.
      A word that can add words has no known part.
    violation: DON'T KNOW with value-not-accepted, exit code 5
    source: [FR2.4, FR2.5]
  - id: BR13.2
    statement: What cannot be copied becomes a placeholder
    category: calculation
    applies_to: Placeholder
    trigger: a command is filled in with a part that is not whole or is not a plain name
    logic: >
      The place keeps its name from the template, such as <bucket>. The other places are filled as before.
      So "x;reboot" and "$BUCKET" both show <bucket>. The answer does not change because of it.
    violation: none
    replaces: the plain-name part of BR4.10, and the stop in BR7.1
    source: [FR5.5]
  - id: BR13.3
    statement: A name that the AWS CLI would replace is an open name
    category: calculation
    applies_to: ThingName
    trigger: >
      a value that starts with file://, fileb://, http:// or https:// and would be copied into an aws command
    logic: >
      Nobody can see what the file or page holds. IF it names the thing THEN every part is open and no pattern is asked.
      Everywhere it is a placeholder, never the text itself.
    violation: none
    source: [FR5.5, FR2.4]
  - id: BR13.4
    statement: Options that select the place keep their position and hide what is not plain
    category: calculation
    applies_to: CommandTemplate
    trigger: a command in check, undo or note
    logic: >
      One with before-subcommand is put directly after the tool, all others at the end, each group in the order in
      which they were typed.
      IF its value is open or not a plain name THEN show <valueName>, or <name> without the leading dashes.
    violation: none
    replaces: the position in BR7.2
    source: [FR5.13, FR5.5]
  - id: BR13.5
    statement: A placeholder that is pasted unchanged runs nothing
    category: constraint
    applies_to: CommandTemplate
    trigger: the tests
    logic: >
      One command with a placeholder in the middle and one with a placeholder at the end are given to sh in an empty
      folder, in which the tool is replaced by a stand-in. The stand-in must not start and no file may appear.
    violation: the tests fail
    source: [FR5.5]

  # 14. What is true in every case
  - id: BR14.1
    statement: Every case that an open word allows is looked at
    category: calculation
    applies_to: Outcome
    trigger: a test of an outcome looks at an open word
    logic: >
      The cases of an option are its allowed words. Without a list, they are the values that the tests name and one
      that no test names.
      The cases of an open part are every start that a test names and that fits its known start, and one that no test
      names. Whether a thing is named has two cases when only a word that can add words may name it.
      For each combination, take the first outcome whose tests all hold (BR5.1).
      The outcomes found this way are the possible ones. IF there is only one THEN BR5.2 applies as before.
    violation: none
    source: [FR2.4]
  - id: BR14.2
    statement: Several possible outcomes give one answer only when it is true for all of them
    category: calculation
    applies_to: ThingResult.verdict
    trigger: more than one outcome is possible
    logic: >
      IF one of them is not-certain, or no outcome holds in some case, THEN variable-decides.
      IF all are the same form of NO THEN it is that NO.
      IF one is a NO and another is not, or they are two forms of NO, THEN variable-decides.
      IF one is only-if without a period and another has a period THEN variable-decides, because nothing says how
      long the first one lasts. A usual period does not change that.
      Otherwise the undo steps of all have to be the same, the condition of all that are only-if, and the usual
      period, which all have or none has. IF they are not THEN variable-decides.
      IF they are THEN it is IF when one of them is only-if, else UNTIL when one has a period, else YES.
      The part is the first open word, from the left, that a test looked at.
    violation: DON'T KNOW with variable-decides, exit code 5
    source: [FR2.4, NFR5]
  - id: BR14.3
    statement: The rows of several possible outcomes are put together
    category: calculation
    applies_to: ThingResult
    trigger: BR14.2 gave an answer
    logic: >
      Losses, checks, notes, claims and pages read of all possible outcomes are shown, in the order of the rule, each
      once. IF they do not agree on whether the undo was tried THEN it was not.
    violation: none
    source: [FR3.8, FR5.6]
  - id: BR14.4
    statement: An open period is the shortest that the vendor accepts
    category: calculation
    applies_to: Limit
    trigger: the value of the option that sets the period is open
    logic: >
      shortest = the lowest value of the range, longest = the highest. The limit is "at least".
      The first note names the variable (BR15.6).
    violation: none
    source: [FR2.4, FR4.10]
  - id: BR14.5
    statement: Limits of several possible outcomes become one
    category: calculation
    applies_to: Limit
    trigger: BR14.2 gave UNTIL or IF, and at least one possible outcome has a period
    logic: >
      A possible outcome without a period is a full one here, so it has no end at all (BR14.2).
      The shortest is the smallest of the shortest ones. The longest is the largest of the longest ones, and there is
      none when one of them has none, has no period or may start later.
      It is "at least" when the shortest ones differ, when one possible outcome has no period, or when each one is
      "at least" by itself.
      So a KMS key in "$KEY" keeps UNTIL 30 days after you run it, which is true for both kinds of key.
    violation: none
    source: [FR2.4, FR2.5, FR4.10]
  - id: BR14.6
    statement: No replacement gives a better answer
    category: policy
    applies_to: ThingResult.verdict
    trigger: the tests, for every shipped rule and every test rule
    logic: >
      Start from each command whose values the vendor accepts. A value that it refuses, such as 5 days for a KMS key,
      is no starting point: that command fails, and AC2.2.1 fixes the answer for a variable there.
      Replace each value and each name by a variable with and without
      quotes, by a list, a wildcard and braces, add each of them as a word of its own in every place, and add an
      unknown option. Do it without --ran, before the end, at the end and long after it.
      The verdict may never go up in the order NO, IF, UNTIL, YES, and a limit may never get longer.
      Turning into DON'T KNOW is allowed. DON'T KNOW stays DON'T KNOW, as NFR5.1 and NFR5.2 of U1 say.
    violation: the tests fail
    replaces: the test in BR5.3, by a stricter one
    source: [NFR5, FR3.7]
  - id: BR14.7
    statement: at least and mayStartLater are defined for every limit
    category: calculation
    applies_to: Limit
    trigger: a limit
    logic: >
      For one outcome, the limit is "at least" when its period comes from an open value, has a shortest length, or may
      start later. A fixed period and one from a value that is given are exact.
      For several, BR14.5 decides. For may-be-over the limit is always "at least", and for time-over never.
      mayStartLater is yes when every possible outcome has a period that is one known length, all these lengths are
      the same, and at least one may start later. Otherwise it is no.
      The first line for may-be-over takes the first of these that fits: the latest end is known, mayStartLater is
      yes, only the shortest period is known.
    violation: none
    source: [FR4.7, FR4.8, FR4.10]

  # 15. Conditions and time
  - id: BR15.1
    statement: The four kinds of condition have an order and a wording
    category: policy
    applies_to: ThingResult.condition
    trigger: IF
    logic: >
      The order is that of BR5.2. A setup, someone else and an early end use their wording as it is.
      For a part that is always lost it is "you can do without" and the wording of the loss.
      A loss that is not named in the first line stands only under lost.
    violation: none
    source: [FR3.3, FR3.5, FR4.9]
  - id: BR15.2
    statement: Something that can end the undo early is never a YES or UNTIL
    category: validation
    applies_to: Outcome
    trigger: the tests
    logic: >
      IF an outcome has an early-end condition THEN its way back is only-if, and it has a note with a command that
      shows the setting or the process.
    violation: the tests fail, so the rule cannot be merged
    source: [FR4.8, FR4.9]
  - id: BR15.3
    statement: A period without a documented shortest length is not a limit
    category: validation
    applies_to: Period
    trigger: the tests
    logic: >
      shortest is always more than zero. IF the documentation gives none, or a setting can switch the protection off,
      THEN the outcome has no period and its way back is only-if. A default that can be changed is a usual period.
      A usual period never stands under full.
    violation: the tests fail, so the rule cannot be merged
    source: [FR4.8]
  - id: BR15.4
    statement: A check that nothing can answer says so
    category: calculation
    applies_to: Check
    trigger: IF, and a check without a command
    logic: >
      Before the run it is "nothing can show this in advance", after the run "nothing can show this any more".
      IF no check of the outcome has a command THEN only the one for the moment is shown: the first without --ran, the
      second with it, and without the words "before you run it:".
      A check that shows only today's setting has "this shows the setting now, not when the command ran" under its
      command. An outcome whose first condition is a part that is lost needs no check.
    violation: none
    source: [FR5.3, FR5.2]
  - id: BR15.5
    statement: A limit that is only the shortest possible one ends in "it may be over"
    category: calculation
    applies_to: ThingResult.verdict
    trigger: a limit and --ran
    logic: >
      end = ranAt + shortest. latestEnd = ranAt + longest. When shortest and longest are equal and the period does not
      start later, this is BR6.2.
      IF now is before end THEN the answer stays.
      IF there is a longest period and now is at or after latestEnd THEN NO, time-over, with the longest period and
      its end, and no longer "at least".
      Otherwise DON'T KNOW, may-be-over. A period that may start later has no latestEnd, so it never becomes NO.
      The part is the open word that caused it, and there is none when the rule itself gives only a shortest period.
    violation: DON'T KNOW with may-be-over, exit code 5
    replaces: the part of BR6.2 about the end
    source: [FR4.6, FR4.7, FR4.10]
  - id: BR15.6
    statement: The note about an open period says what the vendor accepts
    category: calculation
    applies_to: Note
    trigger: BR14.4
    logic: >
      "<variable> is not known here." and then, before the end or without --ran, "<n> days is the shortest period
      <vendorName> accepts.", for may-be-over "<vendorName> accepts <n> to <m> days.", and for time-over
      "<m> days is the longest period <vendorName> accepts." The unit is that of the option.
    violation: none
    source: [FR2.4, FR4.8]
  - id: BR15.7
    statement: What may be over still shows the way back
    category: policy
    applies_to: ThingResult
    trigger: may-be-over
    logic: >
      Show undo steps, tried, notes and sources as before the end, and no check and no loss.
      The first line under undo is "try it now, it may still work:".
      IF it was an IF THEN a note says "even then, only if" and the condition.
      There is no safety line and no link, but the notice.
    violation: none
    replaces: the last sentence of BR5.4 for this reason, and BR9.8 for this reason
    source: [FR4.7, FR5.9]
  - id: BR15.8
    statement: A usual period only speaks in notes
    category: calculation
    applies_to: Note
    trigger: an outcome with a usual period
    logic: >
      Without --ran, notes with when-ran-missing. With --ran, before-usual-end until ranAt plus the usual period, and
      after-usual-end from that moment on. The answer, the exit code and the limit stay the same.
    violation: none
    source: [FR4.8]
  - id: BR15.9
    statement: Notes have a fixed order
    category: policy
    applies_to: Note
    trigger: more than one note
    logic: The open period, "even then, only if", the notes of the rule in its order, old quotes last
    violation: none
    source: [FR5.1, FR5.10]
  - id: BR15.10
    statement: The rule for KMS keys knows a period that starts later
    category: policy
    applies_to: Rule
    trigger: aws kms schedule-key-deletion with a key that starts with mrk-
    logic: See "Changes to the Shipped Rules" in functional-spec.md. It replaces the case-not-covered of BR11.2
    violation: none
    source: [FR4.8, FR4.10]

  # 16. Several things
  - id: BR16.1
    statement: Each thing gets its own result
    category: calculation
    applies_to: ThingResult
    trigger: a command that names more than one thing
    logic: >
      Decide each one by itself with the same options. The same name twice counts once.
      A problem in the words (BR4.5 to BR4.9, BR12.2, BR12.3) is about the whole command and gives one result.
    violation: none
    replaces: the part of BR4.10 about a second thing
    source: [FR2.6]
  - id: BR16.2
    statement: Results become one only when nothing but the names differs
    category: calculation
    applies_to: ThingResult
    trigger: more than one result
    logic: >
      Compare answer, reason, condition, limit, checks, undo steps, losses, notes, tried, sources, pages read and
      unknown facts, with the names of the things and the parts that fill commands left out.
      IF all are equal THEN join the things in the order of the command.
      Undo steps: all steps of the first thing, then those of the next. Checks: by moment, then by check, then by thing.
      Notes: by note, then by thing. An entry with the same text and the same command as an earlier one is left out.
      In the answer and in the JSON each entry keeps its own text and command. The text output prints a text once
      when the entry before it has the same one, with the commands under it.
    violation: none
    source: [FR2.6]
  - id: BR16.3
    statement: Losses name all things, or none
    category: calculation
    applies_to: Claim.wording
    trigger: a loss that names the thing
    logic: >
      One thing with a plain name: wording. Several, all with plain names: wordingForSeveral, joined as "a and b" or
      "a, b and c". Otherwise wordingWithoutName.
    violation: none
    replaces: BR5.5
    source: [FR5.5, FR2.6]
  - id: BR16.4
    statement: The worst result comes first
    category: calculation
    applies_to: Answer.results
    trigger: more than one result
    logic: >
      NO, DON'T KNOW, IF, UNTIL, YES. With the same answer, one with a limit comes before one without, then the one
      whose limit ends first, then "at least" before the exact one, then the order in the command.
      The first one gives the first line and the exit code.
    violation: none
    source: [FR2.6, FR6.1]
  - id: BR16.5
    statement: The first line names a thing only when that tells something
    category: policy
    applies_to: output
    trigger: more than one result
    logic: >
      IF the results have different first lines THEN the names of the first result stand in brackets at the end of the
      first line, joined as in BR16.3 and each cut as in BR9.4.
      IF all are the same THEN there is no name.
    violation: none
    source: [FR2.6, FR5.1]
  - id: BR16.6
    statement: Each result has a heading when there is more than one
    category: policy
    applies_to: output
    trigger: more than one result
    logic: >
      The heading is the names and a colon, at column 1 after an empty line. From the second result on, its own first
      line follows on the same line. Then come its rows, or the lines of a DON'T KNOW.
      The line about --ran and the notice come once, at the end. Only the first answer word is coloured.
    violation: none
    source: [FR2.6, FR5.1, FR5.9]

  # 17. JSON
  - id: BR17.1
    statement: --json changes the form and nothing else
    category: policy
    applies_to: Invocation
    trigger: --json
    logic: >
      It takes no value, may stand before or after the command, and is given at most once.
      Exit codes, streams, wrong usage and internal failures are the same as without it.
      The help and usage texts name it, as in mockups 7 and 8.
    violation: wrong usage, exit code 2
    replaces: the sentences about --json in BR1.4 and BR10.7
    source: [FR6.1, FR6.2, FR9.2]
  - id: BR17.2
    statement: The object has every field of C2, always and in the same order
    category: constraint
    applies_to: JsonAnswer
    trigger: --json
    logic: >
      Fields, types and the meaning of null are those of C2. format is 1.
      The table "Known, Unknown and Not Applicable" in C2 decides which fields are named in unknown.
      report is the link when any result has one in the text, and notice is the text when the text has it.
    violation: internal failure, exit code 1
    source: [FR6.2, FR6.4, FR6.5]
  - id: BR17.3
    statement: Text and JSON hold the same facts
    category: constraint
    applies_to: JsonAnswer
    trigger: the tests
    logic: >
      For every rule and every answer it can give, each command, loss, note, quote, page and date of the text is in the
      JSON. first_line is the first line of the text, joined.
      The safety line of a DON'T KNOW is a note. The command quotes are only in the JSON.
    violation: the tests fail
    source: [FR6.2, FR7.1]
  - id: BR17.4
    statement: reason tells every case apart
    category: constraint
    applies_to: JsonAnswer.reason
    trigger: every answer
    logic: >
      Only the values in C2 appear, and a test gives a command for each of them. not-yet no longer exists.
    violation: the tests fail
    source: [FR6.3]
  - id: BR17.5
    statement: The JSON is safe to print and to read
    category: validation
    applies_to: JsonAnswer
    trigger: text from the input
    logic: >
      UTF-8, indented by 2, one line break at the end, no colour, and < > & as they are.
      Every sign that BR9.4 hides in text is written as a JSON escape. Bytes that are not UTF-8 become U+FFFD.
      things and part are not cut. first_line is, like in the text.
    violation: the tests fail
    source: [FR5.12, FR6.2, NFR6]
  - id: BR17.6
    statement: Times in the JSON never promise more
    category: calculation
    applies_to: JsonResult
    trigger: a limit
    logic: >
      until and until_latest are cut to the second and always have an offset such as +09:00, also +00:00.
      seconds_left is rounded down, and is 0 for time-over and null for may-be-over.
      period_seconds is exact.
    violation: none
    source: [FR6.2, FR4.5]
  - id: BR17.7
    statement: The schema file describes every output
    category: constraint
    applies_to: AnswerSchema
    trigger: the tests
    logic: >
      The JSON of every answer of every shipped rule and test rule, and of every reason, fits the schema.
      A test also gives it objects with a missing field, a wrong type and an unknown answer, which must not fit.
    violation: the tests fail
    source: [FR6.2, FR6.5]

  # 18. The rule form
  - id: BR18.1
    statement: The check of a rule knows the new parts
    category: validation
    applies_to: Rule
    trigger: the tests
    logic: >
      Besides BR8.1: every constraint in entities.md of this unit, BR15.2 and BR15.3.
      An option-value test looks only at an option with chooses-outcome, and names a value that the option allows.
      Every template of a rule that carries an option over starts with the same tool.
      A thing that may be named more than once has wordingForSeveral and wordingWithoutName for each loss that names it.
      Each problem is found by a test with one broken rule.
    violation: the tests fail, so the rule cannot be merged
    source: [FR7.1, FR4.8, FR4.9]
  - id: BR18.2
    statement: Every part of the form is shown by a test rule
    category: policy
    applies_to: Rule
    trigger: the unit is done
    logic: >
      The test rules in functional-spec.md, together with those of U1, use every field and every choice of the form, and a test proves that none is
      left out. The quotes in the new places are in the list of BR8.2. Test rules never ship (BR8.3).
    violation: the unit is not done
    source: [FR7.1]
  - id: BR18.3
    statement: The answers of the first five rules stay
    category: constraint
    applies_to: Rule
    trigger: the tests
    logic: >
      The tests of U1 for one thing with a plain name stay as they are and pass. Only the cases under "What Changes for
      the First Five Commands" in functional-spec.md get a new expected answer.
    violation: the tests fail
    source: [FR7.4]
  - id: BR18.4
    statement: The shipped rules change only where the design says so
    category: constraint
    applies_to: Rule
    trigger: the unit is done
    logic: >
      The fields under "Changes to the Shipped Rules" in functional-spec.md get their new values, --
      for docker volume rm included. No other field of the five rules changes.
    violation: the unit is not done
    source: [FR2.5, FR7.1]
```

## Summary

| Group | Rules | About |
| --- | --- | --- |
| 12 | BR12.1 to BR12.6 | Variables, lists, wildcards, braces, and options before the subcommand |
| 13 | BR13.1 to BR13.5 | Names that are open or cannot be pasted |
| 14 | BR14.1 to BR14.7 | The best answer that is true in every case |
| 15 | BR15.1 to BR15.10 | The other kinds of condition and period |
| 16 | BR16.1 to BR16.6 | Several things |
| 17 | BR17.1 to BR17.7 | `--json` |
| 18 | BR18.1 to BR18.4 | The rule form, and what has to stay |
