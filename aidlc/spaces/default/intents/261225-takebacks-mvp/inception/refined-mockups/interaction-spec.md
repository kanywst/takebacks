# Interaction Specification

Built on `mockups.md` (the samples, numbered 1 to 9), `requirements.md`, `stories.md` and `user-flow.md`. Each part of the output is specified as a component. The template's fields for screens are read this way: "states" are the cases a part can be in, "responsive behaviour" is what happens in a narrow, wide or missing terminal.

## The Interaction

1. The person gives one command as text, with `--ran` or without it.
2. takebacks prints one answer and ends. It asks nothing, waits for nothing and updates nothing in place.
3. The person copies a command from `check` or `undo` and runs it themselves.

There is no loading state, because an answer comes within 200 ms (NFR1). There is no partial state: the whole answer is built before the first character is printed, so an internal failure never leaves half an answer on standard output (FR5.11).

| Situation | Standard output | Standard error | Exit code |
| --- | --- | --- | --- |
| Answer | The answer, as text or JSON | Nothing | 0, 3, 4 or 5 |
| `--help`, `--version` | The text | Nothing | 0 |
| Wrong usage | Nothing | The error message | 2 |
| Internal failure | Nothing | The error message | 1 |

If standard output cannot be written, for example because the disk is full, that is an internal failure with exit code 1.

## First Line

| Field | Value |
| --- | --- |
| Component | First line |
| Description | Answers the question by itself |
| Category | Feedback |

### First line: states

| State | Form | Mockup |
| --- | --- | --- |
| `YES` | `YES no fixed end` | 2 |
| `UNTIL`, without `--ran` | `UNTIL [at least] <period> after you run it` | 1b, 1c |
| `UNTIL`, with `--ran` | `UNTIL [at least] <end> (<time left> left)` | 1a, 1c |
| `IF` | `IF <condition>[, until <period> after you run it]` or `IF <condition>[, until <end> (<time left> left)]` | 3 |
| `NO`, documented | `NO the documentation says it cannot be undone` | 4a |
| `NO`, not mentioned | `NO way back is mentioned in the documentation` | 4b |
| `NO`, only a chance | `NO dependable way back, only a chance to recover some of it` | 4c |
| `NO`, over | `NO the time to undo it ended <end> (<time> ago)` | 4d |
| `DON'T KNOW` | `DON'T KNOW <reason>` | 5 |

### First line: inputs

| Input | Type | Required | Description |
| --- | --- | --- | --- |
| Answer | One of five words | Yes | In capitals, first on the line |
| Condition or reason | Text | For `IF`, `NO`, `DON'T KNOW` | Starts in lower case, no full stop at the end |
| Limit | Period or end time | When there is one | See "Time" below |
| Thing | Plain name in brackets | When several things have different answers | Last on the line |

### First line: responsive behaviour

| Output goes to | Behaviour |
| --- | --- |
| A terminal, any width | One line of at most 80 columns. A longer one continues on the next line, indented by 2, and is broken between words |
| A pipe or a file | The same text, without colour |

A part repeated from the input is cut after 40 characters and ends with `...`. Control characters in it are shown as `\x1b` and the like (FR5.12).

### First line: accessibility

| Requirement | Implementation |
| --- | --- |
| Meaning without colour | The answer is a word |
| Screen reader | It is the first thing read, and it is a complete statement |

## Rows

| Field | Value |
| --- | --- |
| Component | Row |
| Description | One kind of detail under the first line |
| Category | Display |

### Rows: order and content

| Row | Shown for | Content |
| --- | --- | --- |
| `check` | `IF` | A question, then the command that answers it. Without `--ran`, the lines start with `before you run it:` and `already ran it:`. With `--ran`, only the second check is shown and has no such start |
| `undo` | `YES`, `UNTIL`, `IF`, and `DON'T KNOW` when it may be too late | One command per line, in order. For that `DON'T KNOW`, the first line is `try it now, it may still work:` |
| `lost` | `IF`, `NO` | What does not come back, one item per entry. Never under `YES` or `UNTIL` |
| `note` | Any answer from a rule | What else to know, in this order: variables, consequences, what can end the undo early, old quotes. A command goes on its own line under its text |
| `tried` | Whenever `undo` is shown | `yes, on <date> with <tool and version>`, `no, not on a real account`, or `no` |
| `source` | Every answer from a rule | One block per claim, separated by an empty line |

