# Brief

The input for the first AI-DLC intent. Everything under "Proposed" is open to change at the approval gates.

## Problem

Someone, or their agent, runs a destructive command. The next question is always the same: can I get it back, and how long do I have? The answer is on a different page for every service, and it is often surprising:

- A deleted KMS key can be saved for 7 to 30 days. `cancel-key-deletion` leaves it disabled, so there is a second step.
- A deleted Cognito user pool can be restored within 14 days, but only by contacting AWS Support.
- A deleted DynamoDB table has a free 35-day backup, but only if point-in-time recovery was on before the delete.
- `aws s3 rm` can be undone if the bucket had versioning. If not, it cannot.

The clock is already running while you search.

## What exists (checked 2026-12-26)

| Tool | Stars | What it answers |
| --- | --- | --- |
| [destructive_command_guard](https://github.com/Dicklesworthstone/destructive_command_guard) | 6462 | Should this command be blocked? |
| [cc-safety-net](https://github.com/kenryu42/cc-safety-net) | 2289 | Should this command be blocked? |
| [revoco](https://github.com/rsh1k/revoco) | 1 | Undo for actions that already go through its own policy layer |

Blocking is crowded. A few GitHub and web searches found no tool that takes a plain command and gives the undo window and the undo command. That is weak evidence of absence, not proof.

## Who it is for

1. A person who has just run the command and is worried.
2. An agent, or a person approving one, about to run it.

## Proposed

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 2h

UNTIL 2027-01-02 03:10

  undo    aws kms cancel-key-deletion --key-id <key>
          aws kms enable-key --key-id <key>
  lost    anything that tried to use the key while it was pending deletion
  source  "you can use CancelKeyDeletion to cancel the deletion of the KMS key"
          docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
```

Verdicts:

| Verdict | Meaning |
| --- | --- |
| `YES` | Can be undone, with no fixed end |
| `UNTIL` | Can be undone for a fixed time |
| `IF` | Only if something was set up beforehand. Shows a read-only command that tells you |
| `NO` | No takebacks |
| `DON'T KNOW` | No rule for this command. Never shown as safe |

Constraints:

- It never runs the command, never calls a cloud and needs no credentials.
- An unknown command, an unknown flag or a `$VARIABLE` that could change the answer never produces a better verdict than what is certain.
- Each rule has a source URL, an exact quote and the date it was checked. A scheduled job checks that the quote is still on the page.
- When the docs describe a deletion and mention no way back, the output says so. It does not claim that the docs say "no".
- One Go binary. Exit codes and `--json` for scripts and agents.

First commands, about 40: AWS, Google Cloud, Azure, kubectl, Helm, Terraform, git, GitHub, Docker, npm and `rm`. The quotes collected so far are in [sources.md](sources.md).

## Out of scope for the first version

Blocking commands, running the undo, reading cloud state, SQL, and calls made through an SDK or `curl`.

## How we will know it is worth keeping

- Someone other than the author reports a wrong or missing rule within 60 days of the first release.
- If nobody does, and there is no traffic from outside, stop.

## Open questions

- Is the main moment before the command or after it? The output order depends on it.
- Is `IF` clear enough, or should it name the condition in the first line?
- What should the exit code be for `IF` when an agent calls it?
