# Entities: `u6-more-rules`

This unit adds rules, two fields to the form of a rule, and the list of the commands. The form is the one in `entities.md` of `u1-first-answers` with the changes of `u3-exact-answers`. Everything that is not named here stays as it is.

```yaml
entities:
  - name: MoreRule
    owner: RuleCatalogue
    change: new instances of Rule
    description: What the documentation says about one of the commands that U4 left without a rule. BR26.1 names them
    attributes:
      - {name: commandName, type: text, required: true, unique: true}
      - {name: vendorTool, type: text, required: true, allowed: [aws, gcloud, bq, az, git, railway]}
      - {name: vendorName, type: text, required: true}
      - {name: options, type: list of Option, required: false, constraints: 'an option that is left out is unknown'}
      - {name: outcomes, type: list of Outcome, required: true, min: 1}
    constraints:
      - Every quote and every page in it stands in facts-more-rules.md, letter for letter
      - It meets every constraint of ReleaseRule in entities.md of u4-release-rules

  - name: ThingSource
    owner: RuleCatalogue
    change: two new fields
    description: Where the names of the things stand and what they look like
    attributes:
      - {name: signsNotCovered, type: text, required: false, default: empty, constraints: 'each sign once. A name that holds one of them is not covered, see BR26.2'}
      - {name: firstWord, type: placeholder name, required: false, default: empty, constraints: 'only when the names are words. The first word is then no thing, but says where, see BR26.3'}
    constraints:
      - A sign in signsNotCovered stands in no fixed text of a pattern of the same rule
      - firstWord differs from the named parts of the patterns

  - name: Placeholder
    owner: RuleCatalogue
    change: one new value
    description: A place in a command that is filled in later
    attributes:
      - {name: filledFrom, type: choice, required: true, allowed: [thing part, option value, person, first word], constraints: 'first word is new, and fits only a rule with firstWord'}

  - name: CommandList
    owner: Command line
    change: new
    description: The names of all commands with a rule, as text
    attributes:
      - {name: names, type: list of text, required: true, unique: true, constraints: 'every commandName of the shipped catalogue, A to Z'}

relationships:
  - {from: CommandList, to: MoreRule, cardinality: 1 to many, note: 'and to every other shipped rule'}
  - {from: ThingSource, to: Placeholder, cardinality: 1 to many, note: 'firstWord fills a placeholder of undo steps, checks and notes'}
```

## Summary

| Entity | In one sentence |
| --- | --- |
| MoreRule | One of the 11 remaining commands with its cases, quotes and undo |
| ThingSource | Can now say which signs in a name are not covered, and that the first word is a place |
| Placeholder | Can now be filled with that first word |
| CommandList | What `takebacks --list` prints |

## Limits of the Form That Stay

Each leads to `DON'T KNOW` and not to a wrong answer.

| What is missing | Affects |
| --- | --- |
| An option that may stand with or without a value | `--force-with-lease=main:abc123` of `git push`, `--table=true` of `bq rm` |
| A date as a limit | `--final-backup-expiry-time` of `gcloud sql instances delete` |
| A pattern that belongs to one option only | `gs://bucket` alone, which `gcloud storage rm` takes only with `--recursive` |
