# Logical Components: `u1-first-answers`

Where the designs for speed, security, reliability and observability apply. Built on `performance-requirements.md`, `security-requirements.md`, `scalability-requirements.md`, `reliability-requirements.md`, `observability-requirements.md`, `tech-stack-decisions.md`, `functional-spec.md`, and the contracts C3, C4 and C7 in `contract-summary.md`.

## Components in the Program

| Component | Place in the code | May use | Carries |
| --- | --- | --- | --- |
| Start | `cmd/takebacks` | CommandLine | Hands over arguments, streams, environment, clock and time zone. Ignores `SIGPIPE`. Ends with the code it gets |
| CommandLine | `internal/cli` | AnswerEngine, RuleCatalogue, Presenter | Limits for the input, the one place where crashes are caught, exit codes |
| CommandReader | `internal/shell` | Nothing | One pass, a counter for nested signs |
| RuleCatalogue | `internal/rules` | Nothing | Plain values, the completeness check for the tests |
| AnswerEngine | `internal/engine` | CommandReader, RuleCatalogue | The verdict that starts as `DON'T KNOW`, plain names, finished commands |
| Presenter | `internal/present` | AnswerEngine and RuleCatalogue, only their types | Safe text, 80 columns, colour |

Two small packages belong to these components and are no components of their own. They use nothing of ours:

| Package | Belongs to | Used by | Holds |
| --- | --- | --- | --- |
| `internal/plain` | AnswerEngine | AnswerEngine | The type for a plain name, and the check that makes one |
| `internal/safe` | Presenter | Presenter, CommandLine | The type for a text that may be printed, and the function that makes one |

```mermaid
flowchart TD
    Start --> CommandLine
    CommandLine --> AnswerEngine
    CommandLine --> Presenter
    CommandLine --> RuleCatalogue
    AnswerEngine --> CommandReader
    AnswerEngine --> RuleCatalogue
    Presenter -. types .-> AnswerEngine
    Presenter -. types .-> RuleCatalogue
```

In words: the arrows go one way. CommandReader and RuleCatalogue know no other part. A test checks these arrows and the two small packages, together with the list of allowed packages.

## What a Failure Reaches

| Where it fails | What happens | What it never does |
| --- | --- | --- |
| CommandReader does not understand a text | `DON'T KNOW` with the piece | Guess |
| A rule is incomplete | The tests fail. It cannot be merged | Reach a person |
| AnswerEngine crashes | CommandLine catches it: code 1 | Give an answer |
| Presenter crashes, or the output fails | The same | Leave half an answer without code 1 |

One run is one process. A failure reaches only that run.

## Components Around the Program

| Component | Place | Used by |
| --- | --- | --- |
| Stand-ins for `aws`, `gh` and `docker` | Made by the tests in a new folder | The tests of commands that people paste |
| Samples that break the rules on purpose | A test data folder, which is not part of the program | The tests of NFR2.1 and NFR2.2 |
| Made-up rules | The tests | NFR1.4, and the cases that no shipped rule shows |
| Workflow for pull requests | `.github/workflows/` | GitHub |

## What Is Shared

| Shared | Between | Rule |
| --- | --- | --- |
| RuleCatalogue | `takebacks` and, from U2 on, the quote check | Read only. C5 names the two lists that U2 gets |
| The workflow for pull requests | All units | U2 to U6 add tests, and jobs only when needed |

## Infrastructure

The program needs none: no computer, network, database, queue or secret. What runs elsewhere is the workflow on GitHub's runners, which Infrastructure Design describes.
