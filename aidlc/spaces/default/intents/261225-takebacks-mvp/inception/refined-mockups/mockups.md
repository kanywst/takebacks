# Refined Mockups

Built on `wireframes.md`, `user-flow.md`, `stories.md`, `requirements.md` and `team-practices.md`. Q1 to Q4 are the answers in `refined-mockups-questions.md`. Where this file and `wireframes.md` differ, this file is the later one.

takebacks has no screens. Each mockup is the exact output for one input. The parts are specified in `interaction-spec.md`.

In every sample the time now is 2026-12-26 05:10 at offset +09:00. The quotes were found on the linked pages on 2026-12-26 or 2026-12-27, but no sample is a finished rule: each rule still has to meet the checklist in `stories.md`.

## What Changed Since the Rough Mockups

| Change | Origin |
| --- | --- |
| Times show the offset, such as `+09:00` | FR4.3 |
| Each quote in `source` is under the claim it supports | FR5.6 |
| Each command is on one line, however long | Q2 |
| `rm` has its own first line, the fourth form of `NO` | Q1, FR3.6 |
| `git reset --hard` shows no time limit. The 30 days moved to a `note` | AC2.8.3 |
| `aws s3 rm` has a `note` about lifecycle rules, with a command that shows them | AC3.2.6 |
| A `DON'T KNOW` with undo steps also has `source` and the notice | FR5.9 |
| JSON fields are always present, with a list called `unknown` | Q4 |

## 1. `UNTIL`: Can Be Undone for a Fixed Time

Stories: US1.1, US1.2, US2.4, US3.1.

### 1a. After it ran

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 2h

UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)

  undo    aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
  note    until both steps are done, anything that uses the key fails
  tried   no, not on a real account
  source  it can be undone:
          "Before the waiting period ends, you can use CancelKeyDeletion to
          cancel the deletion of the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-26

          the period:
          "you can specify a waiting period of 7-30 days."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-26

          the key has to be enabled again:
          "When this operation succeeds, the key state of the KMS key is
          Disabled."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

Exit code 0.

### 1b. Before it runs

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7'

UNTIL 7 days after you run it
```

The rows are the same as in 1a. One line is added above the notice, after an empty line:

```text
Already ran it? Add --ran 2h to see the time left.
```

This line appears whenever the answer has a time limit and `--ran` is missing, also under `IF` and in 1c. Exit code 0.

### 1c. The period is in a variable

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days $DAYS'

UNTIL at least 7 days after you run it

  undo    aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
  note    $DAYS is not known here. 7 days is the shortest period AWS accepts.
          until both steps are done, anything that uses the key fails
```

The other rows are the same as in 1a. With `--ran 2h` the first line is `UNTIL at least 2027-01-02 03:10 +09:00 (6 days 22 hours left)`. Exit code 0.

## 2. `YES`: Can Be Undone, With No Fixed End

Stories: US2.5.

```text
$ takebacks 'gh repo archive octo/demo'

YES no fixed end

  undo    gh repo unarchive octo/demo
  note    until then, the repository is read-only for everyone
  tried   no
  source  it can be undone:
          "You can also unarchive repositories that have been archived."
          https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

Exit code 0. With `--ran` the output is the same, because nothing depends on the time.

## 3. `IF`: Something Else Has to Be True

Stories: US3.2, US3.4, US2.6, US2.8.

### 3a. It depends on an earlier setup

```text
$ takebacks 'aws s3 rm s3://my-bucket/report.csv'

