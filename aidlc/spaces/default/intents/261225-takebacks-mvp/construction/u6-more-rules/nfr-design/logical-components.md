# Logical Components: `u6-more-rules`

Where the design applies. Built on `security-requirements.md`, `tech-stack-decisions.md`, `functional-spec.md`, and C1, C3 and C5 in `contract-summary.md`.

## Components in the Program

No component is added, and the arrows between them stay.

| Component | Place in the code | What this unit adds |
| --- | --- | --- |
| RuleCatalogue | `internal/rules` | Two fields in `ThingSource`, one source for a placeholder, their checks, 11 rules and their second names |
| AnswerEngine | `internal/engine` | The two additions, in `match.go` and `fill.go` |
| Command line | `internal/cli` | `--list`, in `arguments.go`, `run.go` and `messages.go` |
| All others | | Nothing |

## Files of the Rules

| File | Has |
| --- | --- |
| One for each command, such as `git_push.go` | The rule |
| `bq.go` and `railway.go` | The rule of the tool with its options, because each tool has one command |
| `aws.go`, `gcloud.go`, `az.go`, `git.go` | What the rules of the tool share, as today. The `gcloud kms` options stand in the file of their rule |
| `names.go` | Nothing new. The five second names of `railway volume delete` use `withName` |
| `shipped.go` | The list, A to Z |

## Components Around the Program

| Component | Place | What changes |
| --- | --- | --- |
| Test rules | `internal/demo` | One rule with signs and a first word |
| Tests and their lists | Test files of `rules`, `engine`, `cli` and `quotecheck` | As `security-design.md` says |
| Collection for people | `docs/sources.md` | The quotes of each new rule |
| README | `README.md` | The new commands in the table, and `--list` |
| Quote check | `cmd/quotecheck` | Nothing. It reads the rules from the catalogue |

## What a Failure Reaches

| Where it fails | What happens | What it never does |
| --- | --- | --- |
| A sign is missing in a rule | The name is read as one thing, and an undo step for it is shown | Reach a person, if the reviewer of NFR5.16 or the expected answers find it. No test can know a sign that nobody wrote down |
| `FirstWord` is missing in a rule | The remote counts as a thing. The expected answers fail | Reach a person |
| One of the two additions is wrong | Rules without the new fields do not go through it | Touch the 32 rules that exist |
| `--list` is wrong | The test against the list by hand fails | Change an answer |
| A new rule is wrong | Only its command gives a wrong answer. It is corrected in a new version | Touch other rules, except those that share its options |

## Infrastructure

None, as in U1.
