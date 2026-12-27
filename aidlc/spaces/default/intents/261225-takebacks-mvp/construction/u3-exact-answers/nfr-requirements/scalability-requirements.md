# Scalability Requirements: `u3-exact-answers`

Built on `requirements.md`, on `functional-spec.md` and `rules.md` of this unit, and on `contract-summary.md`. As in `u1-first-answers`, there is no server and no stored data. What can grow is one command, and the rules.

## What Can Grow

| What | Today | Expected | Limit |
| --- | --- | --- | --- |
| Things in one command | 1 | A handful, thousands from a script | The length of the text. NFR1.5 to NFR1.7 cover it |
| Cases that open words leave in one rule | None | About 20 | 100, see NFR1.8 |
| Rules | 5, and the test rules | At least 25 after U4 | None. NFR1.4 is measured again with the larger form of a rule |

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR1.8 | Several open words do not multiply without end | For every shipped rule and test rule, the largest number of cases that BR14.1 can ask for one thing is 100 or less. It is the product of the cases of every option and part that the tests of the rule look at | A test over the whole catalogue. A rule above the limit fails it, so it cannot be merged. The program itself has no such limit and never stops early. Shape D of `performance-requirements.md` shows that 100 cases for thousands of things are still fast enough |

NFR6.3 of U1, about runs at the same time, holds for `--json` too.

## Does Not Apply

Load balancing, automatic scaling, capacity plans, queues and data growth, for the reasons in U1.