IF versioning was on for the bucket

  check   before you run it: is the status "Enabled"?
          aws s3api get-bucket-versioning --bucket my-bucket
          already ran it: is the version you want under "Versions"?
          a delete marker alone is not enough
          aws s3api list-object-versions --bucket my-bucket --prefix report.csv
  undo    aws s3api delete-object --bucket my-bucket --key report.csv --version-id <delete-marker-version>
  lost    the file, if versioning was off
          the latest content, if versioning was suspended and that content had
          the version ID "null"
  note    a lifecycle rule can delete old versions for good. This shows the
          rules. The error "NoSuchLifecycleConfiguration" means there are none:
          aws s3api get-bucket-lifecycle-configuration --bucket my-bucket
  tried   no, not on a real account
  source  it can be undone if versioning was on:
          "When versioning is enabled, a simple DELETE cannot permanently
          delete an object."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectVersions.html
          checked 2026-12-26

          the undo:
          "To undelete the object, you must delete this delete marker."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/ManagingDelMarkers.html
          checked 2026-12-27

          lost if versioning was off:
          "If your bucket is unversioned, you can specify the object's key in
          the Delete API operations and Amazon S3 will permanently delete the
          object."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjects.html
          checked 2026-12-27

          lost if versioning was suspended:
          "you'll lose the content for the null version when a delete marker
          replaces it."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectsfromVersioningSuspendedBuckets.html
          checked 2026-12-26

          a lifecycle rule can end it early:
          "Use this action to direct Amazon S3 to permanently delete noncurrent
          versions of objects."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/intro-lifecycle-rules.html
          checked 2026-12-27

Information from vendor documentation, not a guarantee.
```

Exit code 3. This is the longest output of the first slice. The first line and the check stay at the top, so a person who stops reading there has what they need.

### 3b. The same command, after it ran

Only the check that still works is shown, without the words "already ran it". Every other row is the same as in 3a.

```text
$ takebacks 'aws s3 rm s3://my-bucket/report.csv' --ran 2h

IF versioning was on for the bucket

  check   is the version you want under "Versions"?
          a delete marker alone is not enough
          aws s3api list-object-versions --bucket my-bucket --prefix report.csv
```

### 3c. Only a default period, not a promise

```text
$ takebacks 'git -C ../site reset --hard HEAD~3'

IF you had no uncommitted changes

  check   before you run it: does this print nothing?
          git -C ../site status --short
          already ran it: nothing can show this any more
  undo    git -C ../site reflog
          git -C ../site branch rescue <commit-from-the-reflog>
  lost    uncommitted changes, and any untracked files it overwrote
  note    git keeps the old commits for 30 days by default. A setting can make
          that shorter, and no output means the default:
          git -C ../site config --get gc.reflogExpireUnreachable
  tried   no
  source  the old commits stay for a while:
          "git reflog expire removes reflog entries older than this time and
          are not reachable from the current tip; defaults to 30 days."
          https://git-scm.com/docs/git-gc
          checked 2026-12-26

          what is lost:
          "Overwrite all files and directories with the version from <commit>,
          and may overwrite untracked files."
          https://git-scm.com/docs/git-reset
          checked 2026-12-27

Information from vendor documentation, not a guarantee.
```

Exit code 3. `tried` changes to the date and the git version once the undo has been tried, which this rule needs before it ships (AC2.8.2). With `--ran`, `check` is one line, and the first sentence of the `note` changes:

| `--ran` | `check` | First sentence of `note` |
| --- | --- | --- |
| Not given | As above | `git keeps the old commits for 30 days by default.` |
| `29d` | `nothing can show this any more` | `git's default of 30 days has not passed yet.` |
| `30d` or more | `nothing can show this any more` | `git's default of 30 days has passed, so the commits may be gone.` |

### 3d. The other forms of `IF`

They use the same rows. Only the first line differs. One that is longer than 80 columns continues on the next line, as `interaction-spec.md` describes. The first form is `aws s3 rm` above. The ones from a real command come with the story that ships its rule.

| Case | First line | Shown by |
| --- | --- | --- |
| A setup and a time limit, before | `IF point-in-time recovery was on, until 35 days after you run it` | `aws dynamodb delete-table`, AC2.6.6 |
| The same, with `--ran 2h` | `IF point-in-time recovery was on, until 2027-01-30 03:10 +09:00 (34 days 22 hours left)` | AC2.6.6, AC3.2.3 |
| Only someone else can do it | `IF AWS Support can restore it, until 14 days after you run it` | `aws cognito-idp delete-user-pool`, AC2.6.2 |
| A process can end it early | `IF the cleanup job has not removed it yet` | Test rule, AC3.2.7 |
| A part is always or possibly lost | `IF you can do without some of its data, until 30 days after you run it` | `gcloud projects delete`, AC2.6.7 |

