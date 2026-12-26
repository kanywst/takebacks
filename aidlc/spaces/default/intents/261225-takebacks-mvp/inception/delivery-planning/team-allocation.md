# Team Allocation

Who is planned to build what. A Bolt is one build pass over a piece of the work, ending in something that runs. The Bolts are described in `bolt-plan.md`.

## Who Is There

There is one maintainer and no other team. Team Formation is not part of this plan, so the default applies: the AI developer agent of AI-DLC, `aidlc-developer-agent`, is planned for every Bolt. The maintainer decides and approves.

## Assignment

| Bolt | Unit | Planned builder | What only the maintainer does |
| --- | --- | --- | --- |
| 1 | `u1-first-answers` | aidlc-developer-agent | Approves the verification command and the slice. Gives the go for the first pull request and for the required checks on GitHub |
| 2 | `u2-quote-check` | aidlc-developer-agent | Gives the go for the first run on GitHub |
| 3 | `u3-exact-answers` | aidlc-developer-agent | Approves the result |
| 4 | `u4-release-rules` | aidlc-developer-agent | Decides about a rule whose quotes are in doubt. Gives the go for each pull request |
| 5 | `u5-release` | aidlc-developer-agent | Gives the go for the tag and the release |
| 6 | `u6-more-rules` | aidlc-developer-agent | Decides whether the list of commands is built |

In every Bolt the maintainer also approves the design papers and the code plan before code is written, and gives the go for each push and pull request.

## Skills Each Bolt Needs

| Bolt | Most needed |
| --- | --- |
| 1 | Go, shell quoting rules, reading vendor documentation closely |
| 2 | Go, HTML as plain text, GitHub Actions |
| 3 | Go, reasoning about what is certain when a value is unknown |
| 4 | Reading vendor documentation closely, and git, Docker and the other local tools to try an undo |
| 5 | GitHub Actions and releases, writing for people who are new to the tool |
| 6 | The same as Bolt 4 |

## Limits

- One person approves everything, so Bolts go one after another. Two at the same time would only wait for the same approval.
- The builder and the first reader of a rule are both AI. The maintainer therefore looks at the quote next to the answer for each rule, and the quote check compares the quote with its page.
- No second human reviewer is planned. Practices say that none is needed.
