# Functional Specification: `u1-first-answers`

How the first unit works, step by step. It takes one command as text and gives one of the five answers for the first five commands.

Built on `unit-of-work.md`, `unit-of-work-story-map.md`, `stories.md`, `requirements.md`, `components.md` and `contract-summary.md`. The data is defined in `entities.md` and the decisions in `rules.md`. This file is the source for the order of steps, the states, the first lines and the content of the five rules. `Q1` to `Q7` are the answers in `functional-design-questions.md`.

## Stories

From `stories.md`, this unit implements US1.1, US1.2, US1.3, US2.1, US2.4, US2.5 and US4.3 completely, and its part of US3.1, US3.2, US3.3, US3.4, US4.1, US5.1, US5.2 and US5.3. `traceability.json` names the unit for every criterion that is built elsewhere.

## Workflows

### W1. From the Call to the Exit Code

1. CommandLine reads the time once, and with it the time zone and the terminal settings.
2. It looks at the arguments (W2). Wrong usage ends the run with exit code 2.
3. `--help` or `--version` alone prints its text and ends with exit code 0.
4. It reads `--ran`, if given (W3). A bad value ends the run with exit code 2.
5. It asks AnswerEngine (W4 to W7) and gets exactly one result.
6. Presenter builds the whole text (W8).
7. CommandLine writes it to standard output and ends with the exit code of the answer (BR1.8).

A failure or crash in any step is an internal failure, unless it is wrong usage: a message on standard error, exit code 1. Standard output stays empty, unless writing to it is what failed.

### W2. Reading the Call

1. Go through the arguments from left to right. Sort them into own options, the value of `--ran`, and the rest.
2. Report the first problem in the order of BR1.7, and only that one.
3. With one argument left, that is the command. Standard input is not touched.
4. With none left, read standard input, unless it is a terminal. Stop as soon as there are more than 65536 bytes.
5. An empty command, or one of white space only, is "no command given".

### W3. Reading `--ran`

1. If the value has only digits and the letters `d`, `h` and `m`, read it as how long ago. The moment is now minus that length.
2. Otherwise read it as a date and time. With an offset or `Z` it is one exact moment.
3. Without an offset, look for the moments that have this local time. One is taken as it is. Of two, the earlier is taken. None is wrong usage.
4. A moment after now is wrong usage.

### W4. Reading the Command Text

1. Go through the text once, from left to right, and build words by the rules of quoting (BR3.1).
2. Mark every piece that a shell could still change, with its quoting (BR3.2). Nothing is replaced.
3. Remember the first piece of shell syntax that means it is not one plain command (BR3.3, BR3.4).
4. If there is one, stop here: `DON'T KNOW` with that piece. No rule is looked up.
5. Otherwise hand over the words.

### W5. Matching the Words

1. Take away one leading `sudo`, or stop as BR4.1 says.
2. Look at the command word (BR4.2), then find the rule by its name (BR4.3).
3. If there was a `sudo` and the rule acts online, stop.
4. Go through the remaining words from the left. For each word, ask in this order:
   1. Is it literal? If not, stop (BR4.10).
   2. Does it start with `-`? Then it has to be a known option, given for the first time, with its value (BR4.5 to BR4.8). The value goes through the same question of being literal first.
   3. Otherwise it has to be a thing (BR4.9), the first one, and a plain name (BR4.10).
5. When all words are used, check that nothing is missing (BR4.11).

The first problem ends the matching, so the first line names the one furthest left.

### W6. Deciding

1. Go through the outcomes of the rule in order and take the first one whose tests all hold (BR5.1).
2. If there is none, or its way back is not certain, the answer is `DON'T KNOW` with `case-not-covered`.
3. Work out the answer, the reason and the condition (BR5.2).
4. If the outcome has a period, work out the period. With `--ran`, also the end and the time left (BR6.1, BR6.2).
5. If the end is now or in the past, the answer becomes `NO` with `time-over`.

### W7. Filling the Result

1. Choose the claims, losses, checks, undo steps and notes that apply (BR5.4 to BR5.6).
2. Fill each command: parts of the thing, values of options, and placeholders for what the person has to find. Add the options that select the place at the end (BR7.1 to BR7.3).
3. Attach the quotes, the pages read and whether the undo was tried.
4. Add the note about old quotes when it applies (BR6.4). It is always the last note.
5. For a limit without `--ran`, list the end and the time left as unknown. For a `DON'T KNOW`, list all the facts that `contract-summary.md` names under C2.