When nothing can settle the condition, `check` is the one line `nothing can show this in advance`, or `nothing can show this any more` after the run. When a check shows only today's setting, the line under its command is `this shows the setting now, not when the command ran` (AC3.2.4).

## 4. `NO`: Four Forms

Stories: US2.5, US2.8, US3.3, US3.4. All have exit code 4 and none has an `undo` row.

### 4a. The documentation says so

```text
$ takebacks 'aws sqs purge-queue --queue-url https://sqs.example/orders'

NO the documentation says it cannot be undone

  lost    every message in the queue
  source  it cannot be undone:
          "When you use the PurgeQueue action, you can't retrieve any messages
          deleted from a queue."
          https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

### 4b. The documentation does not mention a way back

```text
$ takebacks 'docker volume rm pgdata cache'

NO way back is mentioned in the documentation

  lost    everything in the volumes pgdata and cache
  source  what the command does:
          "Remove one or more volumes."
          https://docs.docker.com/reference/cli/docker/volume/rm/
          checked 2026-12-26

          pages read, none mentions a way back:
          https://docs.docker.com/reference/cli/docker/volume/rm/
          read 2026-12-26

Information from vendor documentation, not a guarantee.
```

With one name, the `lost` row is `everything in the volume pgdata`. A name that is not a plain name is not repeated: `everything in the volumes`.

### 4c. Only a chance

```text
$ takebacks 'rm -rf build'

NO dependable way back, only a chance to recover some of it

  lost    everything that was deleted, unless a recovery happens to work
  source  only a chance:
          "Note that if you use rm to remove a file, it might be possible to
          recover some of its contents, given sufficient expertise and/or
          time."
          https://manpages.debian.org/bookworm/coreutils/rm.1.en.html
          checked 2026-12-26

Information from vendor documentation, not a guarantee.
```

### 4d. The time is over

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 8d

NO the time to undo it ended 2026-12-25 05:10 +09:00 (1 day ago)

  lost    the key, and any data that only this key can decrypt
```

`source` and the notice are the same as in 1a, without the quote about enabling the key. With `--ran 7d`, the end is now, and the first line ends with `(just now)`. That wording is used for anything under one minute.

### 4e. Several things with different answers

Stories: US2.3. The name goes in brackets after the answer that applies to it. `demo delete` is a test rule.

```text
$ takebacks 'demo delete never/a unknown/b'

NO the documentation says it cannot be undone (never/a)
```

```text
$ takebacks 'demo delete week/a month/b'

UNTIL 7 days after you run it (week/a)
```

With `--ran`, the name comes after the time left: `UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left) (week/a)`. When all things have the same answer, as in 4b, no name is shown.

## 5. `DON'T KNOW`: Nothing Better Is Certain

Stories: US2.1, US2.2, US3.3, US5.3. All have exit code 5.

### 5a. No rule

```text
$ takebacks 'foo destroy everything'

DON'T KNOW no rule for "foo destroy"

  This does not mean it is safe. Check the documentation before you run it.
  Report a missing rule: https://github.com/kanywst/takebacks/issues
```

### 5b. A part that cannot be read or is not known

```text
$ takebacks 'aws s3 rm s3://my-bucket/report.csv --fast'

DON'T KNOW the option --fast is not in the rule for "aws s3 rm"

  This does not mean it is safe. Check the documentation before you run it.
  Report a wrong rule: https://github.com/kanywst/takebacks/issues
```

The two lines below are the same for every row of this table, except the last link, which is shown only for an unknown option, an unknown word and an option that cannot be carried over. For the others there is nothing to report.

