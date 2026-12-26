# NFR Requirements Questions: `u1-first-answers`

The approved requirements already give a number or a test for speed, safety, privacy, robustness, coverage and platforms (NFR1 to NFR10). Uptime and scaling do not apply, because there is no server. These three points are still open.

## Q1. [Architect] Which Go version the program needs

Go 1.27 is the newest version, and 1.26 is the older one that still gets security fixes (go.dev, read 2026-12-27). This matters for people who use `go install`. The binaries need no Go.

- A. At least Go 1.27. By default, an older Go from 1.21 on fetches the right version by itself. The tests run with one version
- B. At least Go 1.26. The tests run with both versions, which doubles the checks
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. At least Go 1.27, tests with one version (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Quality] Where the slow checks run

Every pull request runs 100 timed runs (NFR1) and 60 seconds of random input (NFR4).

- A. Both on Linux only. All other tests run on Linux and macOS
- B. Both on Linux and macOS. A slow macOS runner can then block a merge for no good reason
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Both on Linux only (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Security] How to prove that the program touches nothing

NFR2 and NFR3 ask for a test that fails when the program opens a connection, starts a program, reads credentials or writes a file.

- A. Two tests. One fails when the program contains Go's packages for network access or for starting programs, on both systems. The other records what the built program asks of the system on Linux, and allows only reading its input, writing its output and reading time zone data
- B. Only the first one. It is simpler, but does not notice a file that is read or written
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Both tests (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- Go 1.27 or newer, tested with one version (Q1)
- The timing test and the random input run on Linux only, all other tests on Linux and macOS (Q2)
- Two tests prove that the program touches nothing: one on its packages, one on what it asks of the system (Q3)
- The program uses only Go's standard library
- No log, no usage data and no debug option. The message on standard error and the exit code are all there is
- No target for memory or for the size of the binary, because the input is at most 64 KiB

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