An empty row is left out. A `DON'T KNOW` that does not come from a time limit has none of these rows. It has the two lines in 5a instead, or the variation in 5b.

A source block has these lines: the claim with a colon, the quote in double quotes, the link, and `checked <date>`. For "no way back is mentioned", a last block says `pages read, none mentions a way back:` and gives each link followed by `read <date>`. When two claims rest on the same page, the link is repeated, so that each block can be read alone.

### Rows: states

| State | Behaviour |
| --- | --- |
| Default | The label is shown once, on the first line of the row |
| More than one line | Later lines start at column 11, under the first one |
| Nothing to show | The row is left out |
| Condition cannot be checked | `check` says so in one line |

### Rows: responsive behaviour

| Content | Behaviour |
| --- | --- |
| Sentences and quotes | Broken between words so that the line is at most 80 columns |
| Commands | Always one line, however long (Q2). The terminal may wrap it on the screen, but copying gives one line |
| Links | Always one line |
| Terminal narrower than 80 columns | The same text. The width is not measured, so the output is the same everywhere (NFR6) |

### Rows: accessibility

| Requirement | Implementation |
| --- | --- |
| Labels | Words, always in the same order |
| Screen reader | Read from top to bottom. No table lines, boxes or symbols |
| Copying | A command never shares its line with other text, except the row label |

## Placeholders

| Case | Shown as |
| --- | --- |
| A name from the input that is not a plain name, or is in a variable | `<bucket>`, `<key-id>`: the kind of thing |
| A value the person finds with the check or an earlier step | `<delete-marker-version>`, `<commit-from-the-reflog>`: where it comes from |

Words inside are joined with `-`. If someone pastes a placeholder without changing it, a POSIX shell looks for a file of that name to read from, does not find one and does not run the command. A test pastes one command of each kind into a shell in which the tool is replaced by a stand-in, to prove that.

## Time

| Item | Form | Example |
| --- | --- | --- |
| End | Local date, time and offset | `2027-01-02 03:10 +09:00` |
| Period | The largest unit that is exact | `7 days`, `48 hours` |
| Time left, time ago | Two largest units, rounded down, a zero second unit left out | `6 days 22 hours`, `1 day`, `35 minutes` |
| Under one minute left | `less than 1 minute left` | |
| Under one minute ago | `just now` | |

Units are days of 24 hours, hours and minutes. `1` takes the singular. The offset is the one that applies at the end time, so it can differ from today's when the clocks change in between.

## Lines at the End

| Line | When | Mockup |
| --- | --- | --- |
| `Already ran it? Add --ran 2h to see the time left.` | The answer has a time limit and `--ran` is missing | 1b |
| `Information from vendor documentation, not a guarantee.` | Any source or undo step is shown. Always last | 1 to 4, 5c |

Each has an empty line before it.

## Error Message

| Field | Value |
| --- | --- |
| Component | Error message |
| Description | Says what is wrong and how to fix it |
| Category | Feedback |

### Error message: states

| State | Content | Exit code |
| --- | --- | --- |
| Wrong usage | `takebacks: <problem>`, then what to do instead | 2 |
| Internal failure | `takebacks: internal error: <what failed>`, then that this is not an answer, then the link for reports | 1 |

When several things are wrong, only one is reported, in this order: `--help` or `--version` not alone, unknown own option, own option given twice or without a value, more than one argument, no command, too long, `--ran` that cannot be read. One exception: with more than one argument, an unknown option is taken to be part of an unquoted command, and the message is the one about several arguments.

### Error message: accessibility

| Requirement | Implementation |
| --- | --- |
| Identified in words | The first line names the problem and repeats the value that was given |
| Suggestion | The next line shows a form that works |
| No colour | Errors have none |

## JSON Output

| Field | Value |
| --- | --- |
| Component | JSON object |
| Description | The same facts for programs |
| Category | Display |

Every field is always present (Q4). It is UTF-8, indented by 2 spaces, ends with a line break and has no colour. The order of the fields is fixed, so that the same input gives the same bytes (NFR6). `<`, `>` and `&` are written as they are and not as `\u003c`, so that commands stay readable.

