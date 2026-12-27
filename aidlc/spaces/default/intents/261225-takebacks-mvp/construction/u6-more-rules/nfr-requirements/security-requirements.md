# Security Requirements: `u6-more-rules`

Built on NFR1 to NFR9 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C1, C3 and C5 in `contract-summary.md`. All requirements of the earlier units stay in force. The tests that go over the whole catalogue take in each new rule, above all NFR2.10, NFR2.11, NFR5.7 to NFR5.12, NFR7.5, NFR9.15 and NFR9.16 of `u4-release-rules`. This file has only what is new: two additions to the form of a rule, undo steps and notes that can do harm, a list, and tests that have to change.

## What Is Protected

| Asset | Threat | Answer |
| --- | --- | --- |
| The person's data | An undo step for one object is shown after a command that took many | NFR5.14 |
| The person's data | A remote is taken for a branch, or the undo goes to another remote | NFR2.12 |
| The person's data | A step or a note of the answer destroys something | NFR5.15 |
| The person's data | A condition reads as true for something that cannot come back | NFR5.16 |
| The person's data | A command in a new form does something else when it is pasted | NFR6.12 |
| Tokens and passwords | The address of a remote or an option holds one, and the answer repeats it | NFR3.8, NFR3.9 |
| Trust in the list | `takebacks --list` names a command that then gets no answer, or leaves one out | NFR9.20 |

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR1.10 | More rules do not make an answer slow | NFR1.9 holds with all rules of this unit, and `takebacks --list` takes 200 ms or less in at least 95 of 100 runs | The timing test on the Linux runner |
| NFR2.12 | The remote stays the remote | For `git push`, every command shown has the remote as typed in the place of `<remote>`, or the placeholder. It never has the branch there, and the remote is never among the things. Tested with no word, one, two and three words, with each option before, between and after them, and with a variable as the first word | A test with test rules first, then with `git push` |
| NFR2.13 | The new commands under checks and notes only read | Every command under a check or a note of the 11 rules fits an entry of "Commands That Only Read" below or of the list that exists. Nothing else is added to that list | The test over the whole catalogue |
| NFR3.8 | A password in the address of a remote is not repeated in a command | For a first word with `://` and an `@` after it, such as `https://user:s3cret@example.com/r.git`, every command keeps `<remote>`, and `s3cret` is in no command, as text and as JSON | A test with a made-up value |
| NFR3.9 | The code of `railway volume delete` is not repeated | NFR3.6 holds for `--2fa-code` of `railway`, as one word with `=` and as two words | The test of NFR3.6, with one more entry |
| NFR4.23 | The new words get the random input too | The random input has at least one command for each new rule, words with each sign that is not covered, and a first word that is random | The random input test, 60 seconds in each run of the checks |
| NFR4.24 | The quote check still ends in time | NFR4.22 holds: a run over all rules takes less than 10 minutes and asks no more than 13 sites. The rules on `main` ask 12, and `docs.railway.com` is the only new one | The run on GitHub before each merge that adds rules. The last run took less than a minute |
| NFR5.14 | A sign that means something never gets an undo | For each rule with `signsNotCovered` and each of its signs, at the start, in the middle and at the end of a name, and as one of several names, the answer is `DON'T KNOW` with `case-not-covered`. With a variable in quotes in the place of the sign, the answer is the one for a plain name in that place, or a worse one, in the order of NFR5.4. No undo step then holds any part of that name | A test over the whole catalogue |
| NFR5.15 | A step that can destroy says so | For each row of "Steps and Advice That Can Destroy", the answer has the note, or the step has the form, that the last column asks for | The expected answers, written by hand (NFR5.7) |
| NFR5.16 | A condition is false for whatever cannot come back | The reviewer of NFR5.8 also asks for each new condition: which thing that a person can delete with this command meets it and still cannot be restored? Each one that a page names is in the condition, under what is lost, or in a note | The review of the pull request. Its result stands in the summary of the code |
| NFR6.11 | What exists stays | Every test on `main` before this unit passes after the two additions to the form, unchanged, except those under "Tests on `main` That Change". Each one that changes is named in the summary of the code | The checks, and review |
| NFR6.12 | A command that is shown stays safe to paste, also in the new forms | The check of shown commands allows exactly the three forms under "New Forms of Shown Commands". Each command of the new rules, with each combination of filled and open places, goes through a real `sh` with stand-ins for the tools. With an open place no tool starts, and no file appears | The test that pastes commands, and the random input |
| NFR7.7 | The list can be read by a script and by a person | Each line is one command name and nothing else, without colour, also in a terminal | A test on the exact output |
| NFR8.8 | No difference between systems | All tests of this unit pass on Linux and macOS | The checks of every pull request |
| NFR9.20 | The list is the catalogue | The names in the output are those of the shipped rules, each once, A to Z. For each name, a good call of its rule does not get `no-rule`. Second names count too, and the table in the README has the same commands | A test over the whole catalogue |
| NFR9.21 | All collected commands have a rule | The catalogue has 43 rules, second names not counted. With them it has 52 names: the 36 on `main`, 11 new ones and the 5 second names of `railway volume delete`. When a rule is left out (BR26.1), `docs/sources.md` says why, and both numbers are lower by it. At least 80% of all statements are covered after each pull request | A list by hand in the tests, and the checks |

## Commands That Only Read

