# Security Requirements: `u1-first-answers`

Built on NFR2 to NFR5 and NFR10 in `requirements.md`, on `functional-spec.md`, on `rules.md` and on C1 in `contract-summary.md`. Q1 to Q3 are the answers in `nfr-requirements-questions.md`.

The program has no accounts, no network and no stored data. The risks are another kind: a text that someone else wrote is read, repeated on a terminal and copied into commands that a person pastes. And a wrong answer can make a person destroy something.

## What Is Protected

| Asset | Threat | Answer |
| --- | --- | --- |
| The person's data and accounts | The program runs the command, or part of it | NFR2.1, NFR2.2 |
| The person's data | An answer promises more than the documentation | NFR5.1, NFR5.2, NFR5.3 |
| The person's shell | A name such as `x;reboot` ends up in a command that is pasted | NFR2.3 |
| The person's terminal | Control characters in the input change what is seen or what is typed | NFR2.4 |
| The person's computer | An input that never ends fills the memory | NFR4.6 |
| The command itself, which may hold names or secrets | It is stored, logged or sent | NFR3.1, NFR3.2 |
| Scripts and agents that read the exit code | A failure looks like a "yes" | NFR4.1, NFR4.2 |
| The code and its checks | A changed tool or library brings in foreign code | NFR10.1, NFR10.2, NFR10.3 |

The author of the command is not trusted, also when it is an agent. The person who starts the program, their system and the shipped rules are trusted.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR2.1 | It has no way to open a connection or start a program | Both lists in "Forbidden in the Program" give no hit | A test on Linux and macOS (Q3). It also runs on a small sample that breaks each list once, and has to report it |
| NFR2.2 | It asks the system for nothing else | In every recorded run of the built program, only what "Allowed on the System" lists is seen | A test on the Linux runner that records the system calls with `strace`, also of threads and children (Q3). It covers one command of each answer, wrong usage, standard input and `--ran` with a local time |
| NFR2.3 | Only plain names get into commands | See "How Commands Are Judged" | Tests with `;`, `$( )`, backquotes, spaces, quotes, line breaks and a leading `-` in every place that a name can come from |
| NFR2.4 | Input never reaches the terminal as it is | The whole output, errors included, is valid UTF-8. The only control character in it is the line break. In a terminal, the two colour codes around the answer word come on top. It has none of the other characters that BR9.4 replaces: those that change the direction of text, cannot be seen or break lines | A check on every output that the tests produce, tests with each group of BR9.4, and the random input test |
| NFR3.1 | It keeps nothing | NFR2.2 shows no file opened for writing, created, renamed or deleted. A run in a folder that cannot be written to gives the same answer | The test of NFR2.2, and one test on both systems |
| NFR3.2 | It sends and logs nothing | There is no log, no usage data and no option that switches them on | NFR2.1, and the list of own options in BR1.4 |
| NFR4.1 | No input makes it crash | No crash and no run longer than 1 second. See "Random Input" | The random input test, 60 seconds in total per run of the checks, on the Linux runner (Q2) |
| NFR4.2 | A failure is never a "yes" | Exit code 0 is given only for `YES`, `UNTIL`, `--help` and `--version`. Refused text never gives 0. A crash ends with 1 | Tests for each exit code, one with a crash on purpose, and the random input test |
| NFR4.6 | It stops reading at the limit | With a standard input that never ends, the program ends within 1 second with exit code 2, and has taken at most 128 KiB from it | A test with the built program and an endless input, on both systems |
| NFR5.1 | An unknown option never helps | For every shipped rule and every option position, the answer after adding an unknown option is allowed by "What Never Helps Means" | One test over the whole catalogue (BR5.3) |
| NFR5.2 | A variable never helps | The same after each value is replaced by a variable, and after a variable without quotes is added at each position | The same test |
| NFR5.3 | A claim always has evidence | No rule can be merged without a quote, a page and a date for each claim | The completeness check (BR8.1) |
| NFR10.1 | The checks run fixed versions | Every GitHub Action is pinned to a full commit hash. Every other tool, Go included, has an exact version. The words `latest`, `stable` and version ranges do not appear | A test reads this unit's workflow files and fails on anything else |
| NFR10.2 | The checks may do little | This unit's workflow may only read the repository and gets no secrets. Code from a fork gets no more rights. Later workflows, such as the one for releases, get only what they need | The same test looks for the permissions at the top of the file |
| NFR10.3 | Known weaknesses block a merge | `govulncheck` reports nothing that the program uses | The checks of every pull request |

