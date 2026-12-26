# Wireframes

Built on `intent-statement.md`, `scope-document.md` and `intent-backlog.md`. Q1 to Q6 refer to `rough-mockups-questions.md`, and C-01 to C-15 to `constraint-register.md`.

takebacks has no screens, so each wireframe is one terminal output. The layout is what is proposed here. The facts in the samples come from `docs/sources.md` and from vendor pages read on 2026-12-26, and none of them is a checked rule yet. In every sample the time now is 2026-12-26 05:10.

## Layout

```text
ANSWER limit or condition (time left)      <- line 1 answers the question by itself

  check   read-only command that settles the condition    (IF only)
  undo    the steps, in order                             (when there is a way back)
  lost    what never comes back
  note    anything else to know before acting
  tried   whether we ran this undo for real
  source  "the vendor's own words"
          the page they are on
          the date we checked them

Information from vendor documentation, not a guarantee.
```

A row that has nothing to say is left out. The order serves a person who is worried and reads only the top (Q2).

Three rules hold for every answer:

- **`lost` never appears under `YES` or `UNTIL`.** If the command can destroy something for good, the answer is `IF` or `NO`.
- **The first line of `IF` names what decides the outcome.** That is the earlier setup, when there is one. When there is none but something is always lost, it is `IF you can do without <what is lost>`. When both are true, the setup goes in the first line and the rest under `lost`.
- **The last line, "not a guarantee", closes every answer that has a source** (C-15). `DON'T KNOW` and error messages have no source, so they do not carry it.

## 1. Can be undone until a time

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 2h

UNTIL 2027-01-02 03:10 (6 days 22 hours left)

  undo    aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
  note    until both steps are done, anything that uses the key fails
  tried   no, not on a real account
  source  "Before the waiting period ends, you can use CancelKeyDeletion to
          cancel the deletion of the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

Exit code: 0.

Accessibility: the first line is the heading and is complete without colour. The keyboard entry point is the shell prompt.

## 2. The same command, before it has run

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7'

UNTIL 7 days after you run it
```

The rows are the same as in 1, with one more line before the notice: `Already ran it? Add --ran 2h to see the time left.` Without `--ran`, takebacks never prints a date, because it does not know when the clock started (Q5).

Exit code: 0.

Accessibility: same as 1.

## 3. Depends on something set up before

What settles the condition can differ before and after the command runs. Without `--ran`, takebacks cannot tell which one applies, so it shows both.

```text
$ takebacks 'aws s3 rm s3://my-bucket/report.csv'

IF versioning was on for the bucket

  check   before you run it: is versioning "Enabled"?
          aws s3api get-bucket-versioning --bucket my-bucket
          already ran it: is the version you want under "Versions"?
          a delete marker alone is not enough
          aws s3api list-object-versions --bucket my-bucket --prefix report.csv
  undo    aws s3api delete-object --bucket my-bucket --key report.csv \
            --version-id <version of the delete marker>
  lost    the file, if versioning was off
          the latest content, if versioning was suspended and that content had
          the version ID "null"
  tried   no, not on a real account
  source  "When versioning is enabled, a simple DELETE cannot permanently
          delete an object."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectVersions.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

Exit code: the one for `IF`, never 0.

A bucket with suspended versioning also gets a delete marker, although the content is gone: "you'll lose the content for the null version when a delete marker replaces it" ([S3 user guide](https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectsfromVersioningSuspendedBuckets.html)). That is why the check asks for the version and not for the marker.

If a check can show only the present setting, and that setting may have changed since the command ran, a `note` says so: `this shows the setting now, not when the command ran`. If nothing can settle the condition after the run, `check` says that too.

Accessibility: the condition is in words in the first line, so a screen reader reads it before any command.

## 4. Depends on something, and has a time limit

Both facts go in the first line. The condition comes first, because without it the time means nothing.

```text
$ takebacks 'aws dynamodb delete-table --table-name orders'

IF point-in-time recovery was on, until 35 days after you run it

  check   before you run it: is point-in-time recovery "ENABLED"?
          aws dynamodb describe-continuous-backups --table-name orders
          already ran it: is there a system backup?
          aws dynamodb list-backups --table-name orders --backup-type SYSTEM
```

```text
$ takebacks 'aws dynamodb delete-table --table-name orders' --ran 2h

IF point-in-time recovery was on, until 2027-01-30 03:10 (34 days 22 hours left)

  check   is there a system backup?
          aws dynamodb list-backups --table-name orders --backup-type SYSTEM
  undo    aws dynamodb restore-table-from-backup --target-table-name orders \
            --backup-arn <backup from the check>
  lost    the table, if point-in-time recovery was off
          settings such as auto scaling, IAM policies, alarms, tags, streams
          and TTL, which have to be set again
```

