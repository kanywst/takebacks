# Observability Requirements: `u3-exact-answers`

Built on NFR3 and NFR4 in `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on C1 and C2 in `contract-summary.md`. As in `u1-first-answers`, there is no log, no usage data and no debug option. `--json` is an answer for programs and not a log. It goes to standard output only.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR4.20 | A program can tell why there is no answer | Every `DON'T KNOW` has one of the reasons of C2. When a word is the cause, it stands in `part` as typed and not cut. Facts that are not known are named in `unknown`, as the table in C2 says. A period that may start later follows the row "no longest period": `until_latest` is `null` and named in `unknown`, because no latest end is certain (BR15.5) | One test for each reason and each row of that table |
| NFR9.13 | A failed test over all rules explains itself | The log names the rule, the command before and after the change, the time given with `--ran` and both answers. A failed comparison with the schema names the place in the object, such as `results[1].undo[0].command` | A test gives each of the two checks one case that has to fail, and reads the message |

## What Takes the Place of Monitoring

As in U1. Nothing is added.