### W8. Writing the Text

1. Write the first line in the form of the next section.
2. Write the rows `check`, `undo`, `lost`, `note`, `tried` and `source`, without the empty ones (BR9.2).
3. For a `DON'T KNOW`, write the safety line and, where BR9.8 says so, the link.
4. Write the lines at the end (BR9.7).
5. Make every part of the input safe (BR9.4). Cut it in the first line and under `lost`, but never in a command. Then break the lines (BR9.3), and colour the answer word if allowed (BR9.9).

In `check`, without `--ran`, the text for before the run starts with `before you run it:` and the one for after it with `already ran it:`. With `--ran`, only the second is there, without these words.

### W9. Checking the Rules

This runs in the tests, never in front of a user.

1. Check every shipped rule for completeness (BR8.1) and list all problems, not only the first.
2. Check that the list of quotes has every quote of a rule that fills every place of the form (BR8.2).
3. For every rule, run the tests of BR8.4, with a fixed clock.
4. Compare the reader with a real `sh` on a fixed list of harmless texts (BR3.5).
5. Run the built program once for each command in the demo table, and compare the answer and the exit code (BR10.6).

## First Lines

The part in the examples is the one that BR9.4 has made safe. A first line has no full stop.

| Reason | First line |
| --- | --- |
| `no-fixed-end` | `YES no fixed end` |
| `time-limit`, without `--ran` | `UNTIL 7 days after you run it` |
| `time-limit`, with `--ran` | `UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)` |
| `depends-on-setup` and the other reasons of `IF` | `IF versioning was on for the bucket`, with a limit also `, until ...` as under `UNTIL` |
| `documented` | `NO the documentation says it cannot be undone` |
| `not-mentioned` | `NO way back is mentioned in the documentation` |
| `only-a-chance` | `NO dependable way back, only a chance to recover some of it` |
| `time-over` | `NO the time to undo it ended 2026-12-25 05:10 +09:00 (1 day ago)` |
| `no-rule` | `DON'T KNOW no rule for "foo destroy"` |
| `unknown-option` | `DON'T KNOW the option --fast is not in the rule for "aws s3 rm"` |
| `unexpected-word` | `DON'T KNOW "now" is not expected after "gh repo archive octo/demo"` |
| `place-option` | `DON'T KNOW --endpoint-url may lead to another place` |
| `case-not-covered` | `DON'T KNOW the rule does not cover "mrk-1234"` |
| `repeated-option` | `DON'T KNOW --key-id is given twice` |
| `incomplete`, no value | `DON'T KNOW --key-id has no value` |
| `incomplete`, option missing | `DON'T KNOW the command needs --key-id` |
| `incomplete`, thing missing | `DON'T KNOW the command names no volume` |
| `value-not-accepted`, option | `DON'T KNOW "5" is not a value that --pending-window-in-days accepts` |
| `value-not-accepted`, thing | `DON'T KNOW "s3://my-bucket" is not the kind of name this command needs` |
| `command-in-variable` | `DON'T KNOW the command itself is in $CMD` |
| `several-commands` | `DON'T KNOW it has more than one command (&&)`, for a line break `(a line break)` |
| `pipe`, `redirect` | `DON'T KNOW it has a pipe (\|)`, `DON'T KNOW it has a redirect (>)` |
| `loop`, `background-job` | `DON'T KNOW it has a loop (for)`, `DON'T KNOW it runs in the background (&)` |
| `command-substitution` | `DON'T KNOW it has a command inside the command ($( ))`, for the older form ``(` `)`` |
| `assignment-before` | `DON'T KNOW it sets AWS_PROFILE before the command` |
| `unclosed-quote` | `DON'T KNOW a quote is not closed` |
| `other-shell-syntax` | `DON'T KNOW it is not one plain command (if)` |
| `other-program` | `DON'T KNOW "/tmp/rm" may be another program than rm` |
| `sudo-other-account` | `DON'T KNOW sudo may make aws act on another account` |
| `sudo-option`, `sudo-twice` | `DON'T KNOW sudo is given with "-u"`, `DON'T KNOW sudo is given twice` |
| `not-yet` | `DON'T KNOW this version cannot judge "$DAYS" yet` |