With `--ran`, only the check that works after the run is shown. The deletion itself creates the system backup, so looking for one beforehand would always find nothing. The other rows follow the layout. The quote for the settings that do not come back has not been collected yet, and this rule cannot ship without it.

Exit code: the one for `IF`.

Accessibility: same as 3.

## 5. Only part of it comes back

```text
$ takebacks 'git reset --hard HEAD~3'

IF you had no uncommitted changes, until 30 days after you run it

  check   before you run it: does this print nothing?
          git status --short
          already ran it: nothing can show this any more
  undo    git reflog
          git branch rescue <commit from the reflog>
  lost    uncommitted changes, and any untracked files it overwrote
  note    the 30 days is git's default and can be configured
  tried   no
  source  "git reflog expire removes reflog entries older than this time and
          are not reachable from the current tip; defaults to 30 days."
          https://git-scm.com/docs/git-gc
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

The commits come back and the uncommitted work does not. `takebacks 'git reset --hard HEAD~3' && git reset --hard HEAD~3` therefore stops. The rule also needs a quote for the loss, for example "Overwrite all files and directories with the version from `<commit>`, and may overwrite untracked files" ([git reset](https://git-scm.com/docs/git-reset)).

When a part may be lost whatever was set up before, the first line names that part:

```text
$ takebacks 'gcloud projects delete my-project'

IF you can do without some of its data, until 30 days after you run it

  check   nothing can show in advance what will be lost
  undo    gcloud projects undelete my-project
  lost    possibly Cloud Storage and Pub/Sub data, which can go sooner
  note    billing stays off after the restore until you link it again
  tried   no, not on a real account
  source  "some services—such as Cloud Storage and Pub/Sub—might delete
          resources much sooner."
          https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

This widens `IF`. `scope-document.md` and the brief describe it as "only if something was set up before". Here it also covers a command that gives back only a part. Requirements must carry the wider meaning.

Exit code: the one for `IF`.

Accessibility: same as 3.

## 6. Can be undone, with no fixed end

```text
$ takebacks 'gh repo archive octo/demo'

YES no fixed end

  undo    gh repo unarchive octo/demo
  note    until then, the repository is read-only for everyone
  tried   no
  source  "You can also unarchive repositories that have been archived."
          https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

This command is not in `docs/sources.md` yet. It stands in for `YES` because none of the commands there is a safe example of it (see open question 5).

Exit code: 0.

Accessibility: same as 1.

## 7. Cannot be undone

The first line separates two cases that look alike but are not (C-04).

```text
$ takebacks 'aws sqs purge-queue --queue-url https://sqs.example/orders'

NO the documentation says it cannot be undone

  lost    every message in the queue
  source  "When you use the PurgeQueue action, you can't retrieve any messages
          deleted from a queue."
          https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

```text
$ takebacks 'docker volume rm pgdata'

NO way back is mentioned in the documentation

  lost    everything in the volume
  source  what the command does: "Remove one or more volumes."
          pages read, none mentions a way back:
          https://docs.docker.com/reference/cli/docker/volume/rm/
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

In the second case the quote shows only what the command does, and the output says so. Such a rule needs its own evidence:

1. A quote that describes the deletion.
2. A list of the pages that were read: at least the command's reference page, and the vendor's page on deleting or recovering that resource if there is one.
3. The date they were read.

This adds a case to point 1 of "When a Rule Is Fully Checked" in `scope-document.md`, which asks for a quote that supports whether the command can be undone. Requirements must carry it. Without it, no "not mentioned" rule could ship, and Docker, whose two collected quotes are both of this kind, would hold back the release. The case applies to `NO` only. `YES`, `UNTIL` and `IF` still need a quote that supports the undo.

Exit code: the one for `NO`.

Accessibility: `NO` is a word, not a red mark or a symbol.

## 8. The time to undo it is over

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 8d

NO the time to undo it ended 2026-12-25 05:10 (1 day ago)

  lost    the key, and any data that only this key can decrypt
  source  "Before the waiting period ends, you can use CancelKeyDeletion to
          cancel the deletion of the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

There is no `undo`, so nobody spends time on steps that no longer work.

Exit code: the one for `NO`.

Accessibility: same as 7.

## 9. Don't know

```text
$ takebacks 'foo destroy everything'

DON'T KNOW no rule for "foo destroy"

  This does not mean it is safe. Check the documentation before you run it.
  Report a missing rule: https://github.com/kanywst/takebacks/issues
```

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days $DAYS'

UNTIL at least 7 days after you run it

  note    $DAYS is not known here. 7 days is the shortest period AWS accepts.
```

A part that takebacks cannot read lowers the answer to what is certain (C-02). When nothing is certain, the answer is `DON'T KNOW` and the first line names the part it could not read. The second sample's other rows follow the layout.

