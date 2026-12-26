# Security Design: `u1-first-answers`

How the requirements in `security-requirements.md` are met. Built also on `tech-stack-decisions.md`, `functional-spec.md` and C1 in `contract-summary.md`. Q1 to Q3 are the answers in `nfr-design-questions.md`. Four small points that the last review left open are settled here and marked "settled here".

## Three Layers

| Layer | What it does | If it fails |
| --- | --- | --- |
| The program cannot | The code uses only a short list of packages and functions (NFR2.1) | The next layer sees what it does |
| The program does not | The built program is watched while it answers (NFR2.2, NFR3.1) | The next layer limits the harm |
| What comes out is harmless | Only plain names get into commands, and control characters are replaced (NFR2.3, NFR2.4) | A person still reads the command before they paste it |

## A List of What Is Allowed

The requirement names what is forbidden. The design turns this around and names what our own code may use (Q2), so that a function nobody thought of is refused too. This also covers `os.DirFS`, `os.OpenRoot` and `io/ioutil` (settled here).

| Package | What our code may use |
| --- | --- |
| `os` | The arguments, the three standard streams, reading an environment variable, `Exit`, and the kind of a stream. Of a stream only reading, writing and its kind |
| `io/fs` | `FileInfo.Mode` and the bits of `FileMode` that tell the kind of a stream. Go counts them to this package, even when the code gets them through `os` |
| `os/signal`, `syscall` | Ignoring one signal, and its name `SIGPIPE` |
| `runtime`, `runtime/debug` | The version of the build, and the place in the code where a crash happened |
| `bytes`, `cmp`, `errors`, `fmt`, `io`, `maps`, `slices`, `strconv`, `strings`, `time`, `unicode`, `unicode/utf8` | Everything |
| Our own packages | Everything |
| Any other | Nothing. A new line in this table needs a reason in the pull request |

Two tests guard it on Linux and macOS:

1. **Our own code.** Go's type checker, which is part of the standard library, names for each use the package and function it belongs to. The test compares them with the table. It also refuses links to hidden functions of other packages, and every file of the program that is not Go, such as assembly, because the type checker does not see it.
2. **All packages.** Go lists every package of the built program. The test compares the list with the forbidden ones of NFR2.1.

Each test goes through all four targets, one after the other, with the files that Go would build for that system and processor. So a file that is only for linux/arm64 is checked too, whatever the runner is.

Both also run on a small sample that breaks each rule once, and have to report every case.

Rule for the environment: the program reads only `NO_COLOR` and `TERM`. Go itself reads `TZ` for the local time.

## Watching the Built Program

`strace` follows the program with its threads and children while it answers these nine runs:

| Runs | Number |
| --- | --- |
| One command for each of the five answers, as an argument | 5 |
| Wrong usage: no command, and an unknown own option | 2 |
| A command through standard input | 1 |
| `--ran` with a local time, which needs the time zone data | 1 |

These calls are noted and compared with "Allowed on the System" in the requirements. Whatever is not on that list fails the test and is printed.

| Calls | Allowed |
| --- | --- |
| Everything that takes a path: opening, creating, renaming, linking, deleting, and changing the length, rights, owner or times of a file | Only opening for reading, and asking about a file without changing it, on the paths of the list |
| Changes through an open file: length, rights, owner, times | None |
| Every kind of writing | Only to standard output and standard error |
| Everything about connections | None |
| Starting a program | Only the start of the program itself |
| `clone`, `clone3`, `fork`, `vfork` | Only with the flag `CLONE_THREAD`, which marks a thread. Without it, the call makes a new process |

- The sample that does three forbidden things runs in the same test, and all three have to be found.
- A missing `strace` is a failure.

### Tests That Run Only in the Workflow

The watching test and the timing tests run only when a variable is set. On a developer's computer they are left out and say so. In the workflow nobody would notice if they were left out, so two things guard them:

1. **Their job counts them.** It names each of these tests, runs them with `go test -v -count=1`, so that nothing comes from an earlier run, and then looks for the line `--- PASS:` with each name. A missing line fails the job, whatever the reason: a wrong variable, a wrong name or a skipped test.
2. **An ordinary test compares the names.** It runs everywhere. It collects from the code every test that asks for the variable and every random input test, and fails when the workflow does not name exactly these. Go does not fail when the name of a random input test fits nothing, so this comparison is needed there too.

## Commands That Are Safe to Paste

```mermaid
flowchart LR
    A[Name from the input] --> B{Plain name?}
    B -- no --> C[DON'T KNOW, no command]
    B -- yes --> D[Fill the template]
    P[Placeholder for the person] --> D
    D --> E[Add place options]
    E --> F[Command on its own line, never cut]
```

In words: a name goes into a command only when it is plain. Otherwise there is no command. The finished command is never cut or changed again.

- "Plain" is decided in one place, the package `internal/plain`. Its type `Name` is a struct with one hidden field, and its only function that makes one checks the text first. Other packages can neither fill the field nor convert a string into a `Name`. The template code takes only this type for names from the input, so forgetting the check does not compile. An empty `Name`, which Go always allows, is refused by the template code.
- Templates come from the rules and are checked there: apart from placeholders, they have only plain words.

How the test shell is closed in (settled here):