| Input | First line |
| --- | --- |
| An option given twice | `DON'T KNOW --key-id is given twice` |
| A shortened option | `DON'T KNOW the option --key is not in the rule for "aws kms schedule-key-deletion"` |
| An extra word | `DON'T KNOW "now" is not expected after "gh repo archive octo/demo"` |
| `a && b`, `a; b`, a line break | `DON'T KNOW it has more than one command (&&)` |
| A pipe, a redirect | `DON'T KNOW it has a pipe (\|)`, `DON'T KNOW it has a redirect (>)` |
| A loop, a background job | `DON'T KNOW it has a loop (for)`, `DON'T KNOW it runs in the background (&)` |
| Command substitution | `DON'T KNOW it has a command inside the command ($( ))` |
| `AWS_PROFILE=prod aws ...` | `DON'T KNOW it sets AWS_PROFILE before the command` |
| An unclosed quote | `DON'T KNOW a quote is not closed` |
| `/tmp/rm -rf build` | `DON'T KNOW "/tmp/rm" may be another program than rm` |
| `sudo aws s3 rm ...` | `DON'T KNOW sudo may make aws act on another account` |
| `sudo -u other ...`, `sudo sudo ...` | `DON'T KNOW sudo is given with "-u"`, `DON'T KNOW sudo is given twice` |
| `$CMD rm x` | `DON'T KNOW the command itself is in $CMD` |
| `... --key-id $KEY` | `DON'T KNOW $KEY has no quotes and could add options` |
| `--help` on standard input | `DON'T KNOW no rule for "--help"` |

The second one is 82 columns long, so it continues on a second line. The backslash before the pipe sign belongs to this table and is not printed.

### 5c. Perhaps too late

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days $DAYS' --ran 8d

DON'T KNOW it may be over, or last until 2027-01-17 05:10 +09:00 ($DAYS)

  undo    try it now, it may still work:
          aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
  note    $DAYS is not known here. AWS accepts 7 to 30 days.
          until both steps are done, anything that uses the key fails
  tried   no, not on a real account
```

`source` and the notice follow as in 1a. The rough mockup's wording was longer than 80 columns with the offset added. From `--ran 30d` on, the answer is `NO the time to undo it ended ...`. When the documentation gives no longest period, the first line is `DON'T KNOW it may be over: only the shortest period, 7 days, is known` (AC3.3.7).

## 6. Text That Can Appear in Any Answer

| When | Row | Text | Story |
| --- | --- | --- | --- |
| A quote was checked more than 180 days ago | `note`, last | `checked more than 180 days ago, so this may be out of date` | US2.4 |
| The undo was tried | `tried` | `yes, on 2026-12-26 with git 2.52.0` | US2.4 |
| The undo was not tried, cloud | `tried` | `no, not on a real account` | US2.6 |
| The undo was not tried, other | `tried` | `no` | US2.4 |
| A name is not a plain name | `check`, `undo`, `note` | A placeholder such as `<bucket>` | US3.1 |
| Options that select the place | `check`, `undo`, `note` | The same options at the end of each command, such as `--region eu-west-1 --profile prod` | US3.1 |

An undo command for a bucket named `x;reboot`:

```text
  undo    aws s3api delete-object --bucket <bucket> --key report.csv --version-id <delete-marker-version>
```

## 7. Errors

Stories: US1.1, US1.2, US1.3, US4.1, US5.3. Errors go to standard error, with nothing on standard output, and look the same with `--json`.

```text
$ takebacks
takebacks: no command given
usage: takebacks 'COMMAND' [--ran TIME] [--json]
       echo 'COMMAND' | takebacks

Use single quotes, so that your shell does not change the command first.
```

```text
$ takebacks aws s3 rm s3://my-bucket/report.csv
takebacks: the command came in as 4 arguments
put it in single quotes: takebacks 'COMMAND'
```

```text
$ takebacks 'gh repo archive octo/demo' --ran yesterday
takebacks: cannot read --ran "yesterday"
use how long ago (30m, 2h, 8d, 1d12h) or when (2026-12-26T03:10)
```

| Problem | First line | Second line | Exit code |
| --- | --- | --- | --- |
| Empty argument or empty input | `takebacks: no command given` | The usage message | 2 |
| `--ran` in the future | `takebacks: --ran "2027-01-01T00:00" is in the future` | The accepted forms | 2 |
| A local time that does not exist | `takebacks: --ran "2026-03-29T02:30" does not exist in your time zone` | `add an offset, such as 2026-03-29T02:30+01:00` | 2 |
| `--ran` without a value | `takebacks: --ran needs a value` | The accepted forms | 2 |
| An own option given twice | `takebacks: --ran is given twice` | `run takebacks --help to see how to use it` | 2 |
| An unknown own option | `takebacks: unknown option --rna` | `run takebacks --help to see how to use it` | 2 |
| `--help` or `--version` with another argument | `takebacks: --help works only by itself` | `run takebacks --help to see how to use it` | 2 |
| More than 64 KiB | `takebacks: the command is longer than 64 KiB` | `give one command at a time` | 2 |

