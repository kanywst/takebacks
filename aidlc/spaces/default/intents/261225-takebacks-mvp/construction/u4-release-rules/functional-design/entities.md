# Entities: `u4-release-rules`

This unit adds rules and no new field. The form of a rule is the one in `entities.md` of `u1-first-answers` with the changes of `u3-exact-answers`, and no field of it changes. What is described here is the data that this unit brings, and the notes from which it was made.

```yaml
entities:
  - name: ReleaseRule
    owner: RuleCatalogue
    change: new instances of Rule
    description: What the documentation says about one command. Which commands these are stands in BR19.1
    attributes:
      - {name: commandName, type: text, required: true, unique: true, constraints: 'only words that a person types without an option, such as git reset and not git reset --hard'}
      - {name: vendorTool, type: text, required: true, allowed: [aws, gcloud, az, kubectl, helm, terraform, git, gh, docker, npm, rm]}
      - {name: vendorName, type: text, required: true}
      - {name: options, type: list of Option, required: false, constraints: 'every option that changes the answer, and those that are known not to change it. An option that is left out is unknown'}
      - {name: outcomes, type: list of Outcome, required: true, min: 1, constraints: 'the worst comes first when several can hold. The last one has no test'}
    constraints:
      - Every quote and every page in it stands in facts-aws.md, facts-cloud-cluster.md or facts-local.md, letter for letter
      - It has no more than 100 cases when all its words are open

  - name: SecondName
    owner: RuleCatalogue
    change: new instances of Rule
    description: The same command under another name that the documentation gives, such as kubectl delete ns
    attributes:
      - {name: commandName, type: text, required: true, unique: true}
      - {name: sameAs, type: ReleaseRule, required: true, constraints: 'everything but the name and the quote for the name is the same data, written once'}
    constraints:
      - It is not counted as one more rule

  - name: CollectedQuote
    owner: 'docs/sources.md'
    change: extended
    description: A quote with its page, as material for a rule and for a later check by a person
    attributes:
      - {name: command, type: text, required: true}
      - {name: page, type: link, required: true}
      - {name: quote, type: text, required: true, constraints: 'one sentence or usage line, letter for letter'}
      - {name: readOn, type: date, required: true}
    constraints:
      - Every quote that a shipped rule of this unit uses is among them

  - name: UndoTrial
    owner: 'the pull request and Tried in the rule'
    change: new
    description: One real run of a command and its undo
    attributes:
      - {name: command, type: text, required: true}
      - {name: undo, type: text, required: true}
      - {name: with, type: text, required: true, constraints: 'program and version, such as terraform 1.17.3'}
      - {name: on, type: date, required: true}
      - {name: cameBack, type: yes/no, required: true, constraints: 'compared with a copy or a hash made before'}
    constraints:
      - It runs in a new temporary folder and never on real data
      - A rule says that its undo was tried only when cameBack is yes for the same steps that the rule shows

relationships:
  - {from: SecondName, to: ReleaseRule, cardinality: many to 1}
  - {from: ReleaseRule, to: CollectedQuote, cardinality: many to many, note: uses}
  - {from: ReleaseRule, to: UndoTrial, cardinality: 1 to many, note: 'only for undo steps that run on this machine for free'}
```

## Summary

| Entity | In one sentence |
| --- | --- |
| ReleaseRule | One command with its cases, quotes and undo, in the existing form |
| SecondName | Another documented name of the same command, sharing the same data |
| CollectedQuote | A quote kept for people in `docs/sources.md` |
| UndoTrial | A real try of an undo, which alone allows `tried` to say yes |

## Limits of the Form That This Unit Keeps

No field of the form changes. These things cannot be written in the form. Each leads to `DON'T KNOW` and not to a wrong answer, so none of them needs a change now.

| What is missing | What happens | Affects |
| --- | --- | --- |
| Several values after one option | The second value is an unexpected word | `aws ec2 terminate-instances --instance-ids i-1 i-2` |
| A place option that is written with `=` only | It is known, but not carried over: "may lead to another place" | `terraform -chdir=DIR` |
| Names that may not hold certain signs | The command is left to U6 | `gcloud storage rm`, where `*` and `#` have a meaning of their own |
| Two kinds of things in one command | The command is left to U6 | `git push --force origin main` |
| A date as a limit | The option is left out | `--final-backup-expiry-time` of `gcloud sql instances delete` |
