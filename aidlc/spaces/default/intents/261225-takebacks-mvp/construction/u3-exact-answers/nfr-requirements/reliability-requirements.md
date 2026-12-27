# Reliability Requirements: `u3-exact-answers`

Built on NFR4 and NFR6 to NFR9 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C1 and C2 in `contract-summary.md`. The requirements of `u1-first-answers` stay in force for both forms of output. Among them are NFR4.3 and NFR4.4: a failure leaves no half answer, and with `--json` no half object.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR6.6 | The JSON is the same each time | The same input, time, time zone and version give the same bytes, for every answer, with the fields and entries in the order of C2 and BR16.4 | Tests with a fixed clock, each asked twice |
| NFR6.7 | Text and JSON cannot drift apart | For every rule and every answer it can give, everything the text says is in the JSON, and the first line is the same (BR17.3). That is the condition, the end and the time left, each check question, command, step by hand, loss, note, quote, page and date, and what "tried" says | A check on every answer that the tests produce |
| NFR7.4 | Several results can be read without colour | The headings and names say which row belongs to which thing. Only the first answer word has a colour, and the JSON never has one. Lines fit in 80 columns as BR9.3 says, also with thousands of names | The checks of NFR7.1 and NFR7.2 on the new outputs, shape A of NFR1.5 among them |
| NFR8.4 | It works on Linux and macOS | All tests of this unit pass on both, except those for time, for random input and with `strace` (NFR2.2), which run on Linux only. The tests with a real `sh` run on both, because the two have different ones | The checks of every pull request |
| NFR9.10 | The schema file is right and is checked with every answer | Every JSON of the tests fits the schema file, and each object in "What Must Not Fit" does not | A test on both systems, see T10 of `tech-stack-decisions.md` |
| NFR9.11 | No later rule is the first to use a part of the form | Every field and every choice of the rule form is used by a test rule, and every reason of C2 has a command that gives it (BR18.2, BR17.4) | Two tests that name what is missing |
| NFR9.12 | The first answers stay | The tests of U1 pass unchanged, except those under "Tests of U1 That Change" | Review of the pull request, and the checks |

NFR9.1 holds for the new code too: at least 80% of all statements in the module are covered.

## What Must Not Fit

One object for each: a field is missing at the top, a field is missing in a result, a text stands where a number belongs, `answer` is a word that does not exist, `results` is empty, `unknown` has an entry twice, a date is not a date, a moment has no offset, and an entry under `check` has no `command`.

## Tests of U1 That Change

| Test | Before | Now | Rule |
| --- | --- | --- | --- |
| Every test that expects `not-yet` | `DON'T KNOW` with `not-yet` | What `functional-spec.md` and `rules.md` say for that command | BR12.1 to BR17.1 |
| A KMS key that starts with `mrk-` | `case-not-covered` | `UNTIL at least 30 days` | BR15.10 |
| `sudo docker volume rm -f -- pgdata` | `unexpected-word` for `--` | `NO` | BR18.4 |
| Names that are not plain | No command is shown | The same answer as for a plain name, with a placeholder | BR13.2 |
| An option of all AWS commands before the subcommand | No answer | The same answer as with the option at the end | BR12.6 |
| Tests of the help and the usage texts | No `--json` | With `--json` | BR17.1 |
| `checkCommands` in `internal/cli/fuzz_test.go` | Allows only `<delete-marker-version>` | Allows every placeholder of the shipped rules, and nothing else in angle brackets | BR13.2, NFR2.7 |
| `TestValuesThatAWSReplacesNeverGetIntoACommand` | `not-yet` | The answer with a placeholder | BR13.3, NFR2.9 |
| The list of allowed packages in `internal/checks/code_test.go` | Without `encoding/json` | With it | T9 |
| The test of BR5.3 | Some replacements | All those of BR14.6 | NFR5.4 |

Any other test that has to change is a finding. It is named in the summary of the code with its reason.

## Two Rules Made Exact

The last review of the functional design left two sentences that can be read in two ways. They are meant like this:

- **BR12.2.** The value of an option is never an unexpected word. `aws sqs purge-queue --queue-url $X` goes on and is `NO`. `unexpected-word` is only for a word that stands on its own.
- **BR14.7.** A fixed period, or one from a value that is given, is exact only when it does not start later. When it may start later, the limit is "at least".

The third one, about commands that are not complete, is in "What Never Helps Means Now" of `security-requirements.md`.

## Does Not Apply

Uptime, failover, backup, retry and time-out, for the reasons in U1.