An internal failure, exit code 1:

```text
takebacks: internal error: cannot load the rules
This is not an answer about your command. Treat it as DON'T KNOW.
Report it: https://github.com/kanywst/takebacks/issues
```

An option such as `--fast` in `takebacks aws s3 rm x --fast` is reported as "came in as several arguments", not as an unknown option, because the missing quotes are the real mistake. The count is the number of arguments that are not takebacks' own options.

## 8. Help and Version

Stories: US5.2. Both go to standard output with exit code 0.

```text
$ takebacks --help
takebacks: can this command be undone, how, and until when?

It reads the command as text. It never runs it.

usage: takebacks 'COMMAND' [--ran TIME] [--json]
       echo 'COMMAND' | takebacks

  --ran TIME   when the command ran: how long ago (30m, 2h, 8d, 1d12h)
               or a date and time (2026-12-26T03:10)
  --json       print the answer as JSON
  --help       show this text
  --version    show the version

answers and exit codes:
  0  YES         can be undone, with no fixed end
  0  UNTIL       can be undone until a time
  3  IF          can be undone only if something else is true,
                 or only a part comes back
  4  NO          cannot be undone, or there is no way back to count on
  5  DON'T KNOW  not certain. This does not mean it is safe
  1  takebacks itself failed
  2  wrong usage

Use single quotes, so that your shell does not change the command first.

example:
  takebacks 'gh repo archive octo/demo'

Information from vendor documentation, not a guarantee.
Report a wrong or missing rule: https://github.com/kanywst/takebacks/issues
```

```text
$ takebacks --version
takebacks 0.1.0
```

The list of known commands (US5.4, Could) has no mockup. If it is built, it prints one command per line in alphabetical order, so that it can be searched with `grep`, and gets a line in `--help`.

## 9. JSON

Stories: US4.2. One object, the same exit codes, no colour. The fields are defined in `interaction-spec.md`.

### 9a. A time limit, after the run

The input is the one in 1a.

```json
{
  "format": 1,
  "answer": "UNTIL",
  "reason": "time-limit",
  "first_line": "UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)",
  "about": null,
  "condition": null,
  "period_seconds": 604800,
  "at_least": false,
  "until": "2027-01-02T03:10:00+09:00",
  "until_latest": null,
  "seconds_left": 597600,
  "check": null,
  "undo": [
    "aws kms cancel-key-deletion --key-id 1234",
    "aws kms enable-key --key-id 1234"
  ],
  "lost": null,
  "note": [
    {"text": "until both steps are done, anything that uses the key fails", "command": null}
  ],
  "tried": "no",
  "tried_on": null,
  "tried_with": null,
  "sources": [
    {
      "claim": "it can be undone",
      "quote": "Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key.",
      "page": "https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html",
      "checked": "2026-12-26"
    },
    {
      "claim": "the period",
      "quote": "you can specify a waiting period of 7-30 days.",
      "page": "https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html",
      "checked": "2026-12-26"
    },
    {
      "claim": "the key has to be enabled again",
      "quote": "When this operation succeeds, the key state of the KMS key is Disabled.",
      "page": "https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html",
      "checked": "2026-12-26"
    }
  ],
  "pages_read": null,
  "command_quotes": [
    {
      "command": "aws kms cancel-key-deletion --key-id 1234",
      "supports": "command",
      "quote": "cancel-key-deletion --key-id <value>",
      "page": "https://docs.aws.amazon.com/cli/latest/reference/kms/cancel-key-deletion.html",
      "checked": "2026-12-27"
    },
    {
      "command": "aws kms enable-key --key-id 1234",
      "supports": "command",
      "quote": "enable-key --key-id <value>",
      "page": "https://docs.aws.amazon.com/cli/latest/reference/kms/enable-key.html",
      "checked": "2026-12-27"
    }
  ],
  "unknown": [],
  "report": null,
  "notice": "Information from vendor documentation, not a guarantee."
}
```