The backslash before the pipe sign belongs to this table and is not printed. The reasons `variable-decides`, `unquoted-variable`, `list-variable`, `wildcard`, `braces`, `variable-as-option` and `may-be-over` come with U3. Until then those cases have the reason `not-yet`.

## The Five Rules

All quotes were found on their pages on 2026-12-27, letter for letter. That is their check date. Command quotes are the usage lines, and are not shown in the text.

For all five: joined short options are not accepted, and `--` is not known to be supported. For the three AWS commands, `--region` and `--profile` take a value, select the place and are carried over. `--endpoint-url` takes a value, selects the place and is not carried over. `--output`, `--color` (both with a value), `--debug` and `--no-cli-pager` change nothing. Every option that is not named here is unknown.

`--key-id` and `--queue-url` take a value, name the thing and do not select the place. Several claims of one outcome may have the kind `way-back`. A claim always applies unless its row says otherwise.

### `gh repo archive`

| Field | Content |
| --- | --- |
| Acts online | Yes |
| Things | From the words, 0 or 1 `repository`: `https://<host>/<owner>/<name>`, `<host>/<owner>/<name>`, `<owner>/<name>` or `<name>` |
| Options | `--yes`, `-y`: change nothing |
| An option could make it worse | No |
| Outcome 1, when a repository is named | `YES`. Undo: `gh repo unarchive <repository>`, filled with the whole name |
| Outcome 2, otherwise | `YES`. Undo: `gh repo unarchive`. Note: `run it in the folder of the same repository` |
| Note | `until then, the repository is read-only for everyone` |
| Tried | `no, not on a real account` |