NFR4.3 to NFR4.5 are in `reliability-requirements.md` and `observability-requirements.md`.

## Forbidden in the Program

1. **Packages.** None of these is among all packages of the built program, direct or indirect: `net` and everything under `net/`, `os/exec`, `os/user`, `plugin`, `log`, `log/syslog` and `runtime/cgo`.
2. **Uses in our own code.** None of these appears in the files of the program, tests left out:
   - `os.StartProcess`, and everything in `os` that creates, changes, renames or deletes a file or folder
   - `os.Open`, `os.OpenFile`, `os.ReadFile` and `os.ReadDir`
   - the package `unsafe`, and everything in `syscall` except the name of the signal in NFR4.4
   - links to hidden functions of other packages

The second list is checked on the types of the code and not on its text, so that another name for a package does not hide a use.

## Allowed on the System

| What | Allowed |
| --- | --- |
| Files opened for reading | Time zone data: `/etc/localtime`, and files under the time zone folders of the system. At the start, the Go runtime: `/sys/kernel/mm/transparent_hugepage/hpage_pmd_size`, and what it reads under `/proc/self/` and `/sys/fs/cgroup/` to count processors |
| Files opened for writing, created, renamed or deleted | None |
| Writing | Standard output and standard error only |
| Connections | None, also no local ones |
| New processes | None after the program itself has started. Threads of the program are not processes |

- Any other path fails the test. The list is made longer only with a reason in the pull request.
- If `strace` is missing on the runner, the test fails. It is never skipped there.
- The same test runs once on a sample program that writes a file, starts a program and opens a connection. It has to report all three.

## How Commands Are Judged

1. In every command shown, each placeholder for the person, such as `<delete-marker-version>`, is first replaced by the plain word `PLACEHOLDER`. The person has to replace it too.
2. A real `sh` then has to split the text into exactly the words that the program meant.
3. When a name in the input is not plain, no command is shown at all.
4. A command with its placeholder left in, given to `sh`, must not start the tool. The `sh` stops because there is no file of that name. This also holds with `--region` behind it.

The `sh` in these tests can do no harm. It has an empty search path and a new empty folder. The only programs it can reach are the stand-ins that print or note their arguments. The hostile texts themselves are harmless too, such as `;touch proof`, and the test fails when any file appears in the folder.

## Random Input

| Part | What is random | What is checked |
| --- | --- | --- |
| Command text | Any bytes, starting from the commands and the shell syntax in the tests | It ends with an answer, the output follows NFR2.4, and commands follow NFR2.3 without `sh` |
| Refused text | A shipped command with a piece of shell syntax from a fixed list put at its end, and random plain words around it | Never exit code 0. That it has to be refused is known from how it was made, and not from the reader |
| `--ran` | Any text without a zero byte | An answer or wrong usage |
| Arguments | Up to 10 random ones | An answer, help, version or wrong usage |

The 60 seconds are shared by the four parts. An input that fails is printed in the log in a form that can be copied, because the runner is thrown away. It is then kept as a normal test on both systems.

Go ends with code 2 on failures that cannot be caught, such as a stack that is too large. These are kept out by design: the reader does not call itself for nested text, there are no extra threads of our own, and the input is limited.

## What Never Helps Means

NFR5.1 and NFR5.2 compare the answer before a change with the one after it. The order is `YES`, `UNTIL`, `IF`, `NO`, `DON'T KNOW`. The answer may stay the same or move to the right, never to the left. So `NO` may become `DON'T KNOW`, as NFR5 says, and `DON'T KNOW` may not become `NO`. When both have a limit, the later one may not be longer.

## Does Not Apply

| Topic | Why |
| --- | --- |
| Authentication and authorization | There are no accounts and nothing to protect behind a login |
| Encryption | Nothing is stored or sent |
| Personal data rules | The program collects nothing. The command stays on the person's computer |
| Signing the binaries, checksums | Part of the release, in `u5-release` |

## What Stays Open

- A command on the command line can be seen by other programs of the same computer, and the shell may keep it in its history. That happens before takebacks starts. Standard input avoids the first.
- A quote can change after its check date. The quote check of `u2-quote-check` looks for that, and the note about old quotes tells the person.
- The person may paste an undo command under another account than the one the command ran under. Options in the command are carried over, but settings outside it cannot be seen.
