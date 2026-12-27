# Security and Reliability Design: `u6-more-rules`

How `security-requirements.md` is met. Built also on `tech-stack-decisions.md`, `functional-spec.md`, `rules.md`, and on C1, C3 and C5 in `contract-summary.md`. This unit has no `performance-requirements.md`, `scalability-requirements.md`, `reliability-requirements.md` or `observability-requirements.md` of its own: what is new about them stands in `security-requirements.md`. The design of the earlier units stays. This file has the two additions to the form, the list, and the tests that they and the new rules need.

## Signs That Are Not Covered (BR26.2)

`ThingSource` in `internal/rules/form.go` gets `SignsNotCovered`, a text that is empty for every rule that exists.

- `thing` in `internal/engine/match.go` looks at the certain start of a name before the name is split. When a sign is in it, it refuses with `case-not-covered` and the name as typed. Names from words and names from an option go through the same place, so neither can pass it by.
- For a whole name the certain start is the name. For `"gs://photos/$X"` it is `gs://photos/`, and what the variable holds is not known. The name is then open, so the engine already leaves the placeholder in every command that takes the open part.
- A sign that stands after a variable in quotes, such as `"$B:main"`, is not looked for. It gives the same answer as a sign inside the variable, which nobody can see. BR26.2 allows the field only in rules where this answer is true for such a name too, and the undo step keeps its placeholder.
- A sign outside quotes, such as `gs://photos/*`, can become several words. This is refused earlier, as today, with the reason about the wildcard.
- The check of the catalogue refuses a sign that is there twice, a sign that is a letter, a digit, `/`, `<`, `>` or a space, and a sign that stands in the fixed text of a pattern of the same rule. `:` is allowed only when no pattern has it, as for `git push`.

## A First Word That Says Where (BR26.3)

`ThingSource` gets `FirstWord`, the name of a placeholder such as `<remote>`, and `FilledFrom` gets the value `FirstWord`.

- `thingFromWords` takes the first word that is no option as the place when the rule has the field and no place was read yet. It is kept in a field of its own in `matched`. It is not counted and not added to the things, so no loss, no `things` in the JSON and no limit of the number can see it.
- The questions of BR14 come before that, in `word`, as for every word: one that can become several words, or an option, is refused there.
- `valueOf` in `fill.go` gives the place to a placeholder that is filled from it. It gives nothing when the word is missing, open or not plain, or when it has `://` and an `@` after it (NFR3.8). The placeholder then stays.
- The value of an option that can add words could become the place without anybody seeing it. So the check of the catalogue asks for `worse` `exists` or "not known" in a rule with `FirstWord`. The matcher then refuses such a value before.
- The check also refuses `FirstWord` when the names do not come from words, when it is the name of a part of a pattern, when it is no placeholder name, and when a placeholder is filled from it in a rule that does not have it. A placeholder that is filled from it has its name.

In a command with the place, the next word can be a placeholder. A shell then fails before the tool starts, as today. `git push <remote> <old-commit>:refs/heads/rescue` has text right after a placeholder. The shell would first have to find a file with the name `old-commit`, and then a folder `:refs/heads`. The test that pastes each command into a real `sh` has this one too.

## The List (BR26.4)

- `readCall` in `internal/cli/arguments.go` treats `--list` like `--help`: only when it is the only argument, and before standard input is read. With others, `sortArguments` gives "--list works only by itself".
- `readCall` only notes that the list is asked for. `internal/cli/run.go` makes the text from `s.rules()`, the catalogue that also answers and that tests can replace: the names, sorted, with one line break after each.
- It goes out the same way as the text of `--help`, so a failed write ends with code 1.
- The list has no colour, because it does not go through the presenter.

## Tests

Each is written before what it tests, and each has one made-up case that has to fail.

| Test | What it does | Requirement |
| --- | --- | --- |
| Test rules | `internal/demo` gets one rule with two signs and `FirstWord`, and options before and after the subcommand | NFR2.12, NFR5.14 |
| The place | The test rule and `git push`, with no word, one, two and three words, every option that the rule knows in every position where it may stand, those before the subcommand too, and a first word that is quoted, partly a variable, or not plain. Every command shown and the things are compared as a whole | NFR2.12 |
| Every sign | For every rule with signs: each sign at the start, in the middle and at the end of each part of a name from a good call, alone and as the second of two names where the rule allows two. The answer is `case-not-covered` | NFR5.14 |
| A hidden sign | The same names with `"$X"` in place of the sign, and with the sign after a variable, such as `"$B:main"` and `"gs://photos/$X*"`. The answer is the one for a plain name in its place, or a worse one, and no undo step has a part of the name | NFR5.14 |
| A password in a remote | Three forms: `https://user:s3cret@host/r.git`, `https://s3cret@host/r.git`, and `ssh://git@host/r.git`. The commands keep `<remote>`. `git@host:r.git` has no `://` and is filled in | NFR3.8 |
| Only reading | The table `readers` in `internal/rules/shipped_all_test.go` gets the entries of `security-requirements.md`. The test of the test gets `az rest --method delete`, `gcloud storage cp`, `bq rm`, `git push` and `aws rbin delete-rule`, which have to fail | NFR2.13 |
| Steps that can destroy | The expected answers hold the notes of the table in `security-requirements.md`. One more test asks of `git push` that no step has `--force`, `-f` or `+`, of `gcloud sql instances delete` that no step has the name of the instance, and of `bq rm` that the copy has `--no_clobber` | NFR5.15 |
| The list | The exact output against a list by hand, and for each name a good call that does not give `no-rule` | NFR7.7, NFR9.20 |
| The README | The test that compares its table with the rules is there already | NFR9.20 |
| The number of rules | The lists by hand of U4 get the new names with each group. 43 rules and 52 names are asked from the last group on | NFR9.21 |
| What exists stays | All tests of `main` run unchanged after the pull request with the two additions, but for those that `security-requirements.md` names | NFR6.11 |
| Every mix goes through a shell | `TestEveryTemplateWithEveryMixOfNames` in `internal/engine/paste_test.go` builds each template of every rule with each mix of filled, open and hostile places. It now also sets the first word for the places that are filled from it, and pastes each result into the real `sh` with stand-ins. With all places filled, exactly the words that were meant arrive. With one left open, no tool starts and no file appears. It pastes every mix of a template with up to 9 places, options that select the place counted. All templates of the 11 new rules are below that, and the test asks for it, so no list by hand can miss a command. `kubectl` and `helm` have more places, which makes thousands of mixes, and stay as they are: built and looked at, but pasted only in the other tests | NFR6.12 |
| The end of a period | For each new rule with a period, written by hand: the first line one second before the end, at the end and one second after it, with a fixed clock. Where the period is a range, both ends | NFR5.10 |
| Shown commands | `problemOfCommand` in `internal/cli/fuzz_test.go` allows the three new forms as whole texts and nothing more. Its own test gets each form, and each with another word, such as `<old-commit>:refs/heads/main` and `--format=json`, which have to fail | NFR6.12 |
| Options for a secret | `--2fa-code` of `railway volume delete` in the list that exists | NFR3.9 |

