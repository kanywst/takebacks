# Functional Specification: `u3-exact-answers`

How this unit works, step by step. It makes `takebacks` give the best answer that is still certain when a command has variables, names several things or has a harder condition, and it adds `--json`.

Built on `unit-of-work.md`, `unit-of-work-story-map.md`, `stories.md`, `requirements.md`, `components.md` and `contract-summary.md`, and on the functional design of `u1-first-answers`. The data is defined in `entities.md` and the decisions in `rules.md`. This file is the source for the order of steps, the states, the first lines, the test rules and the changes to the shipped rules. Rules up to BR11.5 are those of U1.

## Stories

From `stories.md`, this unit implements US2.2, US2.3 and US4.2 completely, and its part of US3.1, US3.2, US3.3, US3.4 and US4.1. `traceability.json` names `u1-first-answers` for every criterion that is already built.

## Workflows

The numbers W1 to W9 are those of U1. Only the steps that change are described.

### W2. Reading the Call

`--json` is one more own option, at most once (BR17.1). Everything else stays, also the order in which problems are reported.

### W5. Matching the Words

1. Take away one leading `sudo`, or stop as BR4.1 says.
2. Look at the command word (BR4.2, BR12.1).
3. Set aside the options directly after the tool that a rule of this tool allows there, each with its value (BR12.6).
4. Find the rule by the words that are left (BR4.3). An open word here stops the answer (BR12.1).
5. Match the options that were set aside to the rule, in the order in which they were typed (BR4.5 to BR4.8).
6. Go through the remaining words from the left. For each word, ask in this order:
   1. Can the shell make more words of it? Then BR12.2 decides whether to stop.
   2. Can it be an option? Then BR12.3 decides whether to stop, or which option it is.
   3. Is it an option? Then it has to be a known one, given for the first time, with its value (BR4.5 to BR4.8). An open value is judged by BR12.5.
   4. Otherwise it has to be a thing (BR4.9), plain or open (BR13.1 to BR13.3).
7. When all words are used, check that nothing is missing (BR4.11).

The first question that stops the answer ends the matching and gives one result for the whole command (BR12.4).

### W6. Deciding

Do this for each thing the command names, or once when it names none (BR16.1).

1. List the cases that the open words allow, as far as a test of the rule can tell them apart (BR14.1). Without open words there is one case.
2. For each case, take the first outcome whose tests all hold. The different outcomes found this way are the possible ones.
3. With one possible outcome, take its answer as before (BR5.2). With several, find the answer that is true for all of them, or stop with `variable-decides` (BR14.2).
4. Work out the limit: the shortest and the longest possible period, and whether it may start later (BR14.4, BR14.5, BR14.7).
5. With `--ran`, compare now with both ends (BR15.5). The answer stays, becomes `NO`, or becomes `DON'T KNOW` with `may-be-over`.

### W7. Filling the Results

1. For each result, choose the claims, losses, checks, undo steps and notes that apply (BR5.4, BR5.6, BR14.3, BR15.4, BR15.7, BR15.8).
2. Fill each command. What is not certain or not a plain name becomes a placeholder (BR13.2 to BR13.4).
3. Add the notes of this unit and put all notes in order (BR15.6, BR15.9). Name the facts that are not known.
4. Make one result of those that differ only in names (BR16.2), and word the losses for all their names (BR16.3).
5. Put the results in order, worst first (BR16.4).

### W8. Writing the Text

1. Write the first line of the first result. Add its names in brackets when the first lines of the results differ (BR16.5).
2. With one result, write its rows as before.
3. With more than one, write for each result a heading and its rows or the lines of its `DON'T KNOW` (BR16.6).
4. Write the line about `--ran` once when any result has a limit and `--ran` is missing, and the notice once when any result shows a source or an undo step.
5. Make the input safe, break the lines and colour the first answer word, as before.

### W10. Writing the JSON

