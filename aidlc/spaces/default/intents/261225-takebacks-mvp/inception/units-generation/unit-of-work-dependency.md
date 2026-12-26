# Unit Dependencies

Which unit needs which. This file says what is possible. Which order is best is decided in Delivery Planning.

## Dependency Graph

```yaml
units:
  - name: u1-first-answers
    kind: service
    depends_on: []
  - name: u2-quote-check
    kind: service
    depends_on: [u1-first-answers]
  - name: u3-exact-answers
    kind: service
    depends_on: [u1-first-answers]
  - name: u4-release-rules
    kind: library
    depends_on: [u3-exact-answers]
  - name: u5-release
    kind: packaging
    depends_on: [u2-quote-check, u3-exact-answers, u4-release-rules]
  - name: u6-more-rules
    kind: library
    depends_on: [u4-release-rules]
```

```mermaid
graph TD
  U2[u2-quote-check] --> U1[u1-first-answers]
  U3[u3-exact-answers] --> U1
  U4[u4-release-rules] --> U3
  U5[u5-release] --> U2
  U5 --> U3
  U5 --> U4
  U6[u6-more-rules] --> U4
```

In words: an arrow means "needs". U2 and U3 need U1. U4 needs U3. U5 needs U2, U3 and U4. U6 needs U4. U1 needs nothing, and there is no cycle.

## Why Each Edge Exists

| Unit | Needs | Because |
| --- | --- | --- |
| U2 | U1 | It reads the quotes of real rules, through the function in U1 that lists them |
| U3 | U1 | It widens the engine, the rule form and the output that U1 creates |
| U4 | U3 | Its rules use conditions, periods and options that work only after U3, such as "until", "at least" and `git -C`. Their tests run through the engine |
| U5 | U2 | A release needs a passing quote check on its commit |
| U5 | U3 | The README shows `--json`, and the release makes its format a promise |
| U5 | U4 | A release needs at least 25 rules |
| U6 | U4 | Its work is what U4 leaves without a rule. Before U4 is done, nobody knows which commands those are |

In the proposal for this step U6 needed only U3. While the stories were being assigned, AC2.9.2 showed that U6 covers what is left "after US2.8", so it needs U4.

## The First Unit Is the Slice

`u1-first-answers` is the only unit without a dependency, so it always comes first. It runs without any later unit: it reads real commands, uses real rules, prints real answers and sets the exit codes. What it cannot handle yet gives `DON'T KNOW`, which is also the right answer of the finished tool when it is not certain.

The end-to-end check runs the built program with the commands in AC2.5.1 to AC2.5.5 and compares the first line and the exit code. The maintainer then approves the slice before any other unit starts.

## Integration Points

All of them are Go types and function calls inside one module, apart from the last three. Contract Design settles their exact form.

| Point | Made by | Used by | What passes |
| --- | --- | --- | --- |
| Rule form | U1, completed by U3 | U4, U6 | A rule as data, checked for completeness in the tests |
| List of quotes and pages | U1 | U2 | Every quote, its page and its date, also command quotes, and the pages read |
| Question and answer | U1, completed by U3 | Output in U1 and U3 | The answer with its results, limits and unknown facts |
| Test rules | U1, U3 | Tests of U1 and U3 | A catalogue that never ships |
| JSON output and exit codes | U1 for the codes, U3 for JSON | Scripts and agents outside | One object with a format version |
| Quote check on a commit | U2 | U5 | Passed or failed, for one commit, with its time |
| Built program | U1, U3, U4, U6 | U5 | One command that builds it, and its version |

U3 may add places in a rule where a quote can stand. The list of quotes is made inside RuleCatalogue, so it follows by itself, and U2 does not change.

## What Can Go On Side by Side

| Units | Possible when | Note |
| --- | --- | --- |
| U2 and U3 | U1 is done | They touch different components |
| U2 and U4 | U3 is done | A site that refuses GitHub is found while the rules are being written |
| U2 and U6 | U4 is done | They touch different components |
| U5 and U6 | U2 and U4 are done | U5 releases what is on `main`, so rules of U6 that are merged by then are in the release, and the others follow in the next one |

More than one order fits the graph. For example U1, U2, U3, U4, U5, U6 and U1, U3, U4, U6, U2, U5 both do.

With one maintainer, going on side by side means that one unit can move while another waits for an approval or for a run on GitHub.
