# Stakeholder Map

## Key Stakeholders

| Stakeholder | Priority | Interest | Source |
| --- | --- | --- | --- |
| Person who has just run a destructive command | Primary | Whether it can be undone, how, and how long is left | [Q1] [Q2] |
| Person approving an agent about to run a destructive command | Primary | Whether the command can be undone, before they approve it | [Q2] [Q5] |
| Author and maintainer | Primary | No rule promises an undo that does not exist, and the tool is worth keeping | [Q3] [Q5] |
| Outside contributors | Primary | Reporting and fixing wrong or missing rules | [Q5] |
| Authors of agent tools | Secondary | Calling takebacks from their own tool through `--json` and exit codes | [Q5] |

## Decision-Makers and Influencers

| Role | Who | Authority | Source |
| --- | --- | --- | --- |
| Decision-maker | Author and maintainer | Decides scope and priority | [Q6] |
| Influencer | Outside users who send reports | Their reports influence which rules come next | [Q6] |

## Communication Requirements

| Audience | What | When | Source |
| --- | --- | --- | --- |
| Public | Announcement of the release | At the first release only | [Q7] |

## Assumptions & Open Questions

None.