1. Take the same answer and the same first line as W8, before the line is broken.
2. Fill the fields of each result from the table in C2. A fact that is missing and stands under "unknown facts" is `null` and named in `unknown`. Any other missing fact is `null` only.
3. Fill the fields at the top from the first result, `report` and `notice` from the whole answer (BR17.2).
4. Write the object (BR17.5, BR17.6). The exit code is that of the first result (BR1.8).

### W9. Checking the Rules

These steps are added to the tests of U1.

1. Give the check of a rule one broken rule for each new constraint (BR18.1).
2. Prove that the test rules use every field and every choice of the form (BR18.2).
3. Try every replacement of BR14.6 with every rule, shipped or not.
4. Compare the JSON of every answer with the schema file and with the text (BR17.3, BR17.7).
5. Paste commands with placeholders into a real `sh` with a stand-in for the tool (BR13.5).

## First Lines

These are added to the table of U1. The line of `not-yet` is removed.

| Reason | First line |
| --- | --- |
| `time-limit`, shortest possible, without `--ran` | `UNTIL at least 7 days after you run it` |
| `time-limit`, shortest possible, with `--ran` | `UNTIL at least 2027-01-02 03:10 +09:00 (6 days 22 hours left)` |
| `depends-on-setup` with a limit | `IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22 hours left)` |
| The same with the shortest possible limit | `IF point-in-time recovery was on, until at least 7 days after you run it` |
| `depends-on-someone-else` | `IF the vendor's support can restore it, until 14 days after you run it` |
| `can-end-early` | `IF the cleanup job has not removed it yet` |
| `part-is-lost` | `IF you can do without its access list` |
| `may-be-over`, longest period known | `DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00 ($DAYS)` |
| `may-be-over`, longest period not known | `DON'T KNOW it may be over: only the shortest period, 7 days, is known` |
| `may-be-over`, one known period that may start later | `DON'T KNOW it may be over: the 30 days may have started later` |
| `variable-decides` | `DON'T KNOW the answer depends on $MODE` |
| `unquoted-variable` | `DON'T KNOW $KEY has no quotes and could add options` |
| `list-variable` | `DON'T KNOW "$@" is a list and could add options` |
| `wildcard` | `DON'T KNOW pg* is a wildcard and could add options` |
| `braces` | `DON'T KNOW {a,b} has braces and could add options` |
| `variable-as-option` | `DON'T KNOW "$NAME" stands alone and could be an option` |
| `unknown-option`, before the subcommand and in no rule of the tool | `DON'T KNOW the option --foo is not in any rule for "aws"` |

- The variable in brackets after `may-be-over` stands at the end of all three forms when an open word is the cause. It is left out when the rule itself knows only a shortest period.
- `variable-decides`, `may-be-over` and the note about an open period show the word without its outer double quotes. All other lines show it as typed. The JSON has it as typed in `part`.
- With several results, the names come last: `UNTIL 7 days after you run it (week/a)`.

## Several Results as Text

The two results below have different first lines, so the first line names the thing. `source` is shortened here.

```text
$ takebacks 'demo delete month/b never/a'

NO the documentation says it cannot be undone (never/a)

never/a:

  lost    the thing never/a
  source  it cannot be undone:
          "Things of the kind never cannot be recovered."
          https://example.com/demo/delete
          checked 2026-12-26

month/b: UNTIL 30 days after you run it

  undo    demo restore month/b
  tried   no
  source  it can be undone:
          "Things of the kind month can be restored for 30 days."
          https://example.com/demo/delete
          checked 2026-12-26

Already ran it? Add --ran 2h to see the time left.

Information from vendor documentation, not a guarantee.
```

The heading of the first result has only its names, because its first line stands above. When all results have the same first line and differ only in a later row, there are no brackets, and the headings still tell which row belongs to which thing.

Things that differ only in their names share one result. In `check`, the question is printed once, with one command for each name:

