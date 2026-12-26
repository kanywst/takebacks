# Risks and Reasons for the Order

Why the Bolts come in the order of `bolt-plan.md`. A Bolt is one build pass over a piece of the work, ending in something that runs.

## The Approach

Two ideas decide the order (Q1):

1. **The walking skeleton first.** That is the smallest slice that works from end to end. Practices fix it, and U1 is the only unit that needs nothing else.
2. **Then the riskiest part first**, an idea from Boehm's spiral model: what could change the plan is tried before the work that rests on it.

WSJF, a score of value and urgency divided by size, is not used (Q2). The dependencies leave only two real choices, and scores for them would be guesses that look like measurements.

## What the Dependencies Leave Open

U1 comes first. U4 needs U3, and both U5 and U6 need U4. That leaves two choices.

| Choice | Decision | Reason |
| --- | --- | --- |
| Where U2 goes: any time after U1 and before U5 | Directly after U1 | It is small, and it shows whether the documentation sites answer GitHub's servers. If one refuses, the way its rules are checked changes, and U4 holds most of the rules |
| U5 or U6 after U4 | U5 | U6 does not hold up the release, and only a release brings reports from outside. The success measure needs them |

No Bolt starts before a unit that it needs, so nothing deviates from the graph. One wait is added that the graph does not ask for: Bolt 4 waits for the first run of the quote check on GitHub (Q5).

## Alternatives Rejected

| Alternative | Why not |
| --- | --- |
| Exact answers and rules first, the quote check just before the release | A refusing site would be found after its rules are written, and some of them would be thrown away |
| U2 and U3 at the same time | One person approves both, so little time is won. It can still happen in part, when the first run on GitHub waits for a go |
| A release with fewer rules, before U4 is complete | FR7.3 asks for at least 25 rules and eleven tools. Changing it needs a new decision on the requirements |
| U6 before the release | Everything it adds is Should or Could |

## Risks and Where They Are Met

| Risk | Likelihood | Impact | Met in | How |
| --- | --- | --- | --- | --- |
| A rule promises too much. This is the biggest worry (Q6) | Medium | High | Bolt 1 | The five rules are real and fully checked. A test over the whole catalogue shows that an unknown part never improves an answer, and every later rule has to pass it |
| A documentation site refuses GitHub's servers | Medium | Medium | Bolt 2 | One page of each site is fetched once from GitHub before most rules are written |
| The rule form does not fit a command | Medium | Medium | Bolt 3 | Every kind of condition is shown with a test rule before the real rules. If one is still missing, the form changes in a pull request of its own |
| Fewer than 25 commands meet the bar | Medium | High | Bolt 4 | `docs/sources.md` holds the candidates. A rule without support is left out, and the maintainer decides if the number is not reached |
| An undo from the documentation fails when tried | Low | High | Bolts 3 and 4 | Local ones are tried for real, and cloud ones say that they were not |
| Variables are harder than they look | Medium | Medium | Bolt 3 | Until then they give `DON'T KNOW`, which is never a wrong promise |
| Nobody outside uses it | Medium | Medium | Bolt 5 | The stop rule after 60 days decides |

## When the Plan Changes

| What happens | What follows |
| --- | --- |
| The maintainer does not approve the slice | Bolt 1 is changed until it is approved. Nothing else starts |
| A site refuses GitHub | The way out in `external-dependency-map.md`, before Bolt 4 starts |
| Bolt 4 needs new logic | Back to the engine first, with a test rule, then on with the rules |
| A published rule promises too much | It is fixed and released before any other work, also before Bolt 6 |

There is no deadline (C-09), so this plan gives an order and no dates.