### Lists by Hand That Grow

| Place | Gets |
| --- | --- |
| `standIns` in `internal/engine/paste_test.go` | `bq` and `railway` |
| Commands and hostile names in the same file | One command of each new rule that shows a name. The hostile names are also used as the remote of `git push` |
| Good calls, real values and `placeholderCalls` in the tests of `internal/engine` | Each new rule |
| `placeholders`, `shippedCommands` and `openCommands` in `internal/cli/fuzz_test.go` | The new placeholders, one command for each rule, words with each sign, and a random first word for `git push` (NFR4.23) |
| Commands that do nothing | `--dry-run` and `-n` for `git push`, `--dry-run` for `aws ec2` |
| Timing | `takebacks --list`, and one good call for each new name (NFR1.10) |
| The rules that were tried | `git push`, with the version of `git` (NFR9.16) |

Tests in each package already ask that every tool and every command name is in its lists.

### What New Rules Meet Without New Code

These requirements of the earlier units have tests that read the catalogue, so a new rule needs entries there and nothing else: NFR2.11 (the place stays), NFR3.6 (options for a secret), NFR5.4 (what never helps), NFR5.12 (two opposite switches), NFR7.5 (no line to type in a text) and NFR9.15 (the collection has every quote). The time and the number of sites of the quote check (NFR4.22, NFR4.24) are read from its run on the branch.

## What the Review of the Requirements Left

Three small findings came with the approval. They are settled here:

- **One more test that changes.** `FuzzArguments` in `internal/cli/fuzz_test.go` allows exit code 0 without `YES` or `UNTIL` only for `--help` and `--version`. It gets `--list` as the only argument, and nothing else.
- **A sign in one of several names.** This part of NFR5.14 holds for rules that take several names, which here is only `gcloud storage rm`. `git push` and `bq rm` take one, so a second word is refused with "is not expected" before anybody looks at its signs. That is `DON'T KNOW` too.
- **Three quotes that are not in the facts file.** `facts-more-rules.md` is approved and stays. These three count as part of it, and go into `docs/sources.md` with their rules:

| Quote | Page |
| --- | --- |
| References to a deleted dataset in linked datasets aren't restored when you perform this action. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> |
| To disallow overwriting the destination table, if it exists, set to true . | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> |
| Retrieve a list of recently deleted directory objects | <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-list?view=graph-rest-1.0> |

## Is the Rule True?

The way of U4 stays: expected answers from the reviewed sheets, quotes from the facts file, a fresh reviewer who opens each page, and the quote check on GitHub. The list for the reviewer gets a sixth point (NFR5.16): which thing that a person can delete with this command meets the condition and still cannot be restored?

The table of losses stands in the rule sheets of `functional-spec.md` for this unit, with the change for `bq rm` of a dataset in `security-requirements.md`.

## The Trial of `git push`

As in U4: a script outside the repository that starts with `env -i`, `mktemp -d` and a made-up identity at `example.com`. The remote is a bare repository in the same folder, so nothing leaves the computer. It does this:

1. Two clones. The second pushes a commit, and the first overwrites it with `--force`.
2. The undo from the output of the built program, from the clone that has the old commit. The branch `rescue` on the remote has to hold it, and the overwritten branch has to be as before the undo.
3. The same from the clone that does not have the old commit. The undo has to fail and change nothing.
4. `--force-with-lease` before and after a `git fetch`, to confirm what the note says.

## Speed and Platforms

- 11 rules more are data that is made at the start. NFR1.4 already measures 500 of them.
- No part of the new code differs between systems.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Signs as a second list of patterns that must not fit | A reader would have to work out what a pattern does not cover. A sign is seen at once |
| The remote as a thing with the number 1 | It would be named among the things that were lost, and the branch would be the second thing |
| Leaving out `git push` with an address as the remote | People use it in scripts, and the answer is the same. Only the address is not repeated |
| A forced push as the undo | It can delete what others pushed since |
