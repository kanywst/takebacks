# Business Rules: `u1-first-answers`

What the first unit decides, and how. The data is in `entities.md`, and the order of the steps is in `functional-spec.md`. "Rule" in the text of a statement means a rule about a vendor's command, not one of the numbered rules here.

`Q1` to `Q7` are the answers in `functional-design-questions.md`.

```yaml
rules:
  # 1. The call
  - id: BR1.1
    statement: The command is one argument, or standard input when there is no argument
    category: validation
    applies_to: Invocation
    trigger: start
    logic: >
      IF there is a command argument THEN take it and do not read standard input.
      IF there is none and standard input is not a terminal THEN read it.
      IF there is none and standard input is a terminal THEN it is "no command given", at once.
      Own options may stand before or after the command.
    violation: wrong usage, exit code 2
    source: [FR1.1, FR1.2]
  - id: BR1.2
    statement: A command that is empty or only white space is wrong usage
    category: validation
    applies_to: Invocation
    trigger: start
    logic: IF the text has only spaces, tabs and line breaks THEN "no command given" with the usage message
    violation: wrong usage, exit code 2
    source: [FR1.2]
  - id: BR1.3
    statement: More than one argument is wrong usage and is explained as missing quotes
    category: validation
    applies_to: Invocation
    trigger: start
    logic: >
      IF more than one argument is left after own options and the value of --ran are taken out
      THEN say how many there are and to use single quotes.
      Unknown options count as arguments here, because they belong to the unquoted command.
    violation: wrong usage, exit code 2
    source: [FR1.2]
  - id: BR1.4
    statement: Own options are --ran, --help and --version, each at most once
    category: validation
    applies_to: Invocation
    trigger: start
    logic: >
      IF an argument is longer than one character, starts with - and is not an own option THEN "unknown option".
      IF an own option comes twice THEN "is given twice".
      --json is unknown until U3 adds it, and the help and usage texts of U1 do not name it.
    violation: wrong usage, exit code 2
    source: [FR1.9]
  - id: BR1.5
    statement: --help and --version work only by themselves
    category: validation
    applies_to: Invocation
    trigger: start
    logic: >
      IF one of them is the only argument THEN print its text with exit code 0.
      IF there is any other argument THEN "works only by itself".
      On standard input they are a command, and no rule knows them.
    violation: wrong usage, exit code 2
    source: [FR1.9, FR9.2]
  - id: BR1.6
    statement: The command is at most 64 KiB long
    category: constraint
    applies_to: Invocation
    trigger: start
    logic: IF the text has more than 65536 bytes THEN stop reading and say so. Exactly 65536 is allowed
    violation: wrong usage, exit code 2
    source: [FR1.7]
  - id: BR1.7
    statement: Only one problem of the call is reported, in a fixed order
    category: policy
    applies_to: Invocation
    trigger: more than one problem
    logic: >
      --help or --version not alone, unknown own option, own option twice or without a value,
      more than one argument, no command, too long, --ran that cannot be read or is not possible.
      With more than one argument, BR1.3 comes before the unknown option.
    violation: none
    source: [NFR6, FR1.9]
  - id: BR1.8
    statement: The exit code follows from the answer alone
    category: policy
    applies_to: Answer
    trigger: end
    logic: >
      YES and UNTIL give 0, IF gives 3, NO gives 4, DON'T KNOW gives 5.
      Wrong usage gives 2. An internal failure gives 1. Any value that is not set gives 1.
    violation: internal failure, exit code 1
    source: [FR6.1]
  - id: BR1.9
    statement: Answers go to standard output and problems to standard error, never both
    category: policy
    applies_to: Invocation
    trigger: end
    logic: >
      The whole output is built before the first character is written.
      IF writing it fails THEN it is an internal failure.
    violation: internal failure, exit code 1
    source: [FR5.11]
  - id: BR1.10
    statement: An internal failure is never shown as an answer
    category: policy
    applies_to: Invocation
    trigger: any unexpected failure in any step, also a crash, and standard input that cannot be read
    logic: >
      IF something fails that is not wrong usage THEN say what failed, that this is not an answer, and where to
      report it, with exit code 1. A crash must not end with a code that means something else
    violation: none
    source: [FR5.11, FR6.1]

  # 2. When it ran
  - id: BR2.1
    statement: --ran takes how long ago or a date and time
    category: validation
    applies_to: Question.ranAt
    trigger: --ran is given
    logic: >
      How long ago is days, hours and minutes in this order, each at most once and at least one of them,
      as whole numbers with d, h or m, together at most 36500 days. A day has 24 hours. 0m is now.
      A date and time is YYYY-MM-DDTHH:MM with optional seconds and an optional Z or offset +HH:MM or -HH:MM,
      from the year 1970 on.
      IF it is neither THEN "cannot read".
    violation: wrong usage with the accepted forms, exit code 2
    source: [FR4.1, FR4.2]
  - id: BR2.2
    statement: --ran VALUE and --ran=VALUE are the same
    category: validation
    applies_to: Invocation
    trigger: --ran is given
    logic: >
      IF there is no next argument, or the next argument starts with -, or the text after = is empty
      THEN "--ran needs a value".
    violation: wrong usage with the accepted forms, exit code 2
    source: [FR4.1, Q1]
  - id: BR2.3
    statement: A time in the future is wrong usage
    category: validation
    applies_to: Question.ranAt
    trigger: --ran is given
    logic: IF the moment is after now THEN "is in the future"
    violation: wrong usage with the accepted forms, exit code 2
    source: [FR4.2]
  - id: BR2.4
    statement: A date and time without an offset is local, and unclear ones are settled safely
    category: calculation
    applies_to: Question.ranAt
    trigger: a date and time without an offset
    logic: >
      IF the local time happens twice THEN take the earlier moment, because it leaves less time.
      IF it does not exist THEN it is wrong usage, and the message shows the same time with an offset.
    violation: wrong usage, exit code 2
    source: [FR4.1, FR4.2]

  # 3. Reading the command text
  - id: BR3.1
    statement: The text is split by the quoting rules of a POSIX shell
    category: calculation
    applies_to: ParsedCommand
    trigger: every command
    logic: >
      Spaces, tabs and line breaks separate words. Single quotes keep everything.
      Double quotes keep everything except $, ` and a backslash before $, `, ", \ or a line break.
      A backslash outside quotes keeps the next character. A backslash at the end of a line joins the lines.
      Quoted and unquoted pieces that touch are one word, and empty quotes are an empty word.
    violation: none
    source: [FR1.3, Q2]
  - id: BR3.2
    statement: What the shell could still change is marked and never expanded
    category: calculation
    applies_to: WordPart
    trigger: a character with a special meaning
    logic: >
      Outside single quotes, $NAME, ${...} and $ with a digit or one of ? # $ ! - are a variable.
      $@, $* and a ${...} with [@] or [*] are a list.
      Without quotes, *, ? and [ are a wildcard, { and } are braces, and ~ at the start of a word is home.
      A $ with nothing after it that fits is plain text.
    violation: none
    source: [FR1.3, FR1.8]
  - id: BR3.3
    statement: Text that is not one plain command is refused by name
    category: validation
    applies_to: ParsedCommand
    trigger: shell syntax without quotes, and command substitution also in double quotes
    logic: >
      && || ; or a line break with more after it: several-commands.
      | or |&: pipe. < > >> << <<< <( >( or &>, also after a number: redirect.
      A single &: background-job. $( or `: command-substitution, also inside ${...}.
      The first word is for, while, until or select: loop.
      One or more NAME=value in front of the command: assignment-before.
      A quote that is not closed: unclosed-quote.
      The first word is another reserved word (if, case, function, time, coproc, !, {, [[), or there is
      ( ) $(( $' $" ;; or a # at the start of a word, a ${ that is not closed, a backslash
      as the very last character, or no word at all: other-shell-syntax.
      A ; or line break with only white space after it is ignored, and so are line breaks before the first word.
      When two signs start at the same place, the longer one counts, so $(( is other-shell-syntax and not $(.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR1.3, FR1.5]
  - id: BR3.4
    statement: The first of these from the left is named
    category: policy
    applies_to: ParsedCommand
    trigger: more than one piece of shell syntax
    logic: IF several apply THEN the one that starts furthest left is taken. An unclosed quote starts at its quote
    violation: none
    source: [NFR6, Q6]
  - id: BR3.5
    statement: The reader splits words as a real sh does
    category: policy
    applies_to: ParsedCommand
    trigger: the tests
    logic: >
      A fixed list of harmless texts with every kind of quoting, joined lines and empty words is split by the reader
      and by sh, which only prints its arguments. The words have to be the same.
      Only this test starts sh. The program itself never does.
    violation: the tests fail
    source: [FR1.3, Q2]

  # 4. Matching the words to a rule
  - id: BR4.1
    statement: One leading sudo is ignored, but only for a command that acts on this computer
    category: validation
    applies_to: Word
    trigger: the first word is sudo
    logic: >
      IF the next word is sudo THEN sudo-twice. IF it starts with - THEN sudo-option.
      IF it sets a variable THEN assignment-before.
      Otherwise go on with the next word. IF the rule that is found acts online THEN sudo-other-account,
      before any option is looked at. sudo alone is a command without a rule.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR1.4]
  - id: BR4.2
    statement: The command itself has to be a plain word without a path
    category: validation
    applies_to: Word
    trigger: the first word after sudo
    logic: >
      IF it has a variable or a list THEN command-in-variable. IF it has a wildcard, braces or home THEN not-yet.
      IF it has a / THEN other-program.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR1.6, FR2.4]
  - id: BR4.3
    statement: The words after the tool have to be the name of a rule
    category: validation
    applies_to: Rule
    trigger: the command word is plain
    logic: >
      IF the tool has no rule THEN no-rule.
      IF the word after the tool starts with - and the tool has rules THEN not-yet, naming that word.
      Take the rule with the longest name that the words start with, comparing word by word.
      IF the comparison reaches a word that is not literal, while the words before it still fit the start of a
      longer rule name, THEN not-yet, naming that word. So docker "$X" is not-yet and docker ps "$X" is no-rule.
      IF there is no such rule THEN no-rule.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR2.7]
  - id: BR4.4
    statement: The message for a missing rule names the command, not its arguments
    category: calculation
    applies_to: ThingResult.part
    trigger: no-rule
    logic: >
      Take the first word, then more words as long as they are literal and do not start with -,
      up to 2 words, or up to the number of words in the longest name among the rules of that tool.
    violation: none
    source: [FR2.7]
  - id: BR4.5
    statement: Every option has to be one that the rule lists
    category: validation
    applies_to: Option
    trigger: a word after the name that starts with - and is longer than one character
    logic: >
      Compare the word, up to a =, with every spelling. Only a complete spelling counts.
      IF none fits THEN unknown-option, naming the option without its value.
      IF an option without a value is written with = THEN unknown-option, naming the whole word.
      IF the rule allows joined short options THEN -ab is read as -a -b.
    violation: DON'T KNOW with unknown-option, exit code 5
    source: [FR2.1, FR2.2, FR2.3]
  - id: BR4.6
    statement: An option given twice is not judged
    category: validation
    applies_to: Option
    trigger: the same option again, also in another spelling
    logic: IF an option comes a second time THEN repeated-option, naming the second spelling
    violation: DON'T KNOW with repeated-option, exit code 5
    source: [FR2.3]
  - id: BR4.7
    statement: The value of an option is the text after = or the next word
    category: validation
    applies_to: Option
    trigger: an option that takes a value
    logic: >
      IF there is no next word, or it starts with -, or the value is empty THEN incomplete, naming the option.
      IF the rule lists allowed values and this is none of them THEN value-not-accepted, naming the value.
      A whole number has only digits and no leading zero.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR2.2, FR2.4]
  - id: BR4.8
    statement: An option that selects the place and cannot be carried over stops the answer
    category: validation
    applies_to: Option
    trigger: an option with selectsPlace yes and carriedOver no
    logic: IF it is given THEN place-option, naming the option
    violation: DON'T KNOW with place-option, exit code 5
    source: [FR5.13, Q5]
  - id: BR4.9
    statement: Every other word has to be a thing that the command takes
    category: validation
    applies_to: ThingSource
    trigger: a word after the name that is not an option or its value
    logic: >
      IF the rule takes no things from words, or already has as many as it takes THEN unexpected-word,
      with the text of the command up to it.
      IF no pattern fits the word THEN value-not-accepted, naming the word.
      -- ends the options IF the rule supports it, and is an unexpected-word otherwise.
      The same pattern check applies to a thing taken from the value of an option.
    violation: DON'T KNOW with that reason, exit code 5
    source: [FR2.9, FR2.1]
  - id: BR4.10
    statement: What only U3 can judge gives DON'T KNOW and says so
    category: policy
    applies_to: Word
    trigger: a word after the tool that U1 cannot judge exactly
    logic: >
      IF a word is not literal THEN not-yet, naming that word, before anything else is asked about it.
      IF a second thing comes and the rule allows it THEN not-yet, naming the second one.
      IF a thing, or the value of an option that selects the place, is not a plain name THEN not-yet, naming it,
      after the pattern check.
    violation: DON'T KNOW with not-yet, exit code 5
    source: [FR2.4, FR2.6, FR5.5]
  - id: BR4.11
    statement: What the command needs has to be there
    category: validation
    applies_to: ThingSource
    trigger: the last word has been matched
    logic: >
      IF fewer things are named than the rule needs THEN incomplete. It names the option for a thing from an option,
      and the kind of thing for one from the words.
    violation: DON'T KNOW with incomplete, exit code 5
    source: [FR2.1]
  - id: BR4.12
    statement: Words are judged from left to right, and the first problem is named
    category: policy
    applies_to: ThingResult.reason
    trigger: more than one problem
    logic: Shell syntax first (BR3.4), then BR4.1 to BR4.10 word by word from the left, then BR4.11, then BR5.1
    violation: none
    source: [NFR6, Q6]

  # 5. Deciding
  - id: BR5.1
    statement: The first outcome whose tests all hold is taken
    category: calculation
    applies_to: Outcome
    trigger: every word was matched
    logic: IF none holds, or the one that holds is not-certain THEN case-not-covered, naming the thing
    violation: DON'T KNOW with case-not-covered, exit code 5
    source: [FR3.7, FR7.1]
  - id: BR5.2
    statement: The answer follows from the outcome
    category: calculation
    applies_to: ThingResult.verdict
    trigger: an outcome was chosen
    logic: >
      full without a period: YES, no-fixed-end. full with a period: UNTIL, time-limit.
      only-if: IF, with the reason and the wording of its first condition in this order:
      setup-condition (depends-on-setup), someone-else-condition (depends-on-someone-else),
      early-end-condition (can-end-early), loss that always applies (part-is-lost).
      documented: NO, documented. not-mentioned: NO, not-mentioned. only-a-chance: NO, only-a-chance.
      A time limit that is over turns UNTIL and IF into NO, time-over.
    violation: none
    source: [FR3.1, FR3.2, FR3.3, FR3.6, FR4.6]
  - id: BR5.3
    statement: Nothing makes an answer better
    category: policy
    applies_to: ThingResult.verdict
    trigger: every step that changes an answer
    logic: >
      A step may only keep the answer or replace it with DON'T KNOW or, when the time is over, with NO.
      IF nothing was decided THEN it is DON'T KNOW.
      A test over the whole catalogue adds an unknown option, replaces each value by a variable and adds a
      variable without quotes. After that, no answer may be better than before.
    violation: the tests fail
    source: [FR3.7, NFR5]
  - id: BR5.4
    statement: Losses, sources and notes appear only when they apply
    category: calculation
    applies_to: Claim, Note
    trigger: an outcome was chosen
    logic: >
      always: shown. until-over: shown unless the reason is time-over. when-over: shown only for time-over.
      if-condition-fails: shown for IF. when-ran-missing: shown only without --ran.
      A loss is shown under lost only for IF and NO.
      Every claim that applies is shown in source, in the order of the rule. Claims with the same heading share
      one block, and the same quote stands in it once.
      A DON'T KNOW shows none of them.
    violation: none
    source: [FR3.8, FR5.6]
  - id: BR5.5
    statement: A loss is worded for what the command names
    category: calculation
    applies_to: Claim.wording
    trigger: a loss that names the thing
    logic: IF one plain name is known THEN use wording with the name. IF none is named THEN use wordingWithoutName
    violation: none
    source: [FR5.5]
  - id: BR5.6
    statement: Checks match the moment
    category: calculation
    applies_to: Check
    trigger: IF
    logic: >
      Without --ran, show the checks for before the run and those for after it.
      With --ran, show only those for after it.
    violation: none
    source: [FR5.2, FR5.3]

  # 6. Time
  - id: BR6.1
    statement: The period is fixed or comes from an option
    category: calculation
    applies_to: Limit.period
    trigger: an outcome with a period
    logic: IF the option is given THEN its value times its unit, otherwise the default of the option. A day has 24 hours
    violation: none
    source: [FR4.1, FR4.4]
  - id: BR6.2
    statement: The end is the run plus the period
    category: calculation
    applies_to: Limit.end
    trigger: a period and --ran
    logic: >
      end = ranAt + period, and left = end - now. IF now is at or after the end THEN time-over, without undo steps.
      Without --ran there is no end, only the period.
    violation: none
    source: [FR4.3, FR4.4, FR4.6]
  - id: BR6.3
    statement: Times are rounded so that they never promise more
    category: calculation
    applies_to: Limit
    trigger: a time is printed
    logic: >
      The end is shown in local time with the offset that applies then, cut to the minute.
      The time left and the time ago are shown in their two largest units of days, hours and minutes, rounded down.
      A second unit of zero is left out. Under one minute it is "less than 1 minute left" or "just now".
      The period is shown in the largest unit that is exact.
    violation: none
    source: [FR4.3, FR4.5]
  - id: BR6.4
    statement: Old quotes are named
    category: policy
    applies_to: Evidence, PageRead
    trigger: a rule gave the answer
    logic: >
      IF any quote or page read behind the output, a command quote included, was checked more than 180 days before
      today's local date THEN the last note says so. The answer and the exit code stay.
    violation: none
    source: [FR5.10]

  # 7. Commands that people paste
  - id: BR7.1
    statement: Only plain names are copied into a command
    category: validation
    applies_to: Placeholder
    trigger: a command is filled in
    logic: >
      A plain name is literal and not empty, has only the letters A to Z and a to z, digits and . _ - / : @
      and does not start with -.
      IF anything else would be copied THEN there is no command. In U1, BR4.10 has already stopped the answer.
    violation: internal failure, exit code 1
    source: [FR5.5]
  - id: BR7.2
    statement: Options that select the place go into every command
    category: calculation
    applies_to: CommandTemplate
    trigger: a command in check, undo or note
    logic: Add each one that was given to the end, as name, space and value, in the order in which they were typed
    violation: none
    source: [FR5.13]
  - id: BR7.3
    statement: What the person has to find stays a placeholder
    category: calculation
    applies_to: Placeholder
    trigger: a placeholder that is filled by the person
    logic: Keep it as <words-joined-by-hyphens>
    violation: none
    source: [FR5.4, FR5.5]
  - id: BR7.4
    statement: Undo steps are complete and in order
    category: policy
    applies_to: UndoStep
    trigger: YES, UNTIL or IF
    logic: Show every step in the order of the rule, one command per line, each filled in by itself
    violation: none
    source: [FR5.4]

  # 8. Rules and their evidence
  - id: BR8.1
    statement: A rule with something missing cannot ship
    category: validation
    applies_to: Rule
    trigger: the tests
    logic: >
      Every field that entities.md requires is set, and every choice is not "not set".
      Every quote has a page and a date, and no date is in the future.
      Names are unique, and every reference to an option or a pattern part exists.
      Every placeholder in a command is listed, and the other way round.
      Commands of checks and notes only read, and have a quote about their output.
      There is no loss that always applies under full. A range stands only at the option.
      The first word of commandName is vendorTool.
      The last outcome has no tests, or the rule accepts that other cases give case-not-covered.
    violation: the tests fail, so it cannot be merged
    source: [FR7.1, FR7.2]
  - id: BR8.2
    statement: One list has every quote and every page read
    category: constraint
    applies_to: Evidence, PageRead
    trigger: the list is asked for
    logic: >
      Quotes of claims, of steps by hand, of commands and of their output are in it, each with its rule and what it
      supports. The pages read are in a list of their own.
    violation: the tests fail
    source: [FR8.1]
  - id: BR8.3
    statement: Test rules never ship
    category: constraint
    applies_to: Rule
    trigger: the tests
    logic: The shipped catalogue has exactly the five commands of BR11.1 to BR11.5. Test rules are handed over as another catalogue
    violation: the tests fail
    source: [FR7.4]
  - id: BR8.4
    statement: Every shipped rule has the tests of the checklist
    category: policy
    applies_to: Rule
    trigger: a rule is added
    logic: >
      Each answer it can give, an unknown option, a value replaced by a variable, an added variable without quotes,
      and for a time limit one minute before the end, at the end and one minute after it.
    violation: it is not merged
    source: [FR7.1, NFR5]
  - id: BR8.5
    statement: docs/sources.md has every new quote of the slice
    category: policy
    applies_to: Evidence
    trigger: the slice is done
    logic: Add gh repo archive with its quote and page, and gh repo unarchive as its undo
    violation: the slice is not done
    source: [FR7.4]

  # 9. The text output
  - id: BR9.1
    statement: The first line has a fixed form for each reason
    category: policy
    applies_to: ThingResult
    trigger: every answer
    logic: The forms are in "First Lines" in functional-spec.md. It starts with exactly one of the five answers
    violation: internal failure, exit code 1
    source: [FR5.1, FR3.4]
  - id: BR9.2
    statement: Rows come in a fixed order, and empty ones are left out
    category: policy
    applies_to: ThingResult
    trigger: an answer from a rule
    logic: check, undo, lost, note, tried, source. Labels start at column 3 and text at column 11
    violation: none
    source: [FR5.1]
  - id: BR9.3
    statement: Lines fit in 80 columns, except commands and links
    category: constraint
    applies_to: output
    trigger: every output
    logic: >
      Text is broken between words. A first line that is too long goes on with an indent of 2.
      A command or a link is never broken and stands on its own line. A character outside ASCII counts as 2 columns.
    violation: the tests fail
    source: [FR5.1, NFR7]
  - id: BR9.4
    statement: Text from the input is made safe before it is printed
    category: validation
    applies_to: output
    trigger: a part of the input is repeated, also in an error message
    logic: >
      Control characters, U+007F to U+009F, characters that change the direction of text, that cannot be seen or that
      break lines become \x1b or \u202e and the like. Bytes that are not UTF-8 become \xff and the like.
      Then a part that is repeated in the first line, under lost or in an error message is cut after 40 columns,
      with ... at the end, never inside such a sign.
      A command under check, undo or note is never cut. It has the whole name, however long.
      Tests use the ARN of a KMS key and a long S3 key and expect the full name in every command.
    violation: the tests fail
    source: [FR5.12]
  - id: BR9.5
    statement: source shows each claim with its quote, page and date
    category: policy
    applies_to: Claim, Evidence, PageRead
    trigger: an answer from a rule
    logic: >
      Heading, quote in double quotes, page and "checked <date>" for each quote, with an empty line between blocks.
      not-mentioned ends with "pages read, none mentions a way back without a backup:" and each page with "read <date>".
      Command quotes are not shown.
    violation: none
    source: [FR5.6, FR5.7]
  - id: BR9.6
    statement: tried says what was done
    category: policy
    applies_to: Tried
    trigger: undo steps are shown
    logic: '"yes, on <date> with <tool and version>", "no, not on a real account" or "no"'
    violation: none
    source: [FR5.8]
  - id: BR9.7
    statement: The lines at the end depend on what is shown
    category: policy
    applies_to: output
    trigger: every answer
    logic: >
      IF there is a limit and no --ran THEN "Already ran it? Add --ran 2h to see the time left."
      IF a source or an undo step is shown THEN the notice, always last. Each has an empty line before it.
    violation: none
    source: [FR4.4, FR5.9]
  - id: BR9.8
    statement: A DON'T KNOW says that it does not mean safe, and links to reports when a rule may be at fault
    category: policy
    applies_to: output
    trigger: DON'T KNOW
    logic: >
      Always "This does not mean it is safe. Check the documentation before you run it."
      no-rule: also the link for a missing rule.
      unknown-option, unexpected-word, place-option and case-not-covered: also the link for a wrong rule.
    violation: none
    source: [FR2.7, FR3.7]
  - id: BR9.9
    statement: Colour is only decoration
    category: policy
    applies_to: output
    trigger: an answer
    logic: >
      Only the answer word is coloured, and only when standard output is a terminal, NO_COLOR is not set or is empty,
      and TERM is not dumb. Help and errors have no colour.
    violation: none
    source: [NFR7]

  # 10. Promises about the program
  - id: BR10.1
    statement: The program touches nothing
    category: constraint
    applies_to: the program
    trigger: every run
    logic: >
      It starts no program, opens no connection, reads no credentials, writes no file and logs nothing.
      Besides standard input, it reads only the time zone data of the system. What the system itself reads
      to start a program does not count
    violation: the tests fail
    source: [FR1.8, NFR2, NFR3]
  - id: BR10.2
    statement: No input makes it crash
    category: constraint
    applies_to: the program
    trigger: 60 seconds of random input in each run of the checks
    logic: It always ends with an answer, and text that BR3.3 refuses never gives exit code 0
    violation: the checks fail
    source: [NFR4]
  - id: BR10.3
    statement: The same input gives the same output
    category: constraint
    applies_to: the program
    trigger: every run
    logic: The output depends only on input, time, time zone, version, and the three things of BR9.9
    violation: the tests fail
    source: [NFR6]
  - id: BR10.4
    statement: An answer comes within 200 ms
    category: constraint
    applies_to: the program
    trigger: 100 runs on the Linux runner
    logic: At least 95 of them take 200 ms or less
    violation: the checks fail
    source: [NFR1]
  - id: BR10.5
    statement: A change is merged only when its checks pass on Linux and macOS
    category: policy
    applies_to: pull requests
    trigger: a pull request
    logic: IF one check fails on either system THEN the merge is blocked. The setting is switched on after the maintainer's go
    violation: no merge
    source: [NFR8, NFR9]
  - id: BR10.6
    statement: The slice is approved before other rules are written
    category: policy
    applies_to: the unit
    trigger: the unit is built
    logic: The built program gives the answer and exit code of the demo table in bolt-plan.md, and the maintainer approves it
    violation: no other unit starts
    source: [FR7.4]
  - id: BR10.7
    statement: Help and version have a fixed text
    category: policy
    applies_to: Invocation
    trigger: --help or --version alone
    logic: >
      Help is mockup 8 without the two places that name --json. It shows every option and exit code.
      The version is the tag without v, or devel for a build without a tag.
    violation: none
    source: [FR9.2]

  # 11. The five commands
  - id: BR11.1
    statement: gh repo archive can be undone, with no fixed end
    category: policy
    applies_to: Rule
    trigger: the command is asked about
    logic: See "The Five Rules" in functional-spec.md
    violation: none
    source: [FR7.4, FR3.1]
  - id: BR11.2
    statement: aws kms schedule-key-deletion can be undone until its waiting period ends
    category: policy
    applies_to: Rule
    trigger: the command is asked about
    logic: >
      7 to 30 days, 30 when not given. A key that starts with mrk- gives case-not-covered.
      Details in "The Five Rules" in functional-spec.md
    violation: none
    source: [FR7.4, FR3.2, Q3, Q4]
  - id: BR11.3
    statement: aws s3 rm can be undone if versioning was on
    category: policy
    applies_to: Rule
    trigger: the command is asked about
    logic: See "The Five Rules" in functional-spec.md
    violation: none
    source: [FR7.4, FR3.3, FR4.9, Q5]
  - id: BR11.4
    statement: aws sqs purge-queue cannot be undone, as the documentation says
    category: policy
    applies_to: Rule
    trigger: the command is asked about
    logic: See "The Five Rules" in functional-spec.md
    violation: none
    source: [FR7.4, FR3.6]
  - id: BR11.5
    statement: docker volume rm has no way back that the documentation mentions
    category: policy
    applies_to: Rule
    trigger: the command is asked about
    logic: See "The Five Rules" in functional-spec.md
    violation: none
    source: [FR7.4, FR3.6]
```

## Summary

| Group | Rules | About |
| --- | --- | --- |
| 1 | BR1.1 to BR1.10 | How the tool is called, exit codes, failures |
| 2 | BR2.1 to BR2.4 | Reading `--ran` |
| 3 | BR3.1 to BR3.5 | Splitting the text and refusing what is not one plain command |
| 4 | BR4.1 to BR4.12 | Matching words to a rule, its options and its things |
| 5 | BR5.1 to BR5.6 | Which answer, and that it never gets better |
| 6 | BR6.1 to BR6.4 | Periods, ends, rounding, old quotes |
| 7 | BR7.1 to BR7.4 | Commands that are safe to paste |
| 8 | BR8.1 to BR8.5 | When a rule is complete |
| 9 | BR9.1 to BR9.9 | The text output |
| 10 | BR10.1 to BR10.7 | What holds for the program as a whole |
| 11 | BR11.1 to BR11.5 | The five commands |
