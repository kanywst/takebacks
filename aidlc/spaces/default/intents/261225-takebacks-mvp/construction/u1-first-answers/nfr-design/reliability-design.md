# Reliability Design: `u1-first-answers`

How `reliability-requirements.md` is met, with NFR4.1 and NFR4.2 from `security-requirements.md`. Built also on `functional-spec.md`, `tech-stack-decisions.md` and C1 in `contract-summary.md`.

The program asks nothing outside itself, so there is nothing to retry, to wait for or to switch over to. Reliable means here: one way out, and the same answer each time.

## One Way Out

```mermaid
flowchart TD
    S[Start] --> I[Ignore SIGPIPE]
    I --> R[Run: read, ask, build the text]
    R -- wrong usage --> U[Message on standard error, code 2]
    R -- crash or failure --> F[Message on standard error, code 1]
    R -- text is ready --> W[Write it with one call]
    W -- fails --> F
    W -- works --> A[Code of the answer]
```

In words: everything goes through one function that returns an exit code. A crash anywhere inside it is caught there. The text is written only when it is complete.

| Point | Design |
| --- | --- |
| No half answer (NFR4.3) | The text is built in memory. A crash before the write leaves standard output empty |
| A write that fails (NFR4.4) | The result of the write is looked at. `SIGPIPE` is ignored from the start, so a closed pipe comes back as a failed write. Tried on macOS on 2026-12-27 with a small program: without this, it ended with code 141 and no message. With it, it ended with code 1 and the message |
| Only part of the text was written | The same as a failed write. What the reader already has cannot be taken back, but the exit code says that it is no answer |
| Standard error cannot be written either | The exit code is still 1 |
| Exit codes (NFR4.2) | One table goes from answer to code. A value that is not in it gives 1, never 0 |
| Failures that cannot be caught (NFR4.1) | Go would end with 2. The reader uses a counter and not calls of itself, there are no threads of our own, and the input is limited |

## The Same Answer Each Time

| Point | Design |
| --- | --- |
| Time (NFR6.1) | The clock and the time zone are read once, at the start, and handed over. No other code asks for them. The list of allowed functions in `security-design.md` is the wrong place to forbid it, so a test looks for uses of the clock outside the start |
| Order (NFR6.1) | Nothing is printed in the order of a Go map, because that order changes |
| Settings (NFR6.2) | Only `NO_COLOR` and `TERM` are read. The width of the terminal is never asked for |
| Colour (NFR7.1) | Whether to use it is decided once and handed to the output |
| Width (NFR7.2) | One function breaks lines. A line is marked as text, command or link when it is made, and only text is broken. The check on every output uses its own count |

## How It Is Tested

The start is a few lines that hand the arguments, the streams, the environment, the clock and the time zone to the function above. So nearly everything can be tested without starting a program.

| Kind of test | For |
| --- | --- |
| Inside, with a fixed clock | All rules, first lines, rows, times, wrong usage |
| Inside, with parts that fail on purpose | A crash while deciding, an output that fails |
| With the built program | Exit codes, streams, a closed pipe, endless input, no terminal, a folder that cannot be written to |
| With the built program, only on Linux | `/dev/full`, `strace`, timing |
| Random input | Four tests, 15 seconds each. Go runs one such test at a time. For each single input, a timer is started before the call and stopped after it. After 1 second it crashes the test on purpose (NFR4.1), and Go then reports the input as a failure and saves it. Without the timer, Go passes over an input that never ends. Tried with Go 1.27.5 on 2026-12-27: the same endless loop passed without the timer, and failed after 1 second with it |

A terminal cannot be made with the standard library. So whether standard output is one is handed over, and the tests set it. The check of the kind of the stream is tested with a pipe, a file and `/dev/null`. The last one counts as a terminal there, which only adds colour to a text that nobody sees, or shows the usage message where the input is empty anyway.

## Coverage (NFR9.1)

Go counts the statements of all packages of the module over all tests inside. The share is worked out from the total, and below 80% the check fails. Statements that run only in the built program do not count, so the start is kept short.

## Platforms

- All tests except the marked ones run on Linux and macOS (NFR8.1).
- The four targets are built in one job, without C code (NFR8.2).
- The merge is blocked by a setting on GitHub that names the checks. One last job depends on all the others and is the only name in that setting (NFR9.2, Q3 in `nfr-design-questions.md`). It always runs, and it passes only when the result of every other job is `success`. So a job that failed, was cancelled or was skipped blocks the merge.
- The list of jobs that the last one depends on is written by hand. The test that reads the workflow file (`security-design.md`) collects the names of all jobs and fails when one is missing from that list. It also fails when the last job does not always run, or does not compare all results with `success`.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Letting `SIGPIPE` end the program, as many tools do | C1 promises code 1 for an internal failure, and a script would see an unknown code |
| Writing line by line | A failure in between would leave half an answer |
| A library that makes a terminal in tests | A dependency for one line of code |
