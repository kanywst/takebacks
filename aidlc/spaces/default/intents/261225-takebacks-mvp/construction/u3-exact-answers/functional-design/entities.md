# Entities: `u3-exact-answers`

What this unit adds to the data of `u1-first-answers`. Every entity and field of U1's `entities.md` that is not named here stays as it is. Names follow C2, C3 and C4 in `contract-summary.md`. "Not set" stays the first value of every choice and never counts as an answer.

```yaml
entities:
  # Rule form
  - name: Rule
    owner: RuleCatalogue
    change: extended
    attributes:
      - {name: vendorName, type: text, required: true, constraints: 'new. How a person writes the vendor, such as AWS, GitHub or Docker. Used in notes about a range'}
      - {name: worseOption, type: choice, required: true, allowed: [none, exists, not-known, shorter-period], constraints: 'shorter-period is new. It means that the option that sets the period is the only one that can make the answer worse'}
    constraints:
      - shorter-period needs an option with the effect sets-period

  - name: Option
    owner: RuleCatalogue
    change: extended
    attributes:
      - {name: position, type: choice, required: true, allowed: [after-command, before-subcommand, anywhere]}
      - {name: valueName, type: text, required: 'when carriedOver is yes and the name does not start with --', constraints: 'new. The words for a placeholder, such as folder for git -C. Otherwise the name without its leading dashes is used'}
    constraints:
      - before-subcommand means directly after the tool. anywhere means there, or after the whole command name
      - Two rules of one tool that know the same spelling agree on its position and on whether it takes a value

  - name: Outcome
    owner: RuleCatalogue
    change: extended
    attributes:
      - {name: period, type: Period, required: false}
      - {name: usualPeriod, type: length of time, required: false, constraints: 'new. Longer than zero. It is never a limit'}
      - {name: checks, type: list of Check, required: 'for only-if, unless its first condition is a loss that always applies'}
    constraints:
      - An outcome has a period or a usualPeriod, never both

  - name: Period
    owner: RuleCatalogue
    change: extended
    attributes:
      - {name: fixed, type: length of time, required: false}
      - {name: optionName, type: text, required: false, references: Option.name}
      - {name: shortest, type: length of time, required: false, constraints: new}
      - {name: longest, type: length of time, required: false, constraints: 'new. Longer than shortest. Missing means that no longest period is documented'}
      - {name: mayStartLater, type: yes/no, default: no, constraints: 'new. The period can start after the command ran'}
    constraints:
      - Exactly one of fixed, optionName and shortest is set
      - longest is set only together with shortest

  - name: Check
    owner: RuleCatalogue
    change: extended
    attributes:
      - {name: text, type: text, required: only when there is a command, constraints: 'without a command the text is fixed, see BR15.4'}

  - name: Note
    owner: RuleCatalogue
    change: extended
    attributes:
      - {name: shownWhen, type: choice, required: true, allowed: [always, when-ran-missing, until-over, when-over, before-usual-end, after-usual-end]}
    constraints:
      - before-usual-end and after-usual-end need a usualPeriod in the outcome

  # Matching
  - name: OpenWord
    owner: AnswerEngine
    change: new
    description: What is known about a word that a shell could still change, or about a name that the tool itself would replace
    attributes:
      - {name: typed, type: text, required: true, constraints: as typed}
      - {name: shownAs, type: text, required: true, constraints: 'typed without its outer double quotes'}
      - {name: knownStart, type: text, required: true, constraints: 'the plain text before the first piece that is not plain. May be empty'}
      - {name: mayAddWords, type: yes/no, required: true, constraints: 'yes for a list, and for a variable, a wildcard or braces without quotes'}
      - {name: cause, type: Reason, required: when mayAddWords is yes, allowed: [unquoted-variable, list-variable, wildcard, braces]}

  - name: ThingName
    owner: AnswerEngine
    change: new
    description: One thing that the command names, split by the pattern of the rule
    attributes:
      - {name: typed, type: text, required: true}
      - {name: parts, type: list of NamePart, required: true, constraints: 'includes the whole thing as the part *'}
      - {name: open, type: OpenWord, required: false}

  - name: NamePart
    owner: AnswerEngine
    change: new
    attributes:
      - {name: name, type: text, required: true, unique: within the thing}
      - {name: knownText, type: text, required: true, constraints: 'the whole text, or only its start when isWhole is no'}
      - {name: isWhole, type: yes/no, required: true}
    constraints:
      - It is copied into a command only when isWhole is yes, it is a plain name, and the tool takes it as it is

  # Answer
  - name: Answer
    owner: AnswerEngine
    change: extended
    attributes:
      - {name: results, type: list of ThingResult, required: true, min: 1, constraints: 'worst first. Now more than one is possible'}

  - name: ThingResult
    owner: AnswerEngine
    change: extended
    attributes:
      - {name: things, type: list of text, required: true, constraints: 'as typed, in the order of the command, each once'}
      - {name: reason, type: Reason, required: true, constraints: 'not-yet is gone. New: variable-decides, unquoted-variable, list-variable, wildcard, braces, variable-as-option, may-be-over'}
      - {name: part, type: text, required: false, constraints: 'also for may-be-over, when a variable is the cause'}

  - name: Limit
    owner: AnswerEngine
    change: extended
    attributes:
      - {name: period, type: length of time, required: true, constraints: 'the shortest one, except for time-over, where it is the longest'}
      - {name: atLeast, type: yes/no, required: true}
      - {name: mayStartLater, type: yes/no, required: true}
      - {name: end, type: moment, required: when ranAt is given}
      - {name: latestEnd, type: moment, required: 'only for may-be-over with a documented longest period'}
      - {name: left, type: length of time, required: when ranAt is given}

  # Call and output
  - name: Invocation
    owner: CommandLine
    change: extended
    attributes:
      - {name: json, type: yes/no, default: no, constraints: 'new, from --json'}

  - name: JsonAnswer
    owner: Presenter
    change: new
    description: The object that --json prints. Its fields, their order and their types are those of C2, format 1
    attributes:
      - {name: format, type: number, required: true, constraints: always 1}
      - {name: answer, type: text, required: true, allowed: ['YES', 'UNTIL', 'IF', 'NO', "DON'T KNOW"]}
      - {name: reason, type: Reason, required: true, constraints: of the first result}
      - {name: part, type: text or null, required: true, constraints: of the first result}
      - {name: first_line, type: text, required: true, constraints: 'the first line of the text output, not broken'}
      - {name: results, type: list of JsonResult, required: true, min: 1}
      - {name: report, type: link or null, required: true}
      - {name: notice, type: text or null, required: true}

  - name: JsonResult
    owner: Presenter
    change: new
    description: One ThingResult. The 21 fields of "result" in C2, all always present
    constraints:
      - A field that applies but is not known is null and named in unknown
      - A field that does not apply is null and not named there

  - name: AnswerSchema
    owner: Presenter
    change: new
    description: The schema of C2 as a JSON Schema file in the repository
    constraints:
      - 'checks, step and note stand under $defs, where the references of C2 point. The listing in C2 shows them one level too high'

relationships:
  - {from: Answer, to: ThingResult, cardinality: 1 to many}
  - {from: ThingResult, to: ThingName, cardinality: 0 or 1 to many}
  - {from: ThingResult, to: Outcome, cardinality: many to many, note: 'several when a variable leaves open which one applies'}
  - {from: ThingName, to: NamePart, cardinality: 1 to many}
  - {from: ThingName, to: OpenWord, cardinality: 1 to 0 or 1}
  - {from: ThingResult, to: Limit, cardinality: 1 to 0 or 1}
  - {from: JsonAnswer, to: JsonResult, cardinality: 1 to many}
  - {from: JsonResult, to: ThingResult, cardinality: 1 to 1}
  - {from: AnswerSchema, to: JsonAnswer, cardinality: 1 to many, note: describes}
```

