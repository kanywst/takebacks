# Performance Requirements: `u1-first-answers`

Built on NFR1 in `requirements.md`, on `functional-spec.md`, on BR10.4 in `rules.md` and on C1 in `contract-summary.md`. The program starts, answers and ends. There is no server, so there is no throughput to plan.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR1.1 | An answer comes fast enough that nobody waits for it | At least 95 of 100 runs of the built program take 200 ms or less, from its start to its end | A timing test on the Linux runner, in every pull request. It runs the five commands of the demo table, 20 times each (Q2) |
| NFR1.2 | The largest input is no exception | At least 95 of 100 runs with a text of 65536 bytes take 200 ms or less, for each of the two shapes below | The same test |
| NFR1.3 | The time grows with the length of the text, not faster | For each of the two shapes, reading 65536 bytes takes at most 32 times as long as 4096 bytes. In proportion it would be 16 times. The middle value of 50 readings of each length is compared, after 10 that do not count | A measurement inside the program's tests, on the Linux runner only |

The two shapes that fill the length:

- **One long name**: `aws s3 rm s3://my-bucket/` with a plain key up to the length. The answer is `IF`, and the name goes through every step up to the output.
- **Many small pieces**: `docker volume rm pgdata` with its name written as many one-letter pieces in alternating quotes. The answer is `NO`.

## How It Is Timed

- The program that is timed is the built one, not a function inside a test.
- Each run is a new start. Nothing is kept warm between runs.
- The test prints the slowest five times, so that a failure can be understood from the log.
- macOS is not timed, because its runners vary more (Q2).

## Not Set

| Item | Why |
| --- | --- |
| Memory | The input is at most 64 KiB and the rules are part of the program |
| Size of the binary | No requirement names it, and nobody downloads it often |
| Throughput | One run answers one command |

## If the Target Is Missed

The checks fail and the pull request is not merged. The target is not raised to make them pass.
