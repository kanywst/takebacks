# Logical Components: `u3-exact-answers`

Where the designs apply. Built on `performance-requirements.md`, `security-requirements.md`, `scalability-requirements.md`, `reliability-requirements.md`, `observability-requirements.md`, `tech-stack-decisions.md`, `functional-spec.md`, and C1 to C4 in `contract-summary.md`.

## Components in the Program

No component is added. The arrows between them stay those of `u1-first-answers`.

| Component | Place in the code | What this unit adds |
| --- | --- | --- |
| Start | `cmd/takebacks` | Nothing |
| CommandLine | `internal/cli` | `--json`, and the choice between the two forms |
| CommandReader | `internal/shell` | Nothing. It already marks variables, lists, wildcards and braces |
| RuleCatalogue | `internal/rules` | The rest of the rule form and its checks, the list of cases of a rule, the changes to the five shipped rules |
| AnswerEngine | `internal/engine` | Open words, possible outcomes, limits, placeholders, several results |
| Presenter | `internal/present` | Headings and brackets for several results, new first lines, the JSON |
| `internal/plain` | Belongs to AnswerEngine | Nothing |
| `internal/safe` | Belongs to Presenter | The function that hides signs in a finished JSON |

## Inside the AnswerEngine

The steps W5 to W7 each get files of their own. Each hands over a finished value and looks at nothing that comes later.

```mermaid
flowchart LR
    M[Match the words] --> D[Decide each kind of name]
    D --> L[Work out the limit]
    L --> G[Group the names]
    G --> F[Fill each group]
    F --> O[Order, worst first]
```

In words: the words are matched to a rule, or stop the answer. Each kind of name gets its possible outcomes and its answer, then its limit. Names with the same facts become one group. Each group is filled with checks, steps, losses, notes and sources. The groups are ordered last.

| Step | Gives | Cannot do |
| --- | --- | --- |
| Match | Names, options and what is open about them, or the reason to stop | Give an answer |
| Decide | Possible outcomes and one answer | Read the words again |
| Limit | The limit with both ends | Make an answer better |
| Group, fill, order | The results of C4 | Change an answer |

C4 keeps its names and types. `Limit` gets one more field, `MayStartLater`, as `entities.md` says.

## Components Around the Program

| Component | Place | Used by |
| --- | --- | --- |
| Test rules | `internal/demo` | Its own tests and those of `engine`, `present` and `cli`. The program may not import it |
| Schema of the JSON | `docs/answer.schema.json` | People who write programs for the output, and the tests of `present` and `cli` |
| Check of the schema, check that text and JSON agree | `internal/present/presenttest`. The program may not import it | The tests of `present` and `cli`. Go does not share test files between packages |
| Real values for open words, good calls | Test files of `engine` | The tests of NFR5.4 and NFR5.6 |
| Stand-ins for the tools | Made by the tests in a new folder | The tests of commands that people paste. One for `demo` is added |
| Workflow for pull requests | `.github/workflows/checks.yml` | The names of three new timing tests and one random input test. No new job |

## What a Failure Reaches

| Where it fails | What happens | What it never does |
| --- | --- | --- |
| A word cannot be judged | `DON'T KNOW` for the whole command | Leave out the word |
| One of several things cannot be decided | `DON'T KNOW` for that thing, with its heading | Hide behind the answer for the others |
| Writing the JSON crashes | Code 1, standard output is empty | Leave half an object |
| A rule has too many cases, or its open words promise too much | The tests fail. It cannot be merged | Reach a person |

## Infrastructure

None, as in U1.