### 9b. The same command, without `--ran`

Only these fields differ. `until` applies but is not known, so it is named in `unknown`.

```json
{
  "first_line": "UNTIL 7 days after you run it",
  "until": null,
  "seconds_left": null,
  "unknown": ["until", "seconds_left"]
}
```

### 9c. No rule

```json
{
  "format": 1,
  "answer": "DON'T KNOW",
  "reason": "no-rule",
  "first_line": "DON'T KNOW no rule for \"foo destroy\"",
  "about": null,
  "condition": null,
  "period_seconds": null,
  "at_least": null,
  "until": null,
  "until_latest": null,
  "seconds_left": null,
  "check": null,
  "undo": null,
  "lost": null,
  "note": [
    {"text": "This does not mean it is safe. Check the documentation before you run it.", "command": null}
  ],
  "tried": null,
  "tried_on": null,
  "tried_with": null,
  "sources": null,
  "pages_read": null,
  "command_quotes": null,
  "unknown": ["condition", "period_seconds", "until", "seconds_left", "check", "undo", "lost"],
  "report": "https://github.com/kanywst/takebacks/issues",
  "notice": null
}
```

### 9d. A check, before and after

The `check` field for 3a. With `--ran`, `before` is `null`.

```json
{
  "check": {
    "before": [
      {
        "text": "is the status \"Enabled\"?",
        "command": "aws s3api get-bucket-versioning --bucket my-bucket"
      }
    ],
    "after": [
      {
        "text": "is the version you want under \"Versions\"? a delete marker alone is not enough",
        "command": "aws s3api list-object-versions --bucket my-bucket --prefix report.csv"
      }
    ]
  }
}
```

## Which Mockup Shows Which Story

| Story | Mockups |
| --- | --- |
| US1.1 Ask before | 1b, 7 |
| US1.2 Say how long ago | 1a, 7 |
| US1.3 Paste as typed | 5b, 7 |
| US2.1 Don't know | 5a, 5b |
| US2.2 Variables | 1c, 5b |
| US2.3 Several things | 4b, 4e |
| US2.4 Evidence | 1a, 3a, 4b, 6 |
| US2.5 Every kind of answer | 1a, 2, 3a, 4a, 4b, 5b |
| US2.6 Cloud | 3a, 3d |
| US2.7 Clusters | None of its own. Its first lines are written when its quotes are collected (AC2.7.2, AC2.7.3) |
| US2.8 Local and hosting | 3c, 4c |
| US2.9 More commands | None of its own. It uses the same forms |
| US3.1 Undo steps | 1a, 3c, 6 |
| US3.2 Settle an `IF` | 3a, 3b, 3d |
| US3.3 Too late | 4d, 5c |
| US3.4 What is lost | 3a, 3d, 4a |
| US4.1 Scripts | 7, 8 |
| US4.2 JSON | 9a to 9d |
| US4.3 Fast and harmless | Nothing to show |
| US5.1 Install | Nothing to show |
| US5.2 Help | 8. The README reuses samples 1a, 2, 3a, 4b and 5a |
| US5.3 Report | 5a, 7, 8 |
| US5.4 List | Described in 8 |
| US6.1, US6.2 Quote check, release | Not part of the tool's output |

## Assumptions & Open Questions

1. **The KMS period can start later than the command.** For a multi-Region primary key with replicas, "the waiting period begins when the last of its replica keys is deleted" ([KMS API reference](https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html), read 2026-12-27). `UNTIL` in 1a then shows less time than there is, which is safe. `NO` in 4d could be too early and make someone give up on a key that can still be saved. AC3.3.1 asks for `NO` there. Proposal: keep the answer and add a `note` in 4d: `a multi-Region key with replicas may have more time, so try the undo if it is one`. The note must name the case without undo steps, because FR4.6 rules them out. To be settled when the KMS rule is written.
2. **The Docker rule needs a second page.** FR7.2 asks for the vendor's page on deleting or recovering volumes if there is one. 4b lists only the reference page, and the rule is not finished until that search is done.
3. **The version in `tried` and `--version`** is an example.
