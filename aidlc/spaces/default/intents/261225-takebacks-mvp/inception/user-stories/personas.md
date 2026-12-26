# Personas

Taken from `stakeholder-map.md` and Q1 in `user-stories-questions.md`. The names are roles, not real people. No user has been interviewed yet, so goals and pain points come from the intent and are assumptions until the first outside reports arrive.

## Ranking

| Rank | ID | Persona | Priority | Moment |
| --- | --- | --- | --- | --- |
| 1 | P1 | The person who just ran it | Primary | After the command, with the clock running |
| 2 | P2 | The person approving an agent | Primary | Before the command |
| 3 | P3 | The outside contributor | Primary | When an answer is wrong or missing |
| 4 | P4 | The author of a script or agent tool | Secondary | While building, before any command |
| 5 | P5 | The maintainer | Primary, but not a user | Every week, and before each release |

When two personas want different things, P1 comes first: that person has the least time and the most to lose.

## P1. The Person Who Just Ran It

- **Role:** developer or operator at a terminal.
- **Goals:** learn whether there is a way back, how long is left, and which command to type next.
- **Pain points:** is worried, reads only the top of a page, and may make things worse by guessing. The facts are spread over several documentation pages.
- **Context:** has the command in the shell history, and knows roughly when it ran. Often does not know how the resource was set up.
- **Is let down when:** the answer promises an undo that does not exist, or says "too late" when there is still time.

## P2. The Person Approving an Agent

- **Role:** developer who gets asked "may I run this?" by a coding agent, many times a day.
- **Goals:** decide in seconds, and say no to what cannot be taken back.
- **Pain points:** gets used to saying yes. Knows some tools well and others not at all.
- **Context:** has only the text of the command, often with variables or several commands joined together. There is still time to check a setting or make a backup.
- **Is let down when:** an answer sounds safe because takebacks missed an option.

## P3. The Outside Contributor

- **Role:** user of one of the tools who knows it better than the maintainer does.
- **Goals:** report a wrong or missing rule without learning how takebacks is built.
- **Pain points:** does not know what evidence is needed, and does not want to argue about it.
- **Context:** arrives from the output or the README. The stop rule depends on such reports.
- **Is let down when:** there is no clear place to report, or a report gets no usable result.

## P4. The Author of a Script or Agent Tool

- **Role:** developer who calls takebacks from a script, a hook or an agent.
- **Goals:** stop on anything that is not certain, and show the reason to a person.
- **Pain points:** text output that changes between versions, and tools that need credentials or a network.
- **Context:** sees an exit code first and reads the JSON when more is needed. Gets no special integration.
- **Is let down when:** a failure of takebacks looks like permission to go on.

## P5. The Maintainer

- **Role:** the only person who writes rules, checks quotes and publishes releases.
- **Goals:** no rule that promises too much, and little routine work.
- **Pain points:** documentation changes without notice.
- **Context:** appears only in the stories about keeping rules true (group 6).

## Relationships

- P2 becomes P1 when an approved command turns out to be a mistake. The same command text then gets the same answer, now with a time.
- P4 builds what P2 uses. A stop caused by an exit code ends with P2 reading the text.
- P1 and P2 become P3 when an answer is wrong or missing.
- P5 acts on what P3 reports.
