# Intent Backlog

Ordered riskiest first (Q4 in `scope-definition-questions.md`), with MoSCoW priorities. The boundary is in `scope-document.md`.

## Items

| Order | ID | Item | Priority | Depends on | Risk it removes |
| --- | --- | --- | --- | --- | --- |
| 1 | B-1 | Thin version from end to end: a command goes in and an answer comes out, with a few rules that cover all five kinds of answer | Must | None | Whether a command can be read safely, and whether the answer is clear |
| 2 | B-2 | Scheduled quote check, run from GitHub Actions | Must | B-1 | Whether documentation sites answer GitHub's servers |
| 3 | B-3 | Remaining rules, up to at least 25 with all eleven tools covered | Must | B-1 | Whether enough rules can pass the "fully checked" bar |
| 4 | B-4 | `--json` output and exit codes, as a stable promise to scripts and agents | Must | B-1 | Whether an agent can act on the answer safely |
| 5 | B-5 | First release: builds, install instructions, the no-guarantee notice, and a way to report a wrong rule | Must | B-1 to B-4 | Whether people outside can use it and report on it |
| 6 | B-6 | More rules from `docs/sources.md`, including `railway volume delete` | Should | B-3 | None. It widens coverage |
| 7 | B-7 | List of the commands the tool knows | Could | B-1 | None |

## Not This Time

A Homebrew tap, integrations with individual agent tools, SQL, SDK and `curl` calls, reading cloud state, running the undo, and blocking commands.

## Dependencies

- B-1 comes first, because every other item needs a rule that works from end to end.
- B-2 and B-3 can go on side by side. If B-2 shows that a site refuses requests from GitHub, the rules that use that site need another way to be checked, so B-2 starts first.
- B-4 is started in B-1 and becomes a promise only when all five kinds of answer are settled.
- B-6 and B-7 do not hold up the release.

## Items Carried Forward

These go to requirements:

- What counts as "traffic from outside" in the 60-day stop rule.
- How an "only if" answer looks, and which exit code it gives.