## Summary

| Group | Entities | In one sentence |
| --- | --- | --- |
| Rule form | Rule, Option, Outcome, Period, Check, Note | The rest of C3, so later rules need no new logic |
| Matching | OpenWord, ThingName, NamePart | What is still certain about a word that nobody can read to the end |
| Answer | Answer, ThingResult, Limit | Several results, and limits that are only the shortest possible |
| Output | Invocation, JsonAnswer, JsonResult, AnswerSchema | The same answer for programs |

## Differences From the Contract

C3 says that U3 changes no name. It changes none, but it adds four things that the approved text needs and C3 cannot express.

| Addition | Why |
| --- | --- |
| `worseOption` has the value `shorter-period` | FR2.8 stops at a variable without quotes when an option could make the answer worse. Mockup 1c and the demo of Bolt 3 still want `UNTIL at least 7 days` for `$DAYS` without quotes. That is right only when a shorter period is the worst that can be added |
| `Rule.vendorName` | The note says "the shortest period AWS accepts", and the tool is called `aws` |
| `Option.valueName` | `git -C "$DIR"` needs a placeholder, and `<C>` says nothing |
| `Limit.mayStartLater` | The first line has to say why a known period may not be over |

`usualPeriod` is a length and not a whole `Period`, because none of the other fields of a period has a meaning for it.
