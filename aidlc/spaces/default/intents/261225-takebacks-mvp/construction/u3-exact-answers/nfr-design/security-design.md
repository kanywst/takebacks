# Security Design: `u3-exact-answers`

How `security-requirements.md` is met. Built also on `tech-stack-decisions.md`, `functional-spec.md`, `rules.md` and C1, C2 and C4 in `contract-summary.md`. The three layers of `u1-first-answers` stay: the program cannot do harm, it does none while it is watched, and what comes out is harmless. This file has what is added to them.

The second review of the requirements left three findings. They are settled here, under "Real Values" (two of them) and "What Follows a Placeholder". Where the requirements say something else, this file holds.

## No Accidental Promise

### In the Program

| Point | Design |
| --- | --- |
| One place gives a better answer than `DON'T KNOW` | As in U1. It now gets the list of all possible outcomes instead of one (BR14.1). An empty list, or one with an outcome that is not certain, leaves the answer as it was: `DON'T KNOW` |
| An open word cannot be taken for a plain one | The matcher keeps an open word in a type of its own, with the start that is known. It has no method that gives a value. A test of a rule asks for "yes", "no" or "open", and `open` has to be handled, because it is not a truth value of Go |
| `at least` cannot be forgotten | One function makes every limit from the periods of all possible outcomes. It sets the end, the latest end and `AtLeast` together (BR14.5, BR14.7) |
| The time | One function compares the limit with now (BR15.5). It is the only one that turns an answer into `time-over` or `may-be-over` |

### In the Tests

Three tests go through the whole catalogue, shipped rules and test rules. A rule without good calls, or one that has several cases and no list of real values, fails them.

| Test | Compares | Requirement |
| --- | --- | --- |
| Nothing helps | Each good call with each replacement of BR14.6, at four moments: without `--ran`, one second before the end, at the end, and 400 days after the run | NFR5.4 |
| True for every value | The answer for an open word with the answers for real values, at the same moments, and also at the end of the longest period | NFR5.6 |
| Broken rules | A rule with one mistake with the list of problems. One for each constraint of BR18.1 | NFR5.5 |

### Real Values

The list stands in the test: for each rule, commands with an open word and, for each of them, the same command with real values. What NFR5.6 says about them is made exact here:

- A real value is left out of the comparison only when the list says so, with the reason that is expected. That is allowed for `value-not-accepted`, `incomplete`, `repeated-option` and `place-option`. These commands fail, or act in a place that the rule does not speak about. So `--pending-window-in-days $DAYS` keeps its approved `UNTIL at least 7 days`, although `$DAYS` could hold `7 --endpoint-url https://other.example`. AC2.2.1 accepts that, and BR12.2 says why: only a shorter period can make this command worse.
- The test fails when a value that is marked gives another reason, when one that is not marked is stopped by its words, or when no value is left for a case. So a mistake in the matcher cannot take values out of the comparison unseen.
- Every other `DON'T KNOW` stays in the comparison. `case-not-covered` allows only `DON'T KNOW` for the open word. A real value that is `may-be-over` allows `DON'T KNOW` only, at that moment.
- For a word that can add words, each option of the rule is added once. Those that its own words stop are marked like other values.

The row "A limit" in the requirements gets a second half, because a missing limit can be wrong as well:

| Answer for the open word | Allowed only when |
| --- | --- |
| An answer with a limit | It ends no later than that of any real value, and no real value is an `IF` without a limit |
| An `IF` without a limit | No real value has a limit |
| A `YES` | No real value has a limit |

So `demo keep a --mode "$MODE"`, where `usual` has no limit and `timed` has one, can only be `DON'T KNOW`. The test has this command, and also one wrong answer for each row of both tables, made by hand, which it has to refuse.

## Commands That Are Safe to Paste

```mermaid
flowchart LR
    A[Part of a name] --> B{Whole, plain, and taken as it is?}
    B -- yes --> C{Stands right after a placeholder?}
    B -- no --> P[Placeholder]
    C -- no --> D[The name]
    C -- yes --> P
```

In words: a part of a name gets into a command only when it is known completely, when it is a plain name, when the tool does not replace it, and when it does not stand right behind a placeholder. In every other case its place shows the placeholder.

