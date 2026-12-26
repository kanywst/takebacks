# Scalability Requirements: `u1-first-answers`

Built on `requirements.md`, which says that scaling targets do not apply because there is no server, on `functional-spec.md`, on `rules.md` and on `contract-summary.md`.

## What Can Grow

| What | Today | Expected | Limit |
| --- | --- | --- | --- |
| Length of the command | Up to 64 KiB | The same | 65536 bytes, then wrong usage (BR1.6) |
| Rules in the program | 5 | At least 25 after U4, about 50 with U6 | None. NFR1.1 is measured again with every rule that is added |
| People who use it | One copy per computer | The same | None. No run knows of another |

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR1.4 | More rules do not make it slow | Building a catalogue of 500 made-up rules and asking it once takes 20 ms or less in at least 95 of 100 tries. That is a tenth of the time in NFR1.1 | A test on the Linux runner that does both steps in each try. The made-up rules are not part of the built program |
| NFR6.3 | Runs do not disturb each other | 20 runs at the same time give the same output as one alone | A test that starts the built program 20 times at once |

## Does Not Apply

Load balancing, automatic scaling, capacity plans, queues and data growth need a server or stored data. There is neither.
