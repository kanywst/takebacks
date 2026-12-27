# Performance Requirements: `u3-exact-answers`

Built on NFR1 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C1 and C2 in `contract-summary.md`. NFR1.1 to NFR1.4 of `u1-first-answers` stay in force. This unit adds two ways to make an answer slow: many things in one command, and the much longer output of `--json`.

## How Much One Command Can Hold

| What | At most in 65536 bytes | Why |
| --- | --- | --- |
| Different names for `docker volume rm` | About 16,000 | Each takes up to three signs and a space. The same name counts once (BR16.1) |
| Different names for the test rule `demo delete` | About 7,000 | Each has its kind in front, such as `week/` |
| Results in one answer | As many as the rule has different outcomes | Things that differ only in their names share a result (BR16.2) |

There is no limit of its own for the number of things. The limit of the text is enough, as long as the requirements below hold. No thing is left out of an answer, because a missing name would look like a name without a problem.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR1.5 | Many things and `--json` are no exceptions to the 200 ms | At least 95 of 100 runs of the built program take 200 ms or less, each of these measured by itself: the five commands of the demo table with `--json`, 20 times each, and shape A below as text and with `--json` | The timing test of NFR1.1, on the Linux runner, in every pull request |
| NFR1.6 | A rule with long rows is fast enough too | Shapes B and D take 150 ms or less in at least 95 of 100 tries each, from the text of the command to the finished output, as text and as JSON. The other 50 ms are left for starting the program | A measurement inside the program's tests, on the Linux runner only, because test rules are not in the built program |
| NFR1.7 | The time grows with the number of things, not faster | For shapes A to D, both forms of output: 65536 bytes take at most 32 times as long as 4096 bytes. It is measured as in NFR1.3 | The same |

## The Shapes

Each fills the 65536 bytes and has no name twice.

| Shape | Command | What it makes slow |
| --- | --- | --- |
| A, many names | `docker volume rm` with the shortest names there are | Finding names that came before, joining all names in one loss |
| B, many names with many rows | `demo delete` with the names spread over all its kinds but `unknown` | Putting results together, filling all commands, sorting |
| C, many open words | `demo delete` with quoted variables of different names, one half with a known kind and one half without | Going through the cases of each word |
| D, many open words with many cases | A made-up rule with as many cases as NFR1.8 allows, and quoted variables as in shape C | The product of things and cases |

## Tried Before

On 2026-12-27, a made-up answer with 16,000 names and seven entries for each was written as JSON with Go's standard library on the maintainer's computer. It has 18.6 MB and took 42 to 77 ms. This was only the writing, without the matching and deciding. It shows that the writing alone leaves room, and NFR1.5 and NFR1.6 measure the whole.

## Not Set

| Item | Why |
| --- | --- |
| Size of the output | It grows with the number of things, and NFR1.7 limits that growth |
| Memory | As in U1. The largest output above is about 20 MB |

## If a Target Is Missed

As in U1: the checks fail, and neither the target is raised nor a thing left out.
