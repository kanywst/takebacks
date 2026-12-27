# Security Requirements: `u3-exact-answers`

Built on NFR2 to NFR5 and NFR10 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C1 and C2 in `contract-summary.md`. All requirements of `u1-first-answers` stay in force, also for the new code. This file has only what is new or changes.

In U1, a word that nobody can read to its end stopped the answer. Now such a word can still get one. The main risk of this unit is an answer that is true for one value of a variable and wrong for another.

## What Is Protected

| Asset | Threat | Answer |
| --- | --- | --- |
| The person's data | A variable, a list or a wildcard hides an option or a name for which the answer is worse | NFR5.4, NFR5.6 |
| The person's data | "It may be over" or "at least" is left out, and a time looks certain | NFR5.5, NFR5.6 |
| The person's shell | A command with a placeholder is pasted unchanged | NFR2.7 |
| The person's files | A name such as `file:///etc/passwd` ends up in an `aws` command, and the AWS CLI sends what the file holds | NFR2.9 |
| Programs that read the JSON | A name ends its text early, adds a field or changes what a terminal shows | NFR2.8 |
| Secrets in the environment | The value of a variable is looked up and shown | NFR3.5 |
| Scripts and agents that read the exit code | `--json` gives another code than the text | NFR4.18 |

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR2.7 | A command with a placeholder is safe to paste | See "How Commands Are Judged Now" | Tests with a real `sh`, on both systems |
| NFR2.8 | No name breaks the JSON | For every output, a JSON reader gets exactly one object and the names as they were typed, except bytes that are not UTF-8. Outside of escapes, the output has only line breaks and signs that BR9.4 would show as they are | A check on every JSON that the tests produce, tests with each group of BR9.4 in a name, in `part` and in `first_line`, and the random input test |
| NFR2.9 | Nothing that the AWS CLI replaces gets into an `aws` command | In no `aws` command of the text or the JSON does a word filled from the input start with `file://`, `fileb://`, `http://` or `https://`, neither after a space nor after `=`. A placeholder stands there. This holds for a whole thing, a part of a thing and the value of an option, also when the text would be a plain name | Tests with each of the four starts in each of these places, and the random input test. `TestValuesThatAWSReplacesNeverGetIntoACommand` of U1 stays, with the placeholder as the new expected answer |
| NFR3.5 | The value of a variable is never looked up | With `KEY`, `DAYS` and `NAME` set in the environment, and in a folder with files that `pg*` and `file://` would find, the output is byte for byte the same as without | A test with the built program, and NFR2.1, which has no way to open a file |
| NFR4.18 | `--json` changes no exit code and no stream | For every answer, wrong usage and internal failure, the exit code is the one without `--json`. Without an answer, standard output is empty and the message on standard error is plain text | Tests for each exit code, and the random input test |
| NFR4.19 | No open word and no number of things makes it crash | The parts under "Random Input" pass | 15 seconds for each part in every run of the checks, on the Linux runner |
| NFR5.4 | Nothing that is replaced or added helps | For every shipped rule and every test rule, every replacement of BR14.6, without `--ran`, one second before the end, at the end and long after it, is allowed by "What Never Helps Means Now" | One test over the whole catalogue. It replaces the test of NFR5.1 and NFR5.2, with more replacements, more moments and the test rules |
| NFR5.5 | A rule cannot promise a time that a setting or a process can take away | The tests fail when an early end or a missing shortest length stands under `full`, or when a usual period is used as a limit | The completeness check (BR15.2, BR15.3, BR18.1), with one broken rule for each |
| NFR5.6 | An answer for an open word is true for every value | See "What True for Every Value Means" | A test over the whole catalogue, for every rule with more than one case. The real values are written in the test and do not come from the code that lists the cases |

NFR4.20 is in `observability-requirements.md`. NFR2.1 and NFR2.2 stay as they are, with two additions. The list of packages gets `encoding/json`, for the reason in T9 of `tech-stack-decisions.md`. The recorded runs get one with `--json` and one with several things.

## How Commands Are Judged Now

This replaces the list of the same name in U1. Points 1, 2 and 4 stay in their meaning, and point 3 changes:

