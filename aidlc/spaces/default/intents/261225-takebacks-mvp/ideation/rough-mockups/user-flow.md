# User Flow

Built on `intent-statement.md`, `scope-document.md` and `intent-backlog.md`. The outputs named here are drawn in `wireframes.md`.

## Entry Points

| Who | When | How they start |
| --- | --- | --- |
| The person who has just run the command | After, with the clock running | `takebacks 'COMMAND' --ran 2h` |
| The person approving an agent | Before the command runs | `takebacks 'COMMAND'` |
| A script or an agent | Before the command runs | `takebacks 'COMMAND' --json`, or the exit code alone |

A command that is hard to quote can come in on standard input instead (Q1).

## From Command to Answer

```text
             +--------------------------+
             | Command text comes in    |
             +--------------------------+
                          |
                          v
             +--------------------------+  no    +----------------------+
             | Is there a command, and  |------->| Usage message        |
             | are the options valid?   |        | exit 2               |
             +--------------------------+        +----------------------+
                          | yes
                          v
             +--------------------------+  no    +----------------------+
             | Is there a rule, and can |------->| DON'T KNOW           |
             | anything be certain?     |        | names the reason     |
             +--------------------------+        +----------------------+
                          | yes
                          v
             +--------------------------+  yes   +----------------------+
             | No way back, or is the   |------->| NO                   |
             | time already over?       |        | says which           |
             +--------------------------+        +----------------------+
                          | no
                          v
             +--------------------------+  yes   +----------------------+
             | Does it depend on setup, |------->| IF condition         |
             | or lose a part for good? |        | plus limit, if any   |
             +--------------------------+        +----------------------+
                          | no
                          v
             +--------------------------+  yes   +----------------------+
             | Is there a time limit?   |------->| UNTIL limit          |
             |                          |        | exit 0               |
             +--------------------------+        +----------------------+
                          | no
                          v
             +--------------------------+
             | YES                      |
             | exit 0                   |
             +--------------------------+
```

In words: takebacks first rules out wrong usage, then anything it is not certain about, then anything that cannot be undone or is too late. Only then does it look at conditions, partial loss and time limits. `YES` is what remains, so it can never be a default. takebacks runs nothing and contacts nothing at any point.

## The Person Who Just Ran It

1. They paste the command and say how long ago it ran.
2. They read the first line: is there a way back, and how long is left?
3. For `IF`, they run the check for "already ran it" themselves. It only reads.
4. They run the undo steps themselves, in order.
5. If they doubt the answer, they open the link and compare the quote.

The most important moment is step 2. Everything a person needs to decide what to do next is in that line.

## The Person Approving an Agent

1. The agent asks to run a destructive command.
2. They give the same command text to takebacks, without `--ran`.
3. `YES` or `UNTIL`: they know the way back before they approve.
4. `IF`: they run the check for "before you run it", and approve only if the condition holds. For `IF you can do without ...` there is nothing to check: they decide whether they can accept the loss.
5. `NO` or `DON'T KNOW`: they refuse, or make a backup first.

A script does the same with the exit code: it goes on only with 0, which means that everything comes back and nothing else has to be true.

## Order of Information

| Order | What | Why it is there |
| --- | --- | --- |
| 1 | Answer, limit or condition, time left | The question itself |
| 2 | Check | For `IF`, nothing else matters until this is known |
| 3 | Undo | What to do while there is time |
| 4 | Lost, note | What never comes back, and what else to know |
| 5 | Tried, source, date | How far to trust the answer |
| 6 | Notice | It is information, not a guarantee |

## Where Each Part Is Built

| Part | Backlog item |
| --- | --- |
| All five answers, time left, wrong usage | B-1 |
| The quote staying true | B-2 |
| Enough rules that `DON'T KNOW` is rare for the eleven tools | B-3, B-6 |
| `--json` and exit codes as a promise | B-4 |
| The notice and the link for reporting a wrong rule | B-5 |

## Accessibility

- Every step works from the keyboard at a shell prompt.
- The meaning is in words and in reading order, never in colour or position alone.
- No output moves, updates in place or waits for a key.