| Field | Type | `null` when | Meaning |
| --- | --- | --- | --- |
| `format` | Number | Never | Format version, starting at 1 |
| `answer` | Text | Never | `YES`, `UNTIL`, `IF`, `NO` or `DON'T KNOW` |
| `reason` | Text | Never | One of the values below |
| `first_line` | Text | Never | The first line of the text output, unbroken |
| `about` | Text | All things have the same answer | The thing that the answer is about |
| `condition` | Text | Not an `IF` | The condition, without `IF` |
| `period_seconds` | Number | There is no time limit | The period. The shortest one when `at_least` is true |
| `at_least` | True or false | There is no time limit | Whether the limit is the shortest possible one |
| `until` | Text | There is no time limit | End time with its offset, as in RFC 3339. In the past when the time is over |
| `until_latest` | Text | Except for `reason` `may-be-over` | The end of the longest documented period |
| `seconds_left` | Number | There is no time limit | 0 when the time is or may be over |
| `check` | Object | Not an `IF` | `before` and `after`, each a list of `text` and `command`, or `null` |
| `undo` | List of text | No undo steps are shown | Commands in order |
| `lost` | List of text | Nothing is lost | What does not come back |
| `note` | List | There is no note | `text` and `command`. `command` is `null` when the note has none |
| `tried` | Text | There is no undo | `yes` or `no` |
| `tried_on`, `tried_with` | Text | `tried` is not `yes` | Date, and tool with its version |
| `sources` | List | No rule was used | `claim`, `quote`, `page`, `checked` |
| `pages_read` | List | Except for `reason` `not-mentioned` | `page` and `checked` |
| `command_quotes` | List | No command is shown | `command`, `supports`, `quote`, `page`, `checked`. `supports` is `command` or `output` |
| `unknown` | List of text | Never. It can be empty | Names of fields that apply but whose value is not known. Their value is `null` |
| `report` | Text | The text output has no such link | Link for reporting a wrong or missing rule |
| `notice` | Text | The text output has no notice | The notice |

A check that nothing can answer has its `text` and a `command` that is `null`. The two lines about safety in 5a are a `note`, so that the JSON holds every fact in the text (FR6.2).

### JSON output: `reason`

| Answer | Values |
| --- | --- |
| `YES` | `no-fixed-end` |
| `UNTIL` | `time-limit` |
| `IF` | `depends-on-setup`, `depends-on-someone-else`, `can-end-early`, `part-is-lost` |
| `NO` | `documented`, `not-mentioned`, `only-a-chance`, `time-over` |
| `DON'T KNOW` | `no-rule`, `not-readable`, `may-be-over` |

`not-readable` covers every row of the table in 5b. `first_line` says which part it was.

### JSON output: three things that must not look alike

| Meaning | In the JSON |
| --- | --- |
| Does not apply | `null`, and not named in `unknown` |
| Applies but is not known | `null`, and named in `unknown` |
| Undo not tried | `"tried": "no"` |

A new field may be added without a new format version, so programs should ignore fields they do not know. A field that is removed, renamed or changes its meaning, and a new `answer` or `reason`, raise the version (FR6.5).

### JSON output: usage example

```sh
takebacks 'gh repo archive octo/demo' --json | jq -r .first_line
```

## Colour

| Rule | Value |
| --- | --- |
| Where | Only the answer word in the first line |
| When | Standard output is a terminal, `NO_COLOR` is unset or empty, `TERM` is not `dumb`, and there is no `--json` |
| Values | See `design-system-mapping.md` |

## Details Added Here

These were not asked for one by one. They make an approved requirement precise and add no new behaviour of their own.

| Detail | Serves |
| --- | --- |
| Input repeated in a message is cut after 40 characters | FR5.12, NFR7 |
| `TERM=dumb` switches colour off | NFR7 |
| `first_line`, `about`, `at_least`, `until_latest`, `pages_read` and `report` in the JSON | FR6.2, which asks for every fact in the text |
| The order in which wrong usage is reported | NFR6 |
| The width of the terminal is not measured | NFR6 |
| A failed write is an internal failure | FR6.1 |
