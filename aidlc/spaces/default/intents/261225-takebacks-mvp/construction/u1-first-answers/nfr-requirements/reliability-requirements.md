# Reliability Requirements: `u1-first-answers`

Built on NFR4 and NFR6 to NFR9 in `requirements.md`, on `functional-spec.md`, on `rules.md` and on C1 in `contract-summary.md`. The requirements for crashes, exit codes and endless input (NFR4.1, NFR4.2, NFR4.6) are in `security-requirements.md`.

Here "reliable" means that the same question gets the same answer, on every supported system, and that a failure is seen as one. There is no uptime target, because there is no server.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR4.3 | A failure leaves no half answer | When something fails before the output is written, standard output is empty and the exit code is 1 | Tests that make the engine and the output fail |
| NFR4.4 | A write that fails is noticed | When standard output cannot be written, the exit code is 1 and standard error says so. This includes a pipe whose reader is gone: the program ignores the signal for it (`SIGPIPE`), which would otherwise end it without a message | Tests with the built program: on both systems a pipe that was closed before the answer, and on Linux the full device `/dev/full` |
| NFR6.1 | The same input gives the same output | Two runs with the same input, time, time zone and version give the same bytes, for every answer | Tests with a fixed clock and time zone, each asked twice |
| NFR6.2 | The system's settings do not change it | Language settings, the width of the terminal and the current folder change nothing. Only the three things in BR9.9 change the colour | Tests that change each of them |
| NFR7.1 | The meaning is in the words, and colour stays in the terminal | The output for a terminal has colour codes around the answer word. Without them, it is byte for byte the output for a pipe. The output has no colour codes for a pipe or a file, with `NO_COLOR` set, or with `TERM=dumb` | Tests for each of these cases, for every answer |
| NFR7.2 | It fits | No line is wider than 80 columns, except commands and links | A check on every output that the tests produce |
| NFR8.1 | It works on Linux and macOS | All tests pass on both, except the slow ones, which run on Linux only (Q2) | The checks of every pull request |
| NFR8.2 | It can be built for all four targets | Linux and macOS, amd64 and arm64, each without C code | The checks build all four. Starting each one is part of U5 |
| NFR9.1 | The tests reach the code | At least 80% of all statements in the module are covered, tests not counted | Measured in the checks on Linux. Below that, they fail |
| NFR9.2 | A failed check blocks the merge | GitHub does not allow the merge while a check on either system fails | The setting on `main`, after the maintainer's go (BR10.5) |

NFR6.3, about runs at the same time, is in `scalability-requirements.md`.

## Failures and What Happens

| Failure | What the person sees | What they can do |
| --- | --- | --- |
| Wrong usage | One message and a form that works, exit code 2 | Correct the call |
| A command that cannot be judged | `DON'T KNOW` with the reason, exit code 5 | Read the documentation, or report a missing rule |
| A bug in the program | "internal error", that this is no answer, and the link, exit code 1 | Report it |
| The time zone data is missing | Go then uses UTC. The output shows the offset `+00:00`, so the time is still right | Nothing |

## Does Not Apply

| Topic | Why |
| --- | --- |
| Uptime target, failover, disaster recovery | No server |
| Backup and restore | Nothing is stored. The code and rules are in git |
| Retry and time-out | Nothing outside the program is asked |
