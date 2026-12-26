# Observability Design: `u1-first-answers`

How `observability-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and C1 in `contract-summary.md`. The program has no log, no metrics and no traces, because the command may hold names or secrets and must not be kept (NFR3).

## What a Person or a Script Sees

| Signal | Where | For whom |
| --- | --- | --- |
| Exit code (NFR3.3) | The end of the program | Scripts and agents |
| First line | Standard output | A person who has to decide |
| Message | Standard error | A person who has to correct something or report a bug |

## The Message for an Internal Failure (NFR4.5)

```text
takebacks: internal error: while deciding (internal/engine/match.go:120)
This is not an answer about your command. Treat it as DON'T KNOW.
Report it: https://github.com/kanywst/takebacks/issues
```

- It names the step (reading, deciding or writing) and the place in our code, as a path inside the project and never as a path on a computer.
- Go knows the place as a full path on the computer that built the program, and a program from `go install` would show the home folder there. So the message never uses that path. It takes the package from the name of the function, cuts off the name of the module, and adds only the last part of the file name and the line.
- It does not show the text that Go gives for a crash, because that can hold a part of the command (Q1 in `nfr-design-questions.md`).
- The version is not in it. The place for reports asks for it (U5).
- The test lets the engine crash with a known text in the command and in the crash itself. The text must not be in the message, and the place must be exactly the path inside the project. The tests are built without `-trimpath`, so Go has the full path there and the test would see it.

## What the Checks Tell Us

| Event | What the log shows (NFR9.3) |
| --- | --- |
| A test fails | Its name, what was expected and what came |
| Random input fails | The file that Go wrote for it, printed as text, ready to be kept as a test |
| The program touches something | The system call and the path |
| It is slow | The five slowest times and the middle one |
| Coverage is too low | The share, and the files with the lowest one |

There is no alert of its own. GitHub tells the maintainer when a check fails, as the team's practices say.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| A debug option | It would print the command, and people post such output in reports |
| Counting the use of the program | It needs the network, which NFR2 rules out |