```text
$ takebacks 'demo delete setup/a setup/b' --ran 2h

IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22 hours left)

  check   was it on at the time?
          demo describe setup/a
          demo describe setup/b
  undo    demo restore setup/a
          demo restore setup/b
```

The other rows follow as usual. In the JSON, `check.after` has two entries, each with the question as its `text` and its own `command` (BR16.2).

## States

### The Answer for One Thing

This replaces the diagram of U1. "Possible outcomes" are those of step 2 in W6.

```mermaid
stateDiagram-v2
    [*] --> DontKnow: nothing decided yet
    DontKnow --> DontKnow: a word stops the answer, or the possible outcomes do not agree
    DontKnow --> Yes: full, no period
    DontKnow --> Until: full, with a period
    DontKnow --> If: only if something else is true
    DontKnow --> No: all possible outcomes are the same form of no
    Until --> No: the longest period is over
    If --> No: the longest period is over
    Until --> MayBeOver: only the shortest period is over
    If --> MayBeOver: only the shortest period is over
    MayBeOver --> [*]
    DontKnow --> [*]
    Yes --> [*]
    Until --> [*]
    If --> [*]
    No --> [*]
```

In words: from "nothing decided" it goes to one of the five answers. `UNTIL` and an `IF` with a limit can still change once, to `NO` when even the longest period is over, or to "may be over", which is a `DON'T KNOW` that still shows the undo steps. Nothing leads to a better answer.

### A Limit as Time Passes

| Moment | Longest period known | No longest period, or it may start later |
| --- | --- | --- |
| Before the end of the shortest period | The answer stays, with "at least" when BR14.5 says so | The same |
| At that end and after it | `DON'T KNOW`, may be over, with the latest end | `DON'T KNOW`, may be over |
| At the end of the longest period and after it | `NO`, time over | Stays `DON'T KNOW` |

When the shortest and the longest period are the same, the second row never happens, and this is the behaviour of U1.

## Changes to the Shipped Rules

No rule is added. These fields change in the five rules of U1.