- `plain.Name` stays the only type that a template takes for a text from the input. A place without one shows the placeholder instead of ending in a crash as in U1.
- Whether the AWS CLI would replace a text (NFR2.9) is asked twice. While matching, a thing with one of the four starts counts as open in every part, before any pattern is tried (BR13.3). So `--key-id file:///etc/hosts` gets the answer with a placeholder and not `value-not-accepted`. The second time is where a template is filled, also for parts and values of options, so no way around it exists. This one looks at the word as it will stand in the command. The four starts are compared without regard to upper and lower case, which refuses more than needed and never less.
- The value of an option that selects the place goes the same way, with its `valueName` as the placeholder.

### What Follows a Placeholder

NFR2.7 asks that no text from the input stands right behind a placeholder, because a shell would take it for the name of a file to write to. This is not a rule for templates but one for filling them. So `demo restore <kind> <name> --as <mode>`, a test rule of U1, may stay as it is:

- This narrows BR13.2, which fills the other places as before. It holds only for two places without a complete word of the template between them, and it hides a name that could be shown. No shipped rule has such places.
- The places are filled from the left. When a place shows its placeholder and no complete word of the template stands between it and the next place, the next place shows its placeholder too.
- So `a;b/c` gives `demo restore <kind> <name> --as slow`, and never `demo restore <kind> c --as slow`.
- After the last place comes a word of the rule, the name of an option, or nothing.

A test fills every template of every rule with each combination of names that are plain and not plain, and looks at the word behind each placeholder. Another test does it with a rule that has two places side by side.

### The Closed-In Shell

It stays as in U1. New are commands with placeholders for names, given to `sh` as they are. Nothing may start and no file may appear in the empty folder. A second run has a file with the name of the placeholder in the folder. There the tool may start, as "What Stays Open" in the requirements says, but no file may get a name that comes from the input.

## The JSON

| Point | Design |
| --- | --- |
| Form | The object is a Go type with the fields in the order of C2, written by `encoding/json` with its change of `<`, `>` and `&` switched off |
| Signs that cannot be seen | `internal/safe` gets a second function. It takes the finished JSON and turns every sign that `Make` would replace, apart from the line break, into `\u` and four digits, or two of them for a sign above U+FFFF. Such a sign can stand only inside a text, because everything around the texts is ASCII. So the JSON keeps its meaning |
| One list for both | Both functions ask the same question about a sign, so text and JSON cannot disagree on what is hidden |
| Bytes that are not UTF-8 | `encoding/json` makes U+FFFD of them |
| Names as typed | `things` and `part` come from C4, where they stand as typed |

The check on every output reads the JSON back with a strict reader: one object, no unknown field, nothing behind it. Then it compares `things` and `part` with what was asked.

## What the Program May Use

`encoding/json` is added to the list of allowed packages, for `internal/present` only. A test already compares all packages of the built program with the forbidden ones (NFR2.1), and it stays unchanged.

The environment is not read any further: only `NO_COLOR` and `TERM`. NFR3.5 is tested with the built program, with `KEY`, `DAYS`, `NAME` and `FILE` set, in a folder that has files called `pgdata` and `page`.

The watched runs of NFR2.2 grow from nine to eleven: one with `--json`, one with three things.

## Exit Codes and Streams

`--json` is looked at in one place, after the answer is there: which of two functions writes it. The exit code comes from the answer and not from what is written. Wrong usage and internal failures end before that place, so they cannot depend on it (NFR4.18). One test runs every call of the exit code tests a second time with `--json` and compares code and streams.

## Random Input

| Test | Place | Change |
| --- | --- | --- |
| `FuzzCommandText` | `internal/cli` | Asks each text in both forms |
| `FuzzNamesAndValues` | `internal/cli` | New. It has the shipped rules and the test rules. It takes a number for the command, up to three places and a text for each |

Both use the timer of U1, which ends a single input after one second. The workflow names the new test, and the comparison of names in U1 fails when it does not.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Trying many texts for an open word in the program itself | The cases that a rule can tell apart are few and known. Guessing texts would miss some |
| Putting names that are not plain in quotes | Decided in U1: FR5.5 asks for placeholders |
| Placeholders without angle brackets, such as `BUCKET` | A shell would run the command with that word. The brackets stop it in nearly every folder |
| A rule that templates never have two places side by side | It would change a test rule of U1, and later rules would have to know it |

## Security Review of the Design

| Question | Answer |
| --- | --- |
| Is there a way past a login? | There is no login |
| Is there a secret in the code? | No. None is needed |
| What does a stranger control now? | The same text as in U1. More of it gets an answer, but nothing of it that is not plain gets into a command |
| What is new for a reader of the JSON? | Texts from the input under `things` and `part`. They are data and not commands |