1. Each placeholder is first replaced by the plain word `PLACEHOLDER`. This also holds for the new placeholders for names, such as `<bucket>`.
2. A real `sh` then has to split the text into exactly the words that the program meant.
3. When a part of a name is open or not plain, the command is shown with a placeholder in its place. Neither the text of that part nor a piece of it stands in the command.
4. A command with its placeholders left in, given to `sh`, must not start the tool, and no file may appear. It is tried with a placeholder directly after the tool, in the middle, at the end, and with several in one command.
5. In every template of every rule, a placeholder that can stay is followed by nothing, or by a space and a word of the rule. A shell reads `<bucket>` as "read the file `bucket`, and write to the file that comes next". So a text from the input must never be that next word.

The hostile names of NFR2.3 are used again, now also in a value of an option that selects the place, in one of several names, and joined with a variable, such as `"$X;touch proof"`.

## What Never Helps Means Now

The order of U1 stays: `YES`, `UNTIL`, `IF`, `NO`, `DON'T KNOW`, and only to the right. When both have a limit, the later one may not be longer. "At least" never makes a limit longer, because it promises only the shortest time.

The starting points are complete commands that the vendor accepts, at least one for each outcome of each rule. These are the good calls that the test of U1 starts from as well. So two kinds of commands are none:

- one with a value that the vendor refuses, such as 5 days for a KMS key. The maintainer decided this on 2026-12-27
- one that is not complete, such as `docker volume rm` without a name. The test of U1 has none of these either. BR14.6 does not say so, and has to be read this way: a missing name is `DON'T KNOW`, and BR12.2 gives `NO` for `docker volume rm $X`

An unknown option is no exception: it stays `DON'T KNOW`, whatever is added to it.

## What True for Every Value Means

The answer for an open word is compared with the answers for real values: one for each case, and one that no test of the rule names. For a word that can add words, no word, two words and each option of the rule are added to them. Values that the vendor refuses and commands that are not complete are left out. The comparison is made at the moments of NFR5.4. `DON'T KNOW` is always allowed. For any other answer:

| Answer for the open word | Allowed only when |
| --- | --- |
| `NO` | Every real value gives the same form of `NO` |
| `IF` | Every real value gives `IF` with the same condition, or `UNTIL` or `YES`. The undo steps are the same for all, apart from the names |
| `UNTIL` | Every real value gives `UNTIL` or `YES`, with the same undo steps |
| `YES` | Every real value gives `YES`, with the same undo steps |
| A limit | It ends no later than that of any real value. It has "at least" when the shortest periods differ, when one real value has no limit, or when all real values have "at least" (BR14.5) |

After the end of the shortest period, the answer is `NO` only when it is `NO` for every real value. In between it is "it may be over".

## Random Input

One part of U1 changes and one is added. So the 60 seconds of NFR4.1 become 75, 15 for each of the five parts.

| Part | What is random | What is checked |
| --- | --- | --- |
| Command text, now with `--json` too | As in U1. Each text is asked twice, once for each form | The same exit code, NFR2.8, and the first line of both forms says the same |
| Names and values | A command from the shipped rules or the test rules, in which up to three words are replaced by random text, open words among them | An answer in both forms within one second, NFR2.7 without `sh`, and the JSON fits the schema (NFR9.10) |

## Does Not Apply

| Topic | Why |
| --- | --- |
| Accounts, encryption, personal data rules | As in U1 |
| New rights for the checks (NFR10) | This unit adds no workflow. New tests go into the workflow of U1, and NFR10.1 to NFR10.3 hold for it |

## What Stays Open

- The program cannot know whether a variable is empty or set at all. It says what is true in every case and names the variable.
- Point 4 holds as long as the folder has no file with the name of the placeholder. Tried on 2026-12-27: with a file called `name`, `demo restore <name> x` ran the tool and wrote a file `x`. Point 5 keeps the name of that file out of the hands of the author, but the tool may still run with words missing. U1 has the same limit for `<delete-marker-version>`, and FR5.5 asks for this form.
- A program that reads the JSON can still paste a name from `things` into a shell. The names stand there as typed on purpose, because C2 asks for it. The commands under `check`, `undo` and `note` are the ones that are safe to paste.
