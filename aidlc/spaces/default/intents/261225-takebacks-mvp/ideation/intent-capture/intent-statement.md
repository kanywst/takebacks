# Intent Statement

## Problem Statement

After someone, or their agent, runs a destructive command, the next question is whether it can be undone, how, and how long is left. The answer is on a different page for every service, and the clock is already running while the person searches. takebacks answers both parts of the question. [desc] [Q1]

## Target Customer

- **The person who has just run the command and is worried.** They learn whether there is a way back, what it is, and how long they have. The time left and the undo come first in the output, for this person. [Q1] [Q2]
- **The person approving an agent that is about to run a destructive command.** They learn before approving whether the command can be undone. [Q1] [Q2] [Q5]

## Success Metrics

| Metric | Target | Source |
| --- | --- | --- |
| Reports of a wrong or missing rule from someone other than the author | At least 1 within 60 days of the first release | [Q3] |
| Published rules found to promise an undo that does not exist | 0 | [Q3] |

If there is no such report within 60 days and no traffic from outside, the work stops. [Q3]

## Initiative Trigger

- Agents run destructive commands more often. In April 2026 an agent deleted PocketOS's production database. [Q4]
- There are already many tools that stop a dangerous command. A few searches found none that answers, after the command has run, whether it can be undone and until when. That is weak evidence that none exists, not proof. [Q4]

## Initial Scope Signal

- **Workflow-selected scope**: `mvp` (workflow-selected). [scope]
- **Confirmed product boundary**: the first version does not block commands, run the undo, read cloud state, cover SQL, or cover calls made through an SDK or `curl`. [Q8]
- **Only checked rules ship**: a command whose rule is not fully checked by the release is left out, even if fewer than 40 commands remain. [Q8]
- **No integrations with individual agent tools**: their authors get `--json` output and exit codes only. [Q5] [Q8]

## Assumptions & Open Questions

None.