| Rule | Change | Why |
| --- | --- | --- |
| All five | `vendorName`: `GitHub`, `AWS`, `AWS`, `AWS`, `Docker` | BR15.6 |
| The three of AWS | The seven options of all AWS commands get the position `anywhere` | The [AWS CLI reference](https://docs.aws.amazon.com/cli/latest/reference/index.html) gives the synopsis `aws [options] <command> <subcommand> [parameters]` (read 2026-12-27) |
| `aws kms schedule-key-deletion` | `worseOption`: `shorter-period` | The waiting period is the only option of this command that changes what is lost and when |
| The same | The outcome for a key that starts with `mrk-`, see below | R-04 |
| `docker volume rm` | `supportsDoubleDash`: yes | AC2.2.4. Tried on 2026-12-27, see below |

The outcome for `mrk-` was not certain in U1. It becomes one with `full` and these parts:

| Field | Content |
| --- | --- |
| Period | From `--pending-window-in-days`, may start later |
| Undo steps, first two notes, tried, claims | The same as for any other key |
| Note, always | `a multi-Region primary key may have more time: its waiting period starts when its last replica key is deleted` |
| Claim `the period may start later`, kind `period`, always | "If the KMS key is a multi-Region primary key with replica keys, the waiting period begins when the last of its replica keys is deleted.", [ScheduleKeyDeletion](https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html), read 2026-12-27 |

The undo works in that time too. The first quote of the rule says that a deletion can be cancelled before the waiting period ends, and the table of [key states](https://docs.aws.amazon.com/kms/latest/developerguide/key-state.html) refuses `CancelKeyDeletion` only for a key that "is not pending deletion (or pending replica deletion)". For a replica key, and for a primary key without replicas, the period starts at once, so "at least" is true for every key that starts with `mrk-`.

### What Changes for the First Five Commands

For one thing with a plain name every answer stays (BR18.3). These cases had the reason `not-yet`, or `case-not-covered` for `mrk-`:

| Command | Now |
| --- | --- |
| `aws kms schedule-key-deletion --key-id mrk-1234` | `UNTIL at least 30 days after you run it` |
| The same with `--ran 31d` | `DON'T KNOW it may be over: the 30 days may have started later` |
| `aws kms schedule-key-deletion --key-id "$KEY"` | `UNTIL 30 days after you run it`, with `<key>` in both commands |
| The same with `--ran 31d` | `DON'T KNOW it may be over: the 30 days may have started later ($KEY)` |
| `aws --region eu-west-1 s3 rm s3://b/a` | The same as with `--region` at the end |
| `docker volume rm pgdata cache` | `NO way back is mentioned in the documentation`, `lost`: `everything in the volumes pgdata and cache` |
| `docker volume rm $NAME`, `pg*`, `"$NAME"`, `"$@"` | The same answer, `lost`: `everything in the volumes` |
| `docker volume rm -- "$NAME"` | The same. `--` ends the options of `docker volume rm`, see below |
| `aws s3 rm 's3://x;reboot/a'` | `IF versioning was on for the bucket`, with `<bucket>` and `a` |
| `aws s3 rm "$URL"` | `DON'T KNOW "$URL" stands alone and could be an option` |
| `aws s3 rm "s3://b/$KEY"` | `IF versioning was on for the bucket`, with `b` and `<key>` |
| `gh repo archive "$REPO"` | `YES no fixed end`, with `gh repo unarchive <repository>` |
| `gh repo archive octo/demo $FLAGS` | `DON'T KNOW "$FLAGS" is not expected after "gh repo archive octo/demo"` |
| `aws sqs purge-queue --queue-url https://sqs.example/orders $X` | `DON'T KNOW "$X" is not expected after "aws sqs purge-queue --queue-url https://sqs.example/orders"` |
| `gh repo archive $REPO` | `DON'T KNOW the answer depends on $REPO`, because it may be empty, and the undo is another one then |

AC2.2.4 asks for an answer to `docker volume rm -- "$NAME"`. In U1, `--` is an unexpected word there, because it was not known whether Docker supports it. On 2026-12-27, `docker volume rm -- <name>` removed a throwaway volume with exit code 0 (Docker client 29.9.3-rd). So the rule for `docker volume rm` sets `supportsDoubleDash` to yes.

## The Test Rules

They belong to a made-up tool `demo` with the pages `https://example.com/demo/...`, and never ship. The test rules of U1 stay and show the parts that are missing here: joined short options, a command that takes no thing, an undo that was tried, and a place option that cannot be carried over. The kind of thing is written in front of its name, so one command can name things with different answers.

`demo delete <kind>/<name>` takes one or more things, supports `--`, and has `worseOption` `none`. `--force` changes nothing, `--place` selects the place and may stand anywhere, `-C` with the value name `folder` selects the place and stands before the subcommand.

| Kind | Outcome | Shows |
| --- | --- | --- |
| `fine` | `YES` | No period |
| `never`, `gone`, `chance` | The three forms of `NO` that come from the documentation | AC2.3.2, losses for several names |
| `week`, `month` | `UNTIL`, 7 and 30 days | AC2.3.3 |
| `some` | `UNTIL`, shortest 7 days, no longest | AC3.3.6, AC3.3.7 |
| `range` | `UNTIL`, shortest 7 days, longest 30 days | FR4.7 |
| `later` | `UNTIL`, 7 days, may start later | R-04 |
| `setup` | `IF point-in-time recovery was on`, 35 days | AC3.2.3 |
| `blind` | `IF`, a setup that nothing can show, no limit | AC3.2.4 |
| `today` | `IF`, the check after the run shows only today's setting, shortest 7 days | AC3.2.4, an `IF` that may be over |
| `support` | `IF the vendor's support can restore it`, 14 days, a step by hand | AC3.2.5 |
| `cleanup` | `IF the cleanup job has not removed it yet`, note with a command | AC3.2.7, AC3.3.6 |
| `part` | `IF you can do without its access list` | AC3.4.1 |
| `usual` | `IF`, a usual period of 30 days with its three notes | Mockup 3c |
| `unknown` | Not certain | AC2.3.2 |

| Other test rule | Differs in | Shows |
| --- | --- | --- |
| `demo drop <name>` | Supports `--`. `worseOption` `exists`: `--purge` turns `UNTIL` into `NO` | AC2.2.5 |
| `demo wipe <name>` | Supports `--`. `worseOption` `not-known` | AC2.2.5 |
| `demo close <name> --mode soft\|slow\|hard` | `soft` and `slow` have the same undo and 30 and 7 days, `hard` is a `NO` | `variable-decides`, and BR14.5 in a second rule without `hard` |
| `demo keep <name> --mode usual\|timed` | Both are `IF` with the same condition and undo. `usual` has a usual period of 30 days, `timed` a period of 35 days | `variable-decides`, because `usual` promises no time (BR14.2) |
| `demo expire --name <name> --days <n>` | `worseOption` `shorter-period`, one thing from an option | BR12.2 apart from the KMS rule |

The backslash before the pipe sign belongs to this table.

## Entities at a Glance

Derived from `entities.md`, which is the source. It shows only what is new or changed.

```mermaid
erDiagram
    RULE ||--o{ OPTION : knows
    RULE ||--|{ OUTCOME : has
    OUTCOME ||--o| PERIOD : "ends after"
    ANSWER ||--|{ THING_RESULT : "has, worst first"
    THING_RESULT ||--o{ THING_NAME : "is about"
    THING_RESULT }o--o{ OUTCOME : "comes from"
    THING_RESULT ||--o| LIMIT : has
    THING_NAME ||--|{ NAME_PART : "is split into"
    THING_NAME ||--o| OPEN_WORD : "may be"
    ANSWER ||--o| JSON_ANSWER : "is written as"
    JSON_ANSWER ||--|{ JSON_RESULT : has
    ANSWER_SCHEMA ||--o{ JSON_ANSWER : describes
```

In words: an answer has one or more results. Each is about the things it names, and comes from one outcome or from several possible ones. A name is split into parts, and it can be open. `--json` writes the answer as one object with one entry for each result, and the schema file describes it.

## Rules at a Glance

Derived from `rules.md`, which is the source.

| Step | Rules | What must never happen |
| --- | --- | --- |
| W5 | BR12.1 to BR12.6, BR13.1, BR13.3 | A word that adds an option nobody looked at |
| W6 | BR14.1 to BR14.5, BR14.7, BR15.1, BR15.5, BR15.10, BR16.1 | An answer that is wrong for one value of a variable |
| W7 | BR13.2, BR13.4, BR14.3, BR15.4, BR15.6 to BR15.9, BR16.2 to BR16.4 | A command with a name that a shell reads in another way |
| W8 | BR16.5, BR16.6 | A safe name that hides an unsafe one |
| W2, W10 | BR17.1 to BR17.6 | A JSON that says something else than the text |
| W9 | BR13.5, BR14.6, BR15.2, BR15.3, BR17.7, BR18.1 to BR18.4 | A part of the form that a later rule is the first to use |

## Examples Across the Steps

The time is 2026-12-26 05:10 +09:00. `KMS` stands for `aws kms schedule-key-deletion`.

| Command | `--ran` | First line | Exit code |
| --- | --- | --- | --- |
| `KMS --key-id 1234 --pending-window-in-days $DAYS` | None | `UNTIL at least 7 days after you run it` | 0 |
| The same | `2h` | `UNTIL at least 2027-01-02 03:10 +09:00 (6 days 22 hours left)` | 0 |
| The same | `8d` | `DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00 ($DAYS)` | 5 |
| The same | `30d` | `NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)` | 4 |
| `KMS --pending-window-in-days 30 --key-id "$KEY"` | None | `UNTIL 30 days after you run it` | 0 |
| `KMS --pending-window-in-days 30 --key-id $KEY` | None | `DON'T KNOW $KEY has no quotes and could add options` | 5 |
| `KMS --pending-window-in-days 30 --key-id "alias/$KEY"` | None | `DON'T KNOW "alias/$KEY" is not the kind of name this command needs` | 5 |
| `$CMD volume rm pgdata` | None | `DON'T KNOW the command itself is in $CMD` | 5 |
| `demo delete never/a unknown/b` | None | `NO the documentation says it cannot be undone (never/a)` | 4 |
| `demo delete month/b week/a` | None | `UNTIL 7 days after you run it (week/a)` | 0 |
| `demo delete some/a` | `400d` | `DON'T KNOW it may be over: only the shortest period, 7 days, is known` | 5 |
| `demo delete setup/a` | `2h` | `IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22 hours left)` | 3 |
| `demo drop "$NAME"` | None | `DON'T KNOW "$NAME" stands alone and could be an option` | 5 |
| `demo drop -- "$NAME"` | None | The same as for a plain name | 0 |
| `demo -C "$DIR" delete week/a` | None | `UNTIL 7 days after you run it`, undo: `demo -C <folder> restore week/a` | 0 |

## What This Changes in Approved Documents

The approved files stay as they are. Where they differ from this one, this one holds.

| Document | Change | Why |
| --- | --- | --- |
| `contract-summary.md`, C3 and C4 | Four additions, listed in `entities.md` | The approved output needs them |
| `contract-summary.md`, C2 | In the listing, `checks`, `step` and `note` belong under `$defs` | The references in the same listing point there |
| `components.md` | "the worst of the possible ones is taken" becomes: the answer that is true for all of them, else `variable-decides` | FR2.4 and C2. A `NO` for a command that may be undone is not true |
| `requirements.md`, FR2.8 | A variable without quotes that is the value of the period option does not stop the answer when only a shorter period could be worse | AC2.2.1, mockup 1c and the demo of Bolt 3 |
| `requirements.md`, NFR5 | The test does not start from a value that the vendor refuses, such as 5 days for a KMS key | That command is `DON'T KNOW`, and with `$DAYS` there AC2.2.1 asks for `UNTIL at least 7 days`. The maintainer decided it on 2026-12-27 |
| `requirements.md`, FR4.10 | A key in `"$KEY"` gets `UNTIL 30 days` without "at least", although a multi-Region key may have more time | AC2.2.2 asks for this line. It promises no more than is certain |
| Functional design of U1 | Rules in `rules.md` that say `replaces` | The boundary of U1 left these cases to U3 |

## Open Findings Closed Here

| Finding | How |
| --- | --- |
| R-01, R-02, R-03, R-10: fields of the JSON, and several results | BR17.2 to BR17.6, "Several Results as Text" |
| R-04: a KMS period that starts later | The outcome for `mrk-` |
| R-05: missing first lines for variables and lists | "First Lines" |
| R-11: names that cannot be pasted | BR13.2 to BR13.5 |

## Open Points

| Point | Settled in |
| --- | --- |
| How many things one command can name within 64 KiB, and how long an answer then takes | NFR Requirements |
| Whether the schema test uses a library or a small check of its own | NFR Requirements, with the reasons for a dependency |
| Three small findings of the last review of U2, about `cmd/quotecheck` and hidden page text | The code plan of this unit |

## Not Covered on Purpose

- A wildcard is taken as risky even when its first letters rule an option out, such as `pg*`. FR2.8 asks for it, and `C2` gives `pg*` as the example.
- Values that depend on each other are not compared. If the same variable stands in two places, each place is judged by itself. The answer can only be lower because of it.
- A problem in one of several names, such as a name that fits no pattern, is about the whole command. It gives `DON'T KNOW`, which makes no claim about the other names.
- The text of a variable's default, as in `${DAYS:-7}`, is not used. The word is open like any other.
