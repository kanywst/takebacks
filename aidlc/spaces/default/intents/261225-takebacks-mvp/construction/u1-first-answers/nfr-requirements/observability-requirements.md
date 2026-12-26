# Observability Requirements: `u1-first-answers`

Built on NFR3 and NFR4 in `requirements.md`, on `functional-spec.md`, on `rules.md` and on C1 in `contract-summary.md`.

The program tells the person who runs it what happened, and nobody else. It has no log, no usage data and no debug option. NFR3 rules out all three, because the command may hold names or secrets.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR3.3 | What happened can be seen from outside | Every run ends with one of the six exit codes, and every code other than an answer has a message on standard error | Tests for each exit code |
| NFR4.5 | A bug can be reported without a log | The message for an internal failure names what failed and has the link for reports. It does not repeat the command, so that nobody posts it by accident | A test that makes the engine crash with a known text in the command, and looks for that text in the message |
| NFR9.3 | A failed check explains itself | The log of the checks names the test, what was expected and what came. For random input, it prints the content of the input that failed, not only the name of its file | Review of the workflow and of one failed run on purpose |

## What Takes the Place of Monitoring

| Usual part | Here |
| --- | --- |
| Error rate | Reports on GitHub, and the random input test |
| Health check | The run of one known command per answer, before each release (U5) |
| Alert | A failed check on GitHub. The scheduled quote check turns red (U2) |
| Dashboard | The list of runs on GitHub |

Service levels, traces and metrics need a service that runs. There is none.