| Part | Choice |
| --- | --- |
| Search path | One new folder that holds only the stand-ins `aws`, `gh` and `docker`. Each prints its arguments, one after the other, with a zero byte after each |
| Folder | A second, new and empty one |
| Hostile texts | They need no program, such as `;>proof`. If quoting broke, the shell itself would create the file, and the test would see it |
| With a placeholder left in | The stand-in must not be started, and no file may appear |

## Text for the Terminal

- One function makes a text safe (BR9.4). It stands in the package `internal/safe` and returns the type `Text`, a struct with one hidden field. There is no other way to make a `Text`.
- The code that puts the output together takes only `Text`. So everything goes through that function, also texts from rules and finished commands. Those are harmless already and come out unchanged. Nobody has to remember which text came from the input.
- C4 does not change. `Part`, `BeforePart` and `Things` stay plain strings as typed, and `Shown` stays a string. Presenter turns them into `Text`, and CommandLine does the same for its messages on standard error.
- The answer word gets its colour last, after everything else is finished.
- One check runs on every output in the tests: valid UTF-8, no control characters except the line break, and none of the other groups.

## Reading the Input

- Standard input is read up to 65537 bytes and never further. The last byte only shows that the text is too long (NFR4.6).
- What the program has taken cannot be seen from the writing end of a pipe, because the pipe itself holds some of it. So the test has two parts (settled here), and the 128 KiB of NFR4.6 stay as they are:

| Part | Standard input | Passes when |
| --- | --- | --- |
| Amount | A file of 1 MiB that the test has opened. The program shares its reading position, so the test asks for the position afterwards | The position is at most 128 KiB, and the exit code is 2 |
| End | A pipe into which the test writes without end | The program ends within 1 second with exit code 2 |

## The Checks Themselves

One test reads this unit's workflow file, the module file and the settings of `golangci-lint` line by line (settled here). Go's standard library cannot read YAML, so the test looks for fixed words and patterns, and the files keep to a plain form with one entry per line. It also runs on a small sample for each row, which has to fail:

| Point | Fails when |
| --- | --- |
| Actions | One is not pinned to a full commit hash |
| Words | `latest` or `stable` appears anywhere, also in the name of a runner |
| Tools | `golangci-lint`, `govulncheck`, `markdownlint-cli2` or Node, which the last one needs, has no exact version of three numbers, or a version has a sign of a range: `^`, `~`, `>`, `<`, `*` or `x` |
| `strace` | The workflow does not install it with its exact package version. It is not on the image of the runner |
| Go | The module file does not name one exact version of three numbers, or the workflow takes its Go version from anywhere but the module file |
| Last job | A job is missing from its `needs`, it does not always run, or it does not treat failed, cancelled and skipped as failure. See "Platforms" in `reliability-design.md` |
| Permissions | The word `permissions` appears anywhere but once, at the start of a line, or anything but `contents: read` stands under it. So no job can have permissions of its own |
| Secrets | The word `secrets` appears |
| Triggers | Anything but `pull_request`, `push` to `main` and a start by hand appears. `pull_request_target` would give foreign code more rights |

One thing cannot be fixed this way. GitHub renews the image behind the name of a runner, and with it the system itself, `sh` and `git`. NFR10.1 is read so that the image counts as one tool whose version is the name of the system, such as `ubuntu-26.04`. Everything that decides about our code beyond that is installed with an exact version.

All five linters run in each pull request, and each one that reports something fails its job (NFR9.5). Exceptions for single lines:

| Linter | How an exception without a reason is refused |
| --- | --- |
| `golangci-lint` | Its own check `nolintlint` is on. It asks for the name of the linter and a reason in every `//nolint`, and reports exceptions that are not needed. The test above fails when this setting is missing |
| `markdownlint-cli2` | The same test fails when a comment that switches off a rule appears in a Markdown file. Files that AI-DLC generates are left out |
| `gofmt`, `go vet`, `govulncheck` | They run on their own and know no exceptions for single lines |

`govulncheck` runs in each pull request (NFR10.3). When a weakness is found in Go itself, the fix is a newer Go version in the module file.

## No Accidental Promise

- The verdict starts as `DON'T KNOW`, and only one step may set another one: the one that has chosen an outcome (BR5.3).
- One test takes each shipped rule with a set of good calls. It adds an unknown option at each position, replaces each value by a quoted and an unquoted variable, and adds a variable at each position. It compares the answers in the order that the requirements give. When both answers have a limit, it also compares the limits, and the later one may not be longer.
- The test finds the rules through the catalogue, so a new rule is tested without anybody thinking of it. A rule without a good call for each of its outcomes fails.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Quoting names that are not plain, instead of leaving them out | FR5.5 asks for placeholders. Quoting also differs between shells |
| Closing the program in with means of the system, such as seccomp | It needs raw system calls or a library, and differs between Linux and macOS. The program already has no way to do harm |
| Only a list of forbidden functions | The last review found four that were missing |

## Security Review of the Design

| Question | Answer |
| --- | --- |
| Is there a way past a login? | There is no login |
| Is there a secret in the code? | No. None is needed |
| What does a stranger control? | The command text, and the code of a pull request from a fork. The first is limited by the three layers. The second runs with read-only rights and without secrets |