| Claim | Kind | Quote | Page |
| --- | --- | --- | --- |
| `it can be undone` | `way-back` | "You can also unarchive repositories that have been archived." | [GitHub: archiving repositories](https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories) |
| The same | `way-back` | "To make changes in an archived repository, you must unarchive the repository first." | The same page |
| `the repository without a name`, only in outcome 2 | `way-back` | "With no argument, unarchives the current repository." | [gh repo unarchive](https://cli.github.com/manual/gh_repo_unarchive) |
| Command quote | | `gh repo unarchive [<repository>] [flags]` | The same page |

### `aws kms schedule-key-deletion`

| Field | Content |
| --- | --- |
| Acts online | Yes |
| Things | From the value of `--key-id`, exactly 1 `key`: `arn:<partition>:kms:<region>:<account>:key/<key-id>` or `<key-id>` |
| Options | `--pending-window-in-days`: sets the period, whole days from 7 to 30, 30 when not given |
| An option could make it worse | Yes, a shorter period |
| Outcome 1, when a named part starts with `mrk-` | Not certain, so `DON'T KNOW` with `case-not-covered` (Q3) |
| Outcome 2, otherwise | `UNTIL` the period is over. Undo: `aws kms cancel-key-deletion --key-id <key>`, then `aws kms enable-key --key-id <key>`, both filled with the key as it was typed |
| Note until the time is over | `until both steps are done, anything that uses the key fails` |
| Lost when the time is over | `the key, and any data that only this key can decrypt` |
| Note when the time is over | `an asymmetric or HMAC key is an exception if you imported its key material and still have it: its data may still be usable` (Q4) |
| Tried | `no, not on a real account` |

| Claim | Kind and when it is shown | Quote | Page |
| --- | --- | --- | --- |
| `it can be undone` | `way-back`, always | "Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key." | [ScheduleKeyDeletion](https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html) |
| `the period` | `period`, always | "you can specify a waiting period of 7-30 days." and "If you do not include a value, it defaults to 30." | The same page |
| `the key has to be enabled again` | `way-back`, `until-over` | "When this operation succeeds, the key state of the KMS key is Disabled." and "To enable the KMS key, use EnableKey." | [CancelKeyDeletion](https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html) |
| `what is lost when the time is over` | `loss`, `when-over` | "After the waiting period ends, AWS KMS deletes the KMS key.", "When a KMS key is deleted, all data that was encrypted under the KMS key is unrecoverable." and "The only exception is a multi-Region replica key, or an asymmetric or HMAC KMS key with imported key material." | ScheduleKeyDeletion |
| Command quotes | Never | `cancel-key-deletion --key-id <value>` and `enable-key --key-id <value>` | [cancel-key-deletion](https://docs.aws.amazon.com/cli/latest/reference/kms/cancel-key-deletion.html), [enable-key](https://docs.aws.amazon.com/cli/latest/reference/kms/enable-key.html) |

A name such as `alias/my-key` fits no pattern, because AWS asks for "the key ID or key ARN" here. It gives `value-not-accepted`.

### `aws s3 rm`

| Field | Content |
| --- | --- |
| Acts online | Yes |
| Things | From the words, exactly 1 `S3 object`: `s3://<bucket>/<key...>` |
| Options | `--quiet`, `--only-show-errors`: change nothing. `--recursive` is unknown until U4 adds it (Q5) |
| An option could make it worse | Yes. `--recursive` deletes more than the one object |
| Outcome | `IF versioning was on for the bucket` |
| Check before | `is the status "Enabled"?` with `aws s3api get-bucket-versioning --bucket <bucket>` |
| Check after | `is the version you want under "Versions"? a delete marker alone is not enough` with `aws s3api list-object-versions --bucket <bucket> --prefix <key>` |
| Undo | `aws s3api delete-object --bucket <bucket> --key <key> --version-id <delete-marker-version>`. The person finds the last value with the check after the run |
| Lost | `the file, if versioning was off` and `the latest content, if versioning was suspended and that content had the version ID "null"` |
| Note | `a lifecycle rule can delete old versions for good. This shows the rules. The error "NoSuchLifecycleConfiguration" means there are none:` with `aws s3api get-bucket-lifecycle-configuration --bucket <bucket>` |
| Tried | `no, not on a real account` |

| Claim | Kind and when it is shown | Quote | Page |
| --- | --- | --- | --- |
| `it can be undone if versioning was on` | `setup-condition`, always | "When versioning is enabled, a simple DELETE cannot permanently delete an object." | [DeletingObjectVersions](https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectVersions.html) |
| `the undo` | `way-back`, always | "To undelete the object, you must delete this delete marker." | [ManagingDelMarkers](https://docs.aws.amazon.com/AmazonS3/latest/userguide/ManagingDelMarkers.html) |
| `lost if versioning was off` | `loss`, `if-condition-fails` | "If your bucket is unversioned, you can specify the object's key in the Delete API operations and Amazon S3 will permanently delete the object." | [DeletingObjects](https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjects.html) |
| `lost if versioning was suspended` | `loss`, `if-condition-fails` | "you'll lose the content for the null version when a delete marker replaces it." | [DeletingObjectsfromVersioningSuspendedBuckets](https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectsfromVersioningSuspendedBuckets.html) |
| `a lifecycle rule can end it early` | `early-end-condition`, always | "Use this action to direct Amazon S3 to permanently delete noncurrent versions of objects." | [intro-lifecycle-rules](https://docs.aws.amazon.com/AmazonS3/latest/userguide/intro-lifecycle-rules.html) |
| The same, for the error in the note | `early-end-condition`, always | "The lifecycle configuration does not exist." It is the description of `NoSuchLifecycleConfiguration` | [GetBucketLifecycleConfiguration](https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetBucketLifecycleConfiguration.html) |

| Command | Command quote | Quote about its output |
| --- | --- | --- |
| [get-bucket-versioning](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html) | `get-bucket-versioning --bucket <value>` | "Returns the versioning state of a bucket." |
| [list-object-versions](https://docs.aws.amazon.com/cli/latest/reference/s3api/list-object-versions.html) | `list-object-versions --bucket <value>` | "Returns metadata about all versions of the objects in a bucket." |
| [get-bucket-lifecycle-configuration](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html) | `get-bucket-lifecycle-configuration --bucket <value>` | "Returns the lifecycle configuration information set on the bucket." |
| [delete-object](https://docs.aws.amazon.com/cli/latest/reference/s3api/delete-object.html) | `delete-object --bucket <value> --key <value>` | Not needed for an undo step |

### `aws sqs purge-queue`

| Field | Content |
| --- | --- |
| Acts online | Yes |
| Things | From the value of `--queue-url`, exactly 1 `queue`: `https://<queue...>` |
| Options | Only those of all AWS commands |
| An option could make it worse | No, it is already `NO` |
| Outcome | `NO the documentation says it cannot be undone` |
| Lost | `every message in the queue` |

| Claim | Kind | Quote | Page |
| --- | --- | --- | --- |
| `it cannot be undone`, also for the loss | `way-back` and `loss` | "When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue." | [PurgeQueue](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html) |

### `docker volume rm`

| Field | Content |
| --- | --- |
| Acts online | No |
| Things | From the words, 1 or more `volume`: `<volume>`. U1 answers only for one |
| Options | `--force`, `-f`: change nothing |
| An option could make it worse | No, it is already `NO` |
| Outcome | `NO way back is mentioned in the documentation` |
| Lost | `everything in the volume <name>`. For several `everything in the volumes <names>`. Without a name `everything in the volumes` |
| Pages read | The [reference page](https://docs.docker.com/reference/cli/docker/volume/rm/) and the page about [volumes](https://docs.docker.com/engine/storage/volumes/), both read on 2026-12-27 |

| Claim | Kind | Quote | Page |
| --- | --- | --- | --- |
| `what the command does`, also for the loss | `way-back` and `loss` | "Remove one or more volumes" | The reference page |

The second page describes how to restore a volume from a backup that was made before. It does not describe how to get back a volume that was removed. So the line above the pages says `pages read, none mentions a way back without a backup:`.

## States

### The Answer

An answer starts as `DON'T KNOW` and changes at most twice. Nothing leads from a worse answer to a better one after an outcome was chosen (BR5.3).

```mermaid
stateDiagram-v2
    [*] --> DontKnow: nothing decided yet
    DontKnow --> DontKnow: not readable, no match, or case not covered
    DontKnow --> Yes: full, no period
    DontKnow --> Until: full, with a period
    DontKnow --> If: only if something else is true
    DontKnow --> No: documented, not mentioned, or only a chance
    Until --> No: time is over
    If --> No: time is over
    DontKnow --> [*]
    Yes --> [*]
    Until --> [*]
    If --> [*]
    No --> [*]
```

In words: from "nothing decided" it goes to one of the five answers. Only `UNTIL` and an `IF` with a limit can still change, and only to `NO`, when the time is over.

### One Run

| State | Next | When |
| --- | --- | --- |
| Started | Wrong usage | The call or `--ran` has a problem |
| Started | Text shown | `--help` or `--version` alone |
| Started | Asked | There is one command |
| Asked | Answered | The result is complete |
| Asked | Internal failure | Anything unexpected |
| Answered | Written | The whole text was built and written |
| Answered | Internal failure | Writing failed |

Wrong usage, text shown, written and internal failure are the ends. There is no way back and no retry.

## Entities at a Glance

Derived from `entities.md`, which is the source.

```mermaid
erDiagram
    QUESTION ||--|| PARSED_COMMAND : "is read into"
    PARSED_COMMAND ||--o{ WORD : has
    WORD ||--o{ WORD_PART : has
    RULE ||--|| THING_SOURCE : "finds things with"
    RULE ||--o{ OPTION : knows
    RULE ||--|{ OUTCOME : has
    OUTCOME ||--o{ TEST : "applies when"
    OUTCOME ||--o{ CLAIM : "rests on"
    OUTCOME ||--o| PERIOD : "ends after"
    OUTCOME ||--o{ UNDO_STEP : has
    OUTCOME ||--o{ CHECK : has
    OUTCOME ||--o{ NOTE : has
    OUTCOME ||--o{ PAGE_READ : lists
    OUTCOME ||--o| TRIED : says
    CLAIM ||--|{ EVIDENCE : "is shown by"
    UNDO_STEP ||--o| COMMAND_TEMPLATE : shows
    CHECK ||--o| COMMAND_TEMPLATE : shows
    NOTE ||--o| COMMAND_TEMPLATE : shows
    COMMAND_TEMPLATE ||--o{ PLACEHOLDER : has
    COMMAND_TEMPLATE ||--|{ EVIDENCE : "is shown by"
    QUESTION ||--|| ANSWER : gets
    ANSWER ||--|{ THING_RESULT : has
    THING_RESULT ||--o| LIMIT : has
    THING_RESULT }o--o| OUTCOME : "comes from"
```

In words: a question is read into words and gets one answer. A rule has options and outcomes. An outcome rests on claims, and each claim has at least one quote. A result comes from at most one outcome.

## Rules at a Glance

Derived from `rules.md`, which is the source.

| Step | Rules | What must never happen |
| --- | --- | --- |
| W2, W3 | BR1.1 to BR1.7, BR2.1 to BR2.4 | A guess about what the person meant |
| W4 | BR3.1 to BR3.5 | A command that is more than it seems |
| W5 | BR4.1 to BR4.12 | An unknown part that is passed over |
| W6 | BR5.1 to BR5.3, BR6.1, BR6.2 | A better answer than the quotes support |
| W7 | BR5.4 to BR5.6, BR6.4, BR7.1 to BR7.4 | A command that does something else when it is pasted |
| W8 | BR6.3, BR9.1 to BR9.9 | An output that promises more than the answer |
| W9 | BR8.1 to BR8.5, BR11.1 to BR11.5 | A claim without a quote |
| W1 and the checks | BR1.8 to BR1.10, BR10.1 to BR10.7 | A failure that looks like an answer |

## Examples Across the Steps

The time is 2026-12-26 05:10 +09:00.

| Command | `--ran` | First line | Exit code |
| --- | --- | --- | --- |
| `aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days=7` | `90m` | `UNTIL 2027-01-02 03:40 +09:00 (6 days 22 hours left)` | 0 |
| `aws kms schedule-key-deletion --key-id 1234` | None | `UNTIL 30 days after you run it` | 0 |
| `aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7` | `7d` | `NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)` | 4 |
| `aws kms schedule-key-deletion --key-id mrk-1234` | None | `DON'T KNOW the rule does not cover "mrk-1234"` | 5 |
| `sudo docker volume rm pgdata` | None | `NO way back is mentioned in the documentation` | 4 |
| `docker volume rm pgdata cache` | None | `DON'T KNOW this version cannot judge "cache" yet` | 5 |
| `aws s3 rm 's3://x;reboot/a'` | None | `DON'T KNOW this version cannot judge "s3://x;reboot/a" yet` | 5 |
| `aws --region eu-west-1 s3 rm s3://b/a` | None | `DON'T KNOW this version cannot judge "--region" yet` | 5 |
| `aws s3 rm s3://b/a --fast \| cat` | None | `DON'T KNOW it has a pipe (\|)` | 5 |

## What This Changes in Approved Documents

The approved files stay as they are. Where they differ from this one, this one holds for U1.

| Document | Change | Why |
| --- | --- | --- |
| Boundary of U1 in `unit-of-work.md` | A KMS key that starts with `mrk-` joins the cases whose expected answer U3 may change | Q3 |
| `contract-summary.md`, C3 | Several patterns, `<x...>`, the test for a named thing, and `*` as the source of a placeholder. Details in `entities.md` | C3 left this to this step |
| Mockup 1a | The period and the enabling have a second quote each | FR5.6: the default of 30 days and the second undo step rest on them |
| Mockup 2 | `tried` is `no, not on a real account`, and there is a second quote | GitHub is an online service, and the note rests on the quote |
| Mockup 3a | A quote for the error in the note | The note rests on it |
| Mockup 4b | No full stop in the quote, a second page read, and "without a backup" | The page has no full stop, and open question 2 of the mockups asked for the page |
| Mockup 4d | A note and a quote about imported key material | Q4 |

## Open Findings Closed Here

| Finding | How |
| --- | --- |
| R-04, R-24: a KMS period that starts later, and keys named by ARN | `mrk-` is looked for in every named part of the key, and gives `DON'T KNOW` in U1 |
| R-05: missing first lines | The one for a place option is in "First Lines" |
| R-06 to R-09: units of time, long first lines, two messages | BR6.3, BR9.3 and "First Lines" |
| R-21: the note when `--ran` is missing | `when-ran-missing` in BR5.4 |
| R-22: finished commands in the answer | W7, so W8 has nothing left to decide |

## Not Covered on Purpose

- S3 access points and bucket ARNs do not fit the pattern of `aws s3 rm` and give `DON'T KNOW`.
- A name with a sign such as `%`, `+`, `,` or `=` is not a plain name in `requirements.md`. It gives `DON'T KNOW` until U3 shows a placeholder.
- A repository written as `git@github.com:octo/demo` gives `DON'T KNOW`.
- Settings that takebacks cannot see, such as the default region, the logged-in account or the Docker context, are not guessed. The commands under `undo` use the same settings when the person runs them in the same place.