The same command with `--ran 8d` has passed the shortest period but perhaps not the real one. Saying that the time is over could stop someone from saving the key, so the answer is not `NO`:

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days $DAYS' --ran 8d

DON'T KNOW the period is in $DAYS: over already, or up to 2027-01-17 05:10

  undo    try it now, it may still work:
          aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
```

Only after the longest period AWS accepts, 30 days, does the answer become `NO`.

Exit code: the one for the answer shown.

Accessibility: the first line says why in words.

## 10. Errors

No command given, exit code 2:

```text
$ takebacks
takebacks: no command given
usage: takebacks 'COMMAND' [--ran 2h] [--json]
       echo 'COMMAND' | takebacks

Use single quotes, so that your shell does not change the command first.
```

A `--ran` value that cannot be read, exit code 2:

```text
$ takebacks 'aws sqs purge-queue ...' --ran yesterday
takebacks: cannot read --ran "yesterday"
use how long ago (30m, 2h, 8d, 1d12h) or when (2026-12-26T03:10)
```

A time in the future is refused in the same way. `m`, `h` and `d` are minutes, hours and days.

takebacks itself failed, exit code 1:

```text
takebacks: internal error: <what failed>
This is not an answer about your command. Treat it as DON'T KNOW.
Report it: https://github.com/kanywst/takebacks/issues
```

All three go to standard error, with nothing on standard output.

Accessibility: the first line states the problem, the next one shows the fix.

## 11. For scripts and agents

```text
$ takebacks 'aws dynamodb delete-table --table-name orders' --ran 2h --json
{
  "answer": "IF",
  "reason": "depends-on-setup",
  "condition": "point-in-time recovery was on",
  "until": "2027-01-30 03:10",
  "seconds_left": 3016800,
  "check": {"before": null, "after": "aws dynamodb list-backups ..."},
  "undo": ["aws dynamodb restore-table-from-backup ..."],
  "lost": ["the table, if point-in-time recovery was off", "settings such as ..."],
  "note": null,
  "tried": "no",
  "source": {"quote": "...", "pages": ["..."], "checked": "2026-12-26"},
  "notice": "Information from vendor documentation, not a guarantee."
}
```

```text
$ takebacks 'docker volume rm pgdata' --json
{
  "answer": "NO",
  "reason": "not-mentioned",
  "lost": ["everything in the volume"],
  "source": {"quote": "Remove one or more volumes.", "pages": ["..."], "checked": "2026-12-26"},
  "notice": "Information from vendor documentation, not a guarantee."
}
```

`reason` tells apart the cases that the first line tells apart in words:

| Answer | Reasons |
| --- | --- |
| `IF` | Depends on setup, or part is always lost |
| `NO` | Documented, not mentioned, or time over |
| `DON'T KNOW` | No rule, or a part that could not be read |

`tried` is `yes`, `no`, or `none` when there is no undo to try, so "not tried" never looks like "no information". The second sample leaves out the empty fields to stay short. The output has no colour. Field names are a sketch: they become a promise in B-4.

Accessibility: does not apply, because programs read it.

## Exit Codes

| Result | Code |
| --- | --- |
| `YES`, `UNTIL` | 0 |
| takebacks itself failed | 1 |
| Wrong usage | 2 |
| `IF`, `NO`, `DON'T KNOW` | One code each, above 2. Requirements sets the numbers |

`takebacks '...' && ...` therefore goes on only when there is a way back that needs nothing else to be true and brings everything back (Q4).

## Appearance

- Colour is used only for the answer word, only in a terminal, and never when `NO_COLOR` is set.
- Lines fit in 80 columns where possible. Links and commands may be longer, so that they can be copied whole.
- Output is in English only (Q6).

## Assumptions & Open Questions

For Requirements Analysis to settle:

1. **Time zone.** `2027-01-02 03:10` does not say which zone it uses. Proposal: the user's local time with the offset shown, and the offset in `--json` too.
2. **Undo through support.** A Cognito user pool comes back only by asking AWS Support within 14 days, and the documentation promises only "assistance". As `UNTIL` it would exit with 0. Proposal: `IF AWS Support can restore it`, so that it does not.
3. **Several commands in one input**, such as `a && b`. Proposal: `DON'T KNOW`, naming the reason.
4. **Copying names into the undo steps.** The samples reuse `my-bucket` and `1234`. A name with special characters could make a pasted command do something else. Proposal: copy plain names only, and print a placeholder otherwise.
5. **An example of `YES`.** B-1 has to cover all five answers, but no command in `docs/sources.md` is clearly a `YES`. `terraform state rm` looked like one. Tried on 2026-12-26 with Terraform 1.17.3 on a local state, `terraform state push <backup>` was refused because the backup is older than the current state, and it worked only with `-force`, which would also discard any later change. Proposal: add `gh repo archive` to the sources, and decide the answer for `terraform state rm` when its rule is checked.
