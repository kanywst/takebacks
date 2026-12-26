# Scope Document

Built on `intent-statement.md`, `feasibility-assessment.md` and `constraint-register.md`. C-01 to C-15 refer to the constraint register, and Q1 to Q5 to `scope-definition-questions.md`.

## Goal of the First Version

A person who has just run a destructive command, or who is about to approve one for an agent, gives the command to takebacks and learns whether it can be undone, how, and until when. The tool never sounds more certain than its sources.

## In Scope

| Item | Priority | Source |
| --- | --- | --- |
| One answer per command: can be undone with no fixed end, can be undone until a time, only if something was set up before, cannot be undone, or don't know | Must | Intent, brief |
| The undo steps, what stays lost, and the quote and link behind the answer | Must | Intent, C-03 |
| Saying how long ago the command ran, so that the time left is shown | Must | Q2 |
| Less certainty for unknown commands, options and variables, and never more | Must | C-02 |
| Saying when documentation mentions no way back, instead of claiming that it says "no" | Must | C-04 |
| Showing whether the undo of each rule was tried for real | Must | C-06 |
| `--json` output and exit codes | Must | Q2 |
| A scheduled check that each quote is still on its page | Must | Q2, C-11 |
| At least 25 fully checked rules, with one or more for each of the eleven tools in the brief | Must | Q1 |
| `railway volume delete`, as a twelfth tool | Should | Q3 |
| The other commands in `docs/sources.md`, as far as their rules are fully checked | Should | Q1, C-07 |
| Notice that the answer is information and not a guarantee | Must | C-15 |
| Install from GitHub Releases or `go install` | Must | C-12 |
| A list of the commands the tool knows | Could | Q2 |

The eleven tools are AWS, Google Cloud, Azure, kubectl, Helm, Terraform, git, GitHub, Docker, npm and `rm`.

## Out of Scope

| Item | Source |
| --- | --- |
| Blocking commands | Intent |
| Running the undo | Intent, C-01 |
| Reading cloud state, or using any credentials | Intent, C-01 |
| SQL | Intent |
| Calls made through an SDK or `curl` | Intent |
| Integrations with individual agent tools | Intent |
| A Homebrew tap | C-12 |
| Trying cloud undo commands for real | C-06 |

A direct API call, such as the one behind the PocketOS deletion, is therefore not covered. Adding the `railway` command does not change that.

## When a Rule Is Fully Checked

A rule ships only when all of these are true (Q5):

1. A quote from official documentation supports whether the command can be undone.
2. Quotes also support the period and every condition the answer shows.
3. The options that change the answer are listed.
4. The date it was checked is recorded.
5. If the undo runs locally for free, it has been tried for real. A rule for a cloud command can ship with its undo marked as not tried.

## Release Line

- **Release**: every "Must" item is done.
- **Do not release**: there are fewer than 25 fully checked rules, or one of the eleven tools has none.

## Value Stream

| Step | What the person does | What takebacks gives | Item that delivers it |
| --- | --- | --- | --- |
| 1 | Has run a command, or is asked to approve one | Nothing yet. The clock may be running | None |
| 2 | Gives the command, and how long ago it ran | It reads the text and runs nothing | B-1 |
| 3 | Reads the first line | Whether there is a way back, and until when | B-1, B-3 |
| 4 | Reads the rest | The undo steps, the condition to check, and what stays lost | B-1, B-3 |
| 5 | Doubts the answer | The vendor's own words, a link, and the date it was checked | B-1, B-2 |
| 6 | Acts | They run the undo themselves, or refuse the agent's request | Outside the tool |