These are added to the list in `security-design.md` of `u4-release-rules`, in the test. The form is the same: the start, word for word, and what may follow. A word that is only a placeholder is always allowed, and so are the place options that the program adds, such as `--keyring` and `--location`. "Nothing" means nothing but those.

| Entry | May follow |
| --- | --- |
| `git ls-remote` | Nothing |
| `aws rbin get-rule --identifier` | Nothing |
| `aws rbin list-rules --resource-type` | One of `EBS_VOLUME`, `EBS_SNAPSHOT` and `EC2_IMAGE` |
| `aws ec2 list-volumes-in-recycle-bin`, `aws ec2 list-snapshots-in-recycle-bin`, `aws ec2 list-images-in-recycle-bin` | Nothing |
| `gcloud iam service-accounts describe`, `gcloud sql instances describe`, `gcloud sql backups list` | Nothing |
| `gcloud storage buckets describe` | `gs://<bucket>` |
| `gcloud storage ls` | One of `--soft-deleted` and `--all-versions` |
| `gcloud kms keys describe` | Nothing |
| `gcloud kms keys versions describe` | `--key` |
| `bq show --format=prettyjson` | Nothing |
| `az rest --method get --url` | The one address of the rule sheet |

`az rest` can change things with another method, so the entry holds `--method get`.

## Steps and Advice That Can Destroy

| Rule | What can go wrong | What the answer has |
| --- | --- | --- |
| `gcloud storage rm` | The undo overwrites an object that has the name by then. With Object Versioning, the older version is copied over the object | The note says both. The copy is described in words and not as a command, because a note shows only commands that read (NFR2.10) |
| `gcloud sql instances delete` | The restore overwrites everything in an instance that has the name | The step has a placeholder for a new name and never the old name. The note says why |
| `git push --force-with-lease` | A fetch before the push takes its protection away | The advice to fetch first is not there. Its own note stands there |
| `git push --force` | Forcing the branch back would lose what others pushed in the meantime | The step makes a new branch and has no `--force`, no `-f` and no `+` |
| `bq rm`, a table | The copy asks whether it may replace a table that has the new name by then, and yes is quickly said | The step is `bq cp --no_clobber <table>@<time-before> <new-table>`, which replaces nothing. The note says: "the new table can have the old name, as long as no table has it" |
| `gcloud kms keys versions destroy` | A version that was disabled on purpose is enabled | The note says when to leave out the second step |

For the copy in the first row, the note says: "copy the one you want, with its number, over the object". The words `gcloud storage cp` in the note of `functional-spec.md` are left out for this reason and for NFR7.5.

## New Forms of Shown Commands

The check of shown commands in `internal/cli/fuzz_test.go` refuses everything that is not a plain name or a placeholder. These three forms come from the rules and never from the input:

| Form | Allowed as | When it is pasted with a place left open |
| --- | --- | --- |
| `--format=prettyjson` of `bq show` | One more fixed word, next to the two that are there | It is one plain word for a shell |
| `<old-commit>:refs/heads/rescue` | The fixed text `:refs/heads/rescue` right after this placeholder | The shell looks for a file `old-commit` first and stops. If there is one, it needs a folder `:refs` |
| `<table>@<time-before>`, or a name in place of `<table>` | The fixed text `@` between these two | `<time-before>` is always open, and with `<new-table>` after it the command is no correct shell command. Nothing starts |

Any other `=`, and any other text right after a placeholder, is still refused. The test of the check gets one command for each form that has to pass, and the same with another word, which has to fail.

## Tests on `main` That Change

| Test | Change |
| --- | --- |
| Lists of tools, commands, placeholders, names, commands that only read, and numbers of rules | New entries |
| The check of shown commands, with its own test | The three forms above |
| The exact text of `--help` in `internal/cli/run_test.go` | The lines about `--list` |
| `git push --force origin main` in `internal/cli/release_local_test.go` | It was `no rule for "git push"`, and is now an `IF` |

Any other test that has to change is a finding. It is named in the summary of the code with its reason.

## What the Reviews Left

Two small findings came with the approval of the design, and the review of this file found the third point. The rule sheets hold with these changes:

| Rule | Change | Needs |
| --- | --- | --- |
| `bq rm`, a dataset | Always lost, next to its tags: the links that other projects have to it as a linked dataset. They have to subscribe again | The quote "References to a deleted dataset in linked datasets aren't restored when you perform this action." on the page about restoring datasets |
| `bq rm`, a table | The undo step gets `--no_clobber`, and the note about the name is the one above | The quote "To disallow overwriting the destination table, if it exists, set to true ." on the reference page of `bq` |
| `az ad app delete` | The check after the run gets a quote for its output | The quote "Retrieve a list of recently deleted directory objects" on the page of Microsoft Graph for listing deleted items |

The first two sentences were found in the texts of the pages on 2026-12-28. The third has not been compared yet. IF the quote check does not find it THEN the check after the run is left out, and the rule stays.

## Does Not Apply

| Topic | Why |
| --- | --- |
| Accounts, encryption, personal data rules | As in U1 |
| New rights in the workflows (NFR10) | This unit adds no workflow |
| Uptime, failover, load and data growth | As in U1, there is no server |

## What Stays Open

- A password in the address of a remote is still in the first line when a word after it is not expected, because that line repeats what was typed. Only the person who typed it sees it (NFR3), as with `terraform destroy` in U4.
- The program cannot see whether a remote is the right one, nor whether a name in quotes hides a sign. BR26.2 allows this only where the answer is true either way.
- NFR5.16 is the judgement of a reader, like NFR5.8.
