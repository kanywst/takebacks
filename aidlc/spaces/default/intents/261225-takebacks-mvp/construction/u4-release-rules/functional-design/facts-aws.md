# Facts for the AWS rules of U4

All pages were fetched on 2026-12-27 with curl. The CLI reference was that of AWS CLI 2.44.8. No aws command was run.

How to read this file: a page stands as a link in signs, and the lines with `>` below it are word for word from that page. One line is one quote. Each was checked with a copy of `internal/quotecheck/text` (`Read` and `Has`), so it is found in the plain HTML the way our own quote check looks for it. Everything outside a `>` line is my own wording.

The first lines are proposals in the form of `internal/present/firstline.go`, without `--ran`.

| Command | Case | Proposed first line | Confidence |
| --- | --- | --- | --- |
| secretsmanager delete-secret | default, or a window | `UNTIL 30 days after you run it` (or the window) | high |
| secretsmanager delete-secret | `--force-delete-without-recovery` | `NO the documentation says it cannot be undone` | high |
| s3 rb | with or without `--force` | `NO the documentation says it cannot be undone` | high |
| dynamodb delete-table | all | `IF point-in-time recovery was on, until 35 days after you run it` | high |
| rds delete-db-instance | final snapshot | `IF you can do without its automated backups` | medium |
| rds delete-db-instance | final snapshot and `--no-delete-automated-backups` | `IF you can do without some of its settings` | medium |
| rds delete-db-instance | `--skip-final-snapshot` | `NO dependable way back, only a chance to recover some of it` | high |
| rds delete-db-instance | `--skip-final-snapshot --no-delete-automated-backups` | `IF automated backups were on` | high, no period |
| rds delete-db-instance | neither snapshot option | `DON'T KNOW` | high |
| ec2 terminate-instances | all | `NO the documentation says it cannot be undone` | high for the instance |
| ec2 delete-volume | all | `IF a Recycle Bin rule covered it, until at least 1 day after you run it` | high |
| ec2 delete-snapshot | all | `IF a Recycle Bin rule covered it, until at least 1 day after you run it` | high |
| ec2 deregister-image | default | `IF a Recycle Bin rule covered it, until at least 1 day after you run it` | high |
| ec2 deregister-image | `--delete-associated-snapshots` | `IF Recycle Bin rules covered it and its snapshots, until at least 1 day after you run it` | medium |
| cognito-idp delete-user-pool | all | `IF AWS Support can restore it, until 14 days after you run it` | high |
| logs delete-log-group | all | `NO` (documented for the log events) | high |
| organizations close-account | all | `IF AWS Support reopens it, until 90 days after you run it` | high |

## For every command

- `--cli-input-json`, `--cli-input-yaml` and `--generate-cli-skeleton` are listed under "Options" of every command here except `aws s3 rb`. They are not in `awsOptions`. The first two can carry any parameter, so they can make the answer worse (`ForceDeleteWithoutRecovery`, `SkipFinalSnapshot`). The third sends no request. Leave all three out, so that they give `DON'T KNOW`.
- `--dry-run` (EC2 only) sends no real request, so no rule answer would be true. Leave it out: `DON'T KNOW`. `--no-dry-run` changes nothing and could be listed as harmless.
- A boolean option has a second spelling `--no-...`. The rule should name both, with opposite effects.
- A value of the form `file://path` is read from that file. A pattern that takes the rest (`<name...>`) would accept `file://x` as a name. This matters for secrets and log groups, whose names may hold `/`.

<https://docs.aws.amazon.com/cli/latest/userguide/cli-usage-parameters-file.html>

> To specify a file that contains the value, specify a file URL in the following format.

<https://docs.aws.amazon.com/cli/latest/reference/secretsmanager/delete-secret.html>

> If other arguments are provided on the command line, those values will override the JSON-provided values.

> Prints a JSON skeleton to standard output without sending an API request.

## aws secretsmanager delete-secret

### Quotes

Way back and period:

<https://docs.aws.amazon.com/secretsmanager/latest/apireference/API_DeleteSecret.html>

> At any time before recovery window ends, you can use RestoreSecret to remove the DeletionDate and cancel the deletion of the secret.

> The number of days from 7 to 30 that Secrets Manager waits before permanently deleting the secret.

> If you don't use either, then by default Secrets Manager uses a 30 day recovery window.

> The minimum recovery window is 7 days.

> The default recovery window is 30 days.

> This value is the date and time of the delete request plus the number of days in RecoveryWindowInDays.

After the period (loss):

> At the end of the recovery window, Secrets Manager deletes the secret permanently.

> There is no guarantee of a specific time after the recovery window for the permanent delete to occur.

> Deletes a secret and all of its versions.

<https://docs.aws.amazon.com/secretsmanager/latest/userguide/manage_restore-secret.html>

> Once Secrets Manager deletes the secret, you can't recover it.

During the period (note):

<https://docs.aws.amazon.com/secretsmanager/latest/apireference/API_DeleteSecret.html>

> When a secret is scheduled for deletion, you cannot retrieve the secret value.

With `--force-delete-without-recovery`:

> If you delete a secret with the ForceDeleteWithoutRecovery parameter, then you have no opportunity to recover the secret.

> You lose the secret permanently.

> You can't use both this parameter and RecoveryWindowInDays in the same call.

Replicas:

> You can't delete a primary secret that is replicated to other Regions.

> When you delete a replica, it is deleted immediately.

### Options

| Option | Effect |
| --- | --- |
| `--secret-id` | names the thing, required |
| `--recovery-window-in-days` | sets the period, 7 to 30 days, default 30 |
| `--force-delete-without-recovery` | chooses the outcome: `NO`. The worse option |
| `--no-force-delete-without-recovery` | the default, changes nothing |

Worse option: exists. Put the forced outcome first. With both options the service refuses the call, so `NO` is still safe.

### Name

One, as a name or an ARN, 1 to 2048 characters. Name characters: letters, numbers and `/_+=.@-`. Patterns: `arn:<partition>:secretsmanager:<region>:<account>:secret:<name...>`, then `<name...>`. A plain `<name>` would refuse the common names with `/`.

<https://docs.aws.amazon.com/secretsmanager/latest/apireference/API_DeleteSecret.html>

> The ARN or name of the secret to delete.

<https://docs.aws.amazon.com/secretsmanager/latest/apireference/API_CreateSecret.html>

> The secret name can contain ASCII letters, numbers, and the following characters: /_+=.@-

### Undo and check

Undo: `aws secretsmanager restore-secret --secret-id <secret>`. It needs nothing that is not in the command.

<https://docs.aws.amazon.com/cli/latest/reference/secretsmanager/restore-secret.html>

> restore-secret --secret-id <value>

> Cancels the scheduled deletion of a secret by removing the DeletedDate time stamp.

> You can access a secret again after it has been restored.

Note, read-only: `aws secretsmanager describe-secret --secret-id <secret>` shows `DeletedDate`.

<https://docs.aws.amazon.com/cli/latest/reference/secretsmanager/describe-secret.html>

> describe-secret --secret-id <value>

> The date the secret is scheduled for deletion.

> If it is not scheduled for deletion, this field is omitted.

### Answer and doubts

`UNTIL` with `Period{OptionName: "--recovery-window-in-days"}`, and `NO` (documented) when forced. The shortest length of 7 days is documented, and only `--force-delete-without-recovery` switches it off.

- The page suggests that a forced delete of a secret that is already scheduled works ("forcibly delete an already deleted"). That is a second command by a person, not something that runs by itself, so I do not count it as an early end. KMS is treated the same way.
- "When you delete a replica, it is deleted immediately" describes removing a replica from its primary. No page says what `delete-secret` does when `--region` points at a replica. The documented ways are `remove-regions-from-replication` and `StopReplicationToReplica`. Worth a note, not a condition.
- The output of the delete is called `DeletionDate`, the field of `describe-secret` is `DeletedDate`.

## aws s3 rb

### Quotes

Way back (none, documented):

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/delete-bucket.html>

> If a bucket is deleted, it can't be restored by AWS.

Losses:

> If you delete a bucket in the shared global namespace, be aware that another AWS account can use the same general purpose bucket name for a new bucket and can therefore potentially receive requests intended for the deleted bucket.

> When you delete a bucket that contains objects, all the objects in the bucket are permanently deleted, including objects that have been transitioned to the S3 Glacier Flexible Retrieval storage class.

> If versioning is enabled, using the rb command with the --force parameter doesn't delete versioned objects, so the bucket deletion fails because the bucket isn't empty.

<https://docs.aws.amazon.com/cli/latest/reference/s3/rb.html>

> Deletes an empty S3 bucket.

> A bucket must be completely empty of objects and versioned objects before it can be deleted.

> Deletes all objects in the bucket including the bucket itself.

> However, the --force parameter can be used to delete the non-versioned objects in the bucket before the bucket is deleted.

### Options

| Option | Effect |
| --- | --- |
| `--force` | changes what is lost (all objects too), not the verdict. The worse option |

There are no other options of its own, and no `--cli-input-json`. Worse option: exists.

### Name

One, as `s3://<bucket>`. The synopsis is `rb <S3Uri>`, and every example has `s3://` and no slash at the end. Do not accept a bare bucket name, a trailing slash or a key: no page shows them.

> rb <S3Uri> [--force]

> aws s3 rb s3://amzn-s3-demo-bucket

### Undo and check

None. A `NO` needs neither.

### Answer and doubts

`NO`, documented, in both cases. Two outcomes make sense, because the losses differ:

- without `--force`: the bucket, its settings, and perhaps its name. It was empty, or the command failed.
- with `--force`: also every object in it.

Doubt: with `--force` on a bucket with versioning the bucket stays, and the objects are probably only behind delete markers. `NO` promises too little there, which is the safe side. A note can say that the bucket is still there if it had versioning, and that the objects are then a case for `aws s3 rm`. The pages do not say in one sentence that `--force` leaves delete markers, so leave that word out.

## aws dynamodb delete-table

### Quotes

Condition, way back and period:

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html>

> When you delete a table that has point-in-time recovery enabled, DynamoDB automatically creates a backup snapshot called a system backup and retains it for 35 days (at no additional cost).

> You can use the system backup to restore the deleted table to the state it was in before deletion.

> The system backup will be created upon table deletion, and is a snapshot of the table right before the table is deleted.

Off by default:

> Whether you can restore the table to a point in time is controlled separately by PointInTimeRecoveryStatus, which is DISABLED by default until you enable PITR.

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/list-backups.html>

> This SYSTEM on-demand backup expires automatically 35 days after its creation.

Loss when it was off:

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/delete-table.html>

> The DeleteTable operation deletes a table and all of its items.

> When you delete a table, any indexes on that table are also deleted.

Loss in every case (settings that a restore does not bring back):

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/restore-table-from-backup.html>

> You must manually set up the following on the restored table: Auto scaling policies IAM policies Amazon CloudWatch metrics and alarms Tags Stream settings Time to Live (TTL) settings

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/delete-table.html>

> If you have DynamoDB Streams enabled on the table, then the corresponding stream on that table goes into the DISABLED state, and the stream is automatically deleted after 24 hours.

### Options

| Option | Effect |
| --- | --- |
| `--table-name` | names the thing, required |

Worse option: none (apart from `--cli-input-json` and `--cli-input-yaml`, see above).

### Name

One, as a name (3 to 255 of `a-z A-Z 0-9 _ - .`) or an ARN. Patterns: `arn:<partition>:dynamodb:<region>:<account>:table/<table>`, then `<table>`. The undo needs the name alone, so with an ARN it has to take the part `<table>`.

> The name of the table to delete. You can also provide the Amazon Resource Name (ARN) of the table in this parameter.

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.NamingRulesDataTypes.html>

> Table names and index names must be between 3 and 255 characters long, and can contain only the following characters:

### Undo and check

Undo: `aws dynamodb restore-table-from-backup --target-table-name <table> --backup-arn <backup-arn>`. The ARN of the backup is not in the command. The person takes it from `list-backups`.

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/restore-table-from-backup.html>

> restore-table-from-backup --target-table-name <value> --backup-arn <value>

> Creates a new table from an existing backup.

Check before the run: `aws dynamodb describe-continuous-backups --table-name <table>`. The question has to be about `PointInTimeRecoveryStatus`, not `ContinuousBackupsStatus`, which is always `ENABLED`.

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/describe-continuous-backups.html>

> describe-continuous-backups --table-name <value>

> If point in time recovery is enabled, PointInTimeRecoveryStatus will be set to ENABLED.

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html>

> ContinuousBackupsStatus is always ENABLED for a DynamoDB table and can't be disabled.

Check after the run: `aws dynamodb list-backups --backup-type SYSTEM`. Without the option it lists only backups made by a person.

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/list-backups.html>

> list-backups [--table-name <value>]

> USER - On-demand backup created by you. (The default setting if no other backup types are specified.)

> SYSTEM - If you delete a table with point-in-time recovery enabled, a SYSTEM backup is automatically created and is retained for 35 days (at no additional cost).

> Time at which the automatic on-demand backup created by DynamoDB will expire.

### Answer and doubts

`IF point-in-time recovery was on`, fixed period of 35 days. This fits AC2.6.6. A loss that always applies does not change the first line, because `condition` in `internal/engine/decide.go` takes the setup condition first.

- The recovery period of a table can be set to 1 to 35 days. That is about restoring a live table. The 35 days of the system backup are stated without any setting, on three pages. No quote says outright that the setting has no effect on it, and none says that it has.
- `delete-backup` takes the ARN of "an existing backup". No page says whether it works on a system backup. Not an automatic end, so not a condition.
- No page says whether `--table-name` of `list-backups` still finds a table that is gone. The command without it is the certain one. The person then looks for the table name in the list.
- An on-demand backup made earlier is another way back to an older state. `list-backups --backup-type ALL` shows both kinds. Backups made with AWS Backup are not in that list.
- The check before the run has to be done before: `describe-continuous-backups` needs the table.

## aws rds delete-db-instance

### Quotes

Final snapshot:

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_DeleteInstance.html>

> If you take a final snapshot, you can use it to restore your deleted DB instance.

> RDS retains both the final snapshot and any manual snapshots that you took previously.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.Retaining.html>

> The final snapshot doesn't expire.

No final snapshot:

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_DeleteInstance.html>

> If you don't take a final snapshot, then no final snapshot exists that you can restore later.

> If you need to restore an unintentionally deleted instance, contact AWS Support immediately.

> Recovery might be possible for a limited time after deletion, but it isn't guaranteed.

> If automated backups weren't turned on for the DB instance, recovery might not be possible.

> When you delete your DB instance, RDS doesn't delete manual DB snapshots.

> Deleting a database instance removes all its data and can affect related resources.

Automated backups, deleted by default:

> If you don't retain automated backups, RDS deletes the automated backups that reside in the same AWS Region as your DB instance.

> You can't recover these backups.

> If your automated backups have been replicated to another AWS Region, RDS keeps them even if you don't choose to retain automated backups.

<https://docs.aws.amazon.com/cli/latest/reference/rds/delete-db-instance.html>

> The default is to remove automated backups immediately after the DB instance is deleted.

Automated backups, kept:

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_DeleteInstance.html>

> If you retain automated backups, RDS keeps them for the retention period that is in effect for the DB instance at the time when you delete it.

> You can use automated backups to restore your DB instance to a time during but not after your retention period.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.Retaining.html>

> Effectively, they live as long their last system snapshot would have done, based on the settings for retention period the source instance had when you deleted it.

> Retained automated backups are removed by the system after their last system snapshot expires.

> Retained automated backups don't contain information about parameters or option groups.

> You can remove a retained automated backup in the same way that you can delete a DB instance.

Retention period and its default:

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html>

> You can set the backup retention period of a DB instance to between 0 and 35 days.

> Setting the backup retention period to 0 disables automated backups.

> If you create a DB instance using the Amazon RDS API or the AWS CLI and if you don't set the backup retention period, the default backup retention period is one day.

> If you create a DB instance using the console, the default backup retention period is seven days.

Settings that a restore does not bring back:

<https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-from-db-snapshot.html>

> The target database is created from the source database restore point with most of the source's original configuration, including the default security group and DB parameter group.

> By default, the new DB instance is created as a Single-AZ deployment, except when the instance is a SQL Server instance that has an option group associated with mirroring.

<https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-to-point-in-time.html>

> The target database is created with most of the original configuration, but in a system-selected Availability Zone, with the default security group, the default subnet group, and the default DB parameter group.

Neither snapshot option given:

<https://docs.aws.amazon.com/cli/latest/reference/rds/delete-db-instance.html>

> If you don't enable this parameter, you must specify the FinalDBSnapshotIdentifier parameter.

Aurora is different:

<https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/USER_DeleteCluster.html>

> When you delete the DB instances, the cluster and its associated cluster volume remain even after you delete all the DB instances.

> You can access the data again by attaching a new DB instance to the cluster.

### Options

| Option | Effect |
| --- | --- |
| `--db-instance-identifier` | names the thing, required |
| `--skip-final-snapshot` | chooses the outcome, takes the snapshot away. The worse option |
| `--no-skip-final-snapshot` | the default, needs `--final-db-snapshot-identifier` |
| `--final-db-snapshot-identifier` | chooses the outcome: a snapshot is made. Its value is needed in the undo |
| `--delete-automated-backups` | the default, changes nothing |
| `--no-delete-automated-backups` | chooses the outcome: the automated backups are kept |

Worse option: exists. The service refuses `--skip-final-snapshot` together with `--final-db-snapshot-identifier`, so that pair should end in the last outcome (`NotCertain`).

<https://docs.aws.amazon.com/cli/latest/reference/rds/delete-db-instance.html>

> If you enable this parameter and also enable SkipFinalShapshot, the command results in an error.

### Name

One identifier: 1 to 63 letters, numbers or hyphens, starting with a letter. No page says that an ARN is accepted, so do not accept one. Pattern: `<instance>`. Snapshot identifier: 1 to 255, starting with a letter.

<https://docs.aws.amazon.com/AmazonRDS/latest/APIReference/API_CreateDBInstance.html>

> Must contain from 1 to 63 letters, numbers, or hyphens.

<https://docs.aws.amazon.com/cli/latest/reference/rds/delete-db-instance.html>

> The DB instance identifier for the DB instance to be deleted.

### Undo and check

With a final snapshot: `aws rds restore-db-instance-from-db-snapshot --db-instance-identifier <instance> --db-snapshot-identifier <snapshot>`. Both values are in the command. Leaving out the subnet group and security groups gives the default ones.

<https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-from-db-snapshot.html>

> restore-db-instance-from-db-snapshot --db-instance-identifier <value> [--db-snapshot-identifier <value>]

> Creates a new DB instance from a DB snapshot.

Note, read-only: `aws rds describe-db-snapshots --db-snapshot-identifier <snapshot>` shows whether the snapshot is ready.

<https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-snapshots.html>

> describe-db-snapshots [--db-instance-identifier <value>] [--db-snapshot-identifier <value>]

> available - The DB snapshot is complete.

With kept automated backups: `aws rds restore-db-instance-to-point-in-time --source-dbi-resource-id <resource-id> --target-db-instance-identifier <instance> --use-latest-restorable-time`. The resource ID is not in the command. The person takes it from the check below. `--source-db-instance-identifier` does not work, because it has to match an existing instance.

<https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-to-point-in-time.html>

> restore-db-instance-to-point-in-time [--source-db-instance-identifier <value>] --target-db-instance-identifier <value>

> The resource ID of the source DB instance from which to restore.

> Must match the identifier of an existing DB instance.

> Specifies whether the DB instance is restored from the latest backup time.

Check before the run: `aws rds describe-db-instances --db-instance-identifier <instance>`: is `BackupRetentionPeriod` above 0?

<https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html>

> describe-db-instances [--db-instance-identifier <value>]

> The number of days for which automatic DB snapshots are retained.

> If the DB instance is a member of a DB cluster, indicates the name of the DB cluster that the DB instance is a member of.

Check after the run, and the note for the early end: `aws rds describe-db-instance-automated-backups --filters Name=status,Values=retained`. The option `--db-instance-identifier` "must match the identifier of an existing DB instance", so the filter is the certain form.

<https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instance-automated-backups.html>

> describe-db-instance-automated-backups [--dbi-resource-id <value>]

> For example, use this operation to find details about automated backups for previously deleted instances.

> retained - Automated backups for deleted instances and after backup replication is stopped.

> The earliest and latest time a DB instance can be restored to.

> If this parameter is specified, it must match the identifier of an existing DB instance.

### Answer and doubts

| Outcome, in this order | Tests | Way back |
| --- | --- | --- |
| both snapshot options | skip and final name | `NotCertain` |
| kept backups only | skip and `--no-delete-automated-backups` | `OnlyIf`: setup condition "automated backups were on", early end "the kept backups have not expired yet". No period |
| nothing kept | skip | `OnlyAChance` |
| snapshot and kept backups | final name and `--no-delete-automated-backups` | `OnlyIf`: always lost: some of its settings |
| snapshot | final name | `OnlyIf`: always lost: its automated backups (earlier points in time) and some of its settings |
| the rest | none | `NotCertain` |

- **No period for kept backups.** The retention period is 1 to 35 days, but the backups live only as long as the last system snapshot "would have done". That snapshot can already be many hours old at the time of the delete, so even one day from the delete is not certain. Leave a period out.
- The snapshot cases could be called `YES`, because all data at the time of the delete comes back. I propose `IF`, because the default deletes the automated backups for good and a restore brings back only "most of" the settings. This is the choice that promises less. The maintainer may prefer `YES` with notes.
- For AC2.6.5: `--db-instance-identifier orders` alone is `DON'T KNOW` too. For a normal instance the service refuses it (a snapshot name is needed). For an Aurora instance it works, and the Aurora page shows it, but the data stays in the cluster. So `"$DB"` in quotes and a plain name give the same answer, and it is also `DON'T KNOW`, for another reason than `$DB` without quotes.
- Aurora with `--skip-final-snapshot`: `NO` is too strict, because the data stays in the cluster. A note can say so, with the check `DBClusterIdentifier` in `describe-db-instances`.
- The CLI page also says "all automated backups for that instance are deleted and can't be recovered" without naming the option that keeps them. The user guide and the option text are more exact.
- "Recovery might be possible" is for `OnlyAChance`. An earlier manual snapshot is a second chance for an older state. Note: `aws rds describe-db-snapshots --snapshot-type manual`.

## aws ec2 terminate-instances

### Quotes

Way back (none, documented):

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/terminating-instances.html>

> Terminating an instance is permanent and irreversible.

> After you terminate an instance, you can no longer connect to it, and it can't be recovered.

Losses:

> All data stored on instance store volumes is permanently lost.

> All attached Amazon EBS volumes that are configured to be deleted on termination are also permanently deleted and can't be recovered.

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/how-ec2-instance-termination-works.html>

> When an instance terminates, the data on any instance store volumes and the data stored in the instance RAM is erased.

> For Amazon EBS root volumes and data volumes, the outcome depends on the Delete on termination setting of each volume.

What may remain:

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/preserving-volumes-on-termination.html>

> No (console) / false (CLI) – The volume is preserved when the instance is terminated.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html>

> Volumes deleted due to instance termination or root volume replacement are protected by Recycle Bin.

> Volumes of managed instances are not protected by Recycle Bin on deletion.

### Options

| Option | Effect |
| --- | --- |
| `--instance-ids` | names the things, required, takes a list |
| `--force`, `--no-force` | does not change the verdict. It can lose data that was not written yet |
| `--skip-os-shutdown`, `--no-skip-os-shutdown` | the same |
| `--dry-run`, `--no-dry-run` | see "For every command" |

Worse option: none for the verdict, which is `NO` already. `--force` and `--skip-os-shutdown` can lose a little more, so `Exists` is the more careful value.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/terminate-instances.html>

> To bypass the graceful shutdown, use the skipOsShutdown parameter; however, this might risk data integrity.

> If the graceful shutdown fails to complete within the timeout period, the instance shuts down forcibly without flushing the file system caches and metadata.

### Name

1 to 1000 IDs, separated by spaces after one `--instance-ids`. IDs only. Examples have the form `i-1234567890abcdef0`. No page that I read states the pattern, so use `<instance-id>` and nothing stricter.

> terminate-instances --instance-ids <value>

> Up to 1000 instance IDs.

### Undo and check

None for the instance. Notes, read-only: `aws ec2 describe-volumes --volume-ids <volume-id>` for a volume that was kept, and `aws ec2 list-volumes-in-recycle-bin` for one that was deleted. `aws ec2 describe-instances --instance-ids <instance-id>` before the run shows `DeleteOnTermination` for each volume.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-instances.html>

> describe-instances [--instance-ids <value>]

> Indicates whether the volume is deleted on instance termination.

### Answer and doubts

`NO`, documented.

- **Two official pages disagree about the volumes.** The EC2 page says that they "can't be recovered". The Recycle Bin page, which is more exact, says that they are protected when a rule matches. This does not change `NO`, which is about the instance. In `lost`, do not write that the volumes are lost in every case. Proposed: "the instance, its memory and its instance store data", and "every EBS volume set to be deleted with it, unless a Recycle Bin rule covered it".
- `--instance-ids` takes several words. `Option.TakesValue` in `form.go` seems to be for one value. Check that the engine takes `--instance-ids i-1 i-2` as two things.

## Recycle Bin: facts for the next three commands

It works only with a rule that somebody made before:

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html>

> Deleted resources are moved to the Recycle Bin only if they match an existing retention rule.

> If you delete a resource that does not match a retention rule, or if you do not have any retention rules at that time, that resource is permanently deleted; it is not moved to the Recycle Bin.

> When you create your first retention rule for a resource type in a Region, that rule might not become active and start retaining resources immediately.

> If a resource matches more than one retention rule upon deletion, then the retention rule with the longest retention period takes precedence.

Period:

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin.html>

> You can restore a resource from the Recycle Bin at any time before its retention period expires.

> If the retention period expires and the resource is not restored, the resource is permanently deleted from the Recycle Bin and it is no longer available for recovery.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-concepts.html>

> The supported retention periods are: EBS volumes: 1 - 7 days EBS snapshots and EBS-backed AMIs: 1 - 365 days

Nothing ends it early:

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html>

> You can't manually delete a resource from the Recycle Bin.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-update-rule.html>

> The changes do not affect resources that it previously sent to the Recycle Bin.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-delete-rule.html>

> Resources that were sent to the Recycle Bin before the retention rule was deleted continue to be retained in the Recycle Bin according to the retention period defined in the retention rule.

Check before the run: `aws rbin list-rules --resource-type <type>` with `EBS_VOLUME`, `EBS_SNAPSHOT` or `EC2_IMAGE`. It lists the rules of the Region. It does not say whether a rule fits this one thing: for a rule by tag the person compares the tags, and `list-rules` does not print the tags (`get-rule` does).

<https://docs.aws.amazon.com/cli/latest/reference/rbin/list-rules.html>

> list-rules --resource-type <value>

> Lists the Recycle Bin retention rules in the Region.

> The period value for which the retention rule is to retain resources, measured in days.

<https://docs.aws.amazon.com/cli/latest/reference/rbin/get-rule.html>

> get-rule --identifier <value>

> Only retention rules that are in the available state retain resources.

Why `Shortest: 24h` is a limit in our sense: a rule cannot have less than 1 day, later changes do not reach what is in the bin, and nobody can delete from the bin. What can be switched off is the rule itself, and that is the condition.

Longest: 7 days for volumes. For snapshots and AMIs the text says 365 days, but the same field has "max: 3650" in the CLI reference. Leave `Longest` out for these two, so that a late question gives `DON'T KNOW` and not a wrong "the time is over". For volumes too it is safe to leave it out.

<https://docs.aws.amazon.com/cli/latest/reference/rbin/list-rules.html>

> Constraints: min: 1 max: 3650

## aws ec2 delete-volume

### Quotes

See "Recycle Bin", and:

<https://docs.aws.amazon.com/ebs/latest/userguide/ebs-deleting-volume.html>

> If you delete a volume that matches a Recycle Bin retention rule, the volume is retained in the Recycle Bin instead of being immediately deleted.

> After deletion, its data is gone and the volume can't be attached to any instance.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-volume.html>

> Deletes the specified EBS volume.

<https://docs.aws.amazon.com/ebs/latest/userguide/ebs-deleting-snapshot.html>

> Deleting a volume has no effect on the snapshots made from it.

### Options

| Option | Effect |
| --- | --- |
| `--volume-id` | names the thing, required |
| `--dry-run`, `--no-dry-run` | see "For every command" |

Worse option: none.

### Name

One ID, for example `vol-049df61146c4d7901`. Pattern `<volume-id>`. No ARN is mentioned.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-volume.html>

> delete-volume --volume-id <value>

> The ID of the volume.

### Undo and check

Undo: `aws ec2 restore-volume-from-recycle-bin --volume-id <volume-id>`. It needs nothing else.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-volume-from-recycle-bin.html>

> restore-volume-from-recycle-bin --volume-id <value>

> Restores a volume from the Recycle Bin.

Check after the run: `aws ec2 list-volumes-in-recycle-bin --volume-ids <volume-id>`. The user guide writes `--volume-id`, but the synopsis has only `--volume-ids`. Use the synopsis.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html>

> list-volumes-in-recycle-bin [--volume-ids <value>]

> Lists one or more volumes that are currently in the Recycle Bin.

> The date and time when the volume is to be permanently deleted from the Recycle Bin.

Note for the case without a rule: `aws ec2 describe-snapshots --filters Name=volume-id,Values=<volume-id>` shows older snapshots.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-snapshots.html>

> The ID of the volume the snapshot is for.

### Answer and doubts

`IF a Recycle Bin rule covered it`, `Period{Shortest: 24h}`. Loss if there was no rule: the volume and its data.

- A volume of a managed instance is not protected (quote under `terminate-instances`).
- A person needs the permissions `ec2:ListVolumesInRecycleBin` and `ec2:RestoreVolumeFromRecycleBin`, which users do not have by default. A note.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-working-with-volumes.html>

> By default, users don't have permission to work with volumes that are in the Recycle Bin.

## aws ec2 delete-snapshot

### Quotes

See "Recycle Bin", and:

<https://docs.aws.amazon.com/ebs/latest/userguide/ebs-deleting-snapshot.html>

> If you delete a snapshot that matches a Recycle Bin retention rule, the snapshot is retained in the Recycle Bin instead of being immediately deleted.

> When you delete a snapshot, only the data that is referenced exclusively by that snapshot is removed.

> Although you can delete a snapshot that is still in progress, the snapshot must complete before the deletion takes effect.

> You can't delete a snapshot that is managed by the AWS Backup service using Amazon EC2.

### Options

| Option | Effect |
| --- | --- |
| `--snapshot-id` | names the thing, required |
| `--dry-run`, `--no-dry-run` | see "For every command" |

Worse option: none.

### Name

One ID, for example `snap-1234567890abcdef0`. Pattern `<snapshot-id>`.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-snapshot.html>

> delete-snapshot --snapshot-id <value>

> The ID of the EBS snapshot.

> Deletes the specified snapshot.

### Undo and check

Undo: `aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>`. It needs nothing else.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-snapshot-from-recycle-bin.html>

> restore-snapshot-from-recycle-bin --snapshot-id <value>

> Restores a snapshot from the Recycle Bin.

Check after the run: `aws ec2 list-snapshots-in-recycle-bin --snapshot-ids <snapshot-id>`.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-snapshots-in-recycle-bin.html>

> list-snapshots-in-recycle-bin [--snapshot-ids <value>]

> Lists one or more snapshots that are currently in the Recycle Bin.

> The date and time when the snapshot is to be permanently deleted from the Recycle Bin.

### Answer and doubts

`IF a Recycle Bin rule covered it`, `Period{Shortest: 24h}`. Loss if there was no rule: the snapshot, and the data that only it held.

- A snapshot that is still being made goes later, so the time can start later than the command. That is on the safe side. `MayStartLater` could be set, but it is not needed with an "at least".
- Fast snapshot restore may have to be enabled again after a restore. Small, a note at most.

## aws ec2 deregister-image

### Quotes

See "Recycle Bin", and:

<https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html>

> If a deregistered EBS-backed AMI matches a Recycle Bin retention rule, it moves to the Recycle Bin for the specified retention period.

> It can be restored before its retention period expires, after which it is permanently deleted.

> If the deregistered AMI doesn't match a retention rule, it is permanently deleted immediately.

> A deregistered AMI can't be used to launch new instances.

Its snapshots:

> Default: The snapshots are not deleted.

> Specifies whether to delete the snapshots associated with the AMI during deregistration.

> If a snapshot is associated with multiple AMIs, it is not deleted, regardless of this setting.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html>

> Only Amazon EBS-backed AMIs are supported.

> Before you can restore an AMI from the Recycle Bin, you must first restore all of its associated snapshots from the Recycle Bin and make sure that they are in the available state.

> If the snapshots that are associated with the AMI are deleted from the Recycle Bin, the AMI is no longer recoverable.

### Options

| Option | Effect |
| --- | --- |
| `--image-id` | names the thing, required |
| `--delete-associated-snapshots` | chooses the outcome: the snapshots need a rule too. The worse option |
| `--no-delete-associated-snapshots` | the default, changes nothing |
| `--dry-run`, `--no-dry-run` | see "For every command" |

Worse option: exists.

### Name

One ID, for example `ami-0abcdef1234567890`. Pattern `<image-id>`.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html>

> deregister-image --image-id <value>

> The ID of the AMI.

### Undo and check

Undo: `aws ec2 restore-image-from-recycle-bin --image-id <image-id>`. With `--delete-associated-snapshots`, first `aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>` for every snapshot. Their IDs are not in the command. The output of `deregister-image` lists them, and before the run `describe-images` shows them.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-image-from-recycle-bin.html>

> restore-image-from-recycle-bin --image-id <value>

> Restores an AMI from the Recycle Bin.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html>

> The deletion result for each snapshot associated with the AMI, including the snapshot ID and its success or error code.

Check before the run: `aws rbin list-rules --resource-type EC2_IMAGE`, and with the option also `EBS_SNAPSHOT`. `aws ec2 describe-images --image-ids <image-id>` shows whether the AMI is EBS-backed, and its snapshots.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-images.html>

> The type of root device used by the AMI.

Check after the run: `aws ec2 list-images-in-recycle-bin --image-ids <image-id>`.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-images-in-recycle-bin.html>

> list-images-in-recycle-bin [--image-ids <value>]

> Lists one or more AMIs that are currently in the Recycle Bin.

> The date and time when the AMI is to be permanently deleted from the Recycle Bin.

### Answer and doubts

Both outcomes: `OnlyIf` with `Period{Shortest: 24h}`. With `--delete-associated-snapshots` the shorter of two periods counts, and each is at least 1 day, so 1 day still holds.

- In the default case the snapshots stay as normal snapshots. If somebody deletes them later, the AMI in the bin is lost. That is a new command, so a note: "keep its snapshots until the AMI is back".
- In the default case, without a rule, a new AMI (with a new ID) can be made from the root snapshot. A note, not an undo:

<https://docs.aws.amazon.com/cli/latest/reference/ec2/register-image.html>

> You can use RegisterImage to create an Amazon EBS-backed Linux AMI from a snapshot of a root device volume.

## aws cognito-idp delete-user-pool

### Quotes

Way back, by someone else, and period:

<https://docs.aws.amazon.com/cognito-user-identity-pools/latest/APIReference/API_DeleteUserPool.html>

> In case of accidental deletion, contact Support within 14 days for restoration assistance.

> Amazon Cognito retains deleted user pools in an inactive state for 14 days, then begins a cleanup process that fully removes them from AWS systems.

After the period:

> Amazon Cognito begins full deletion of all resources from deleted user pools after 14 days.

> In the case of large user pools, the cleanup process might take significant additional time before all user data is permanently deleted.

Meanwhile:

> After you delete a user pool, users can no longer sign in to any associated applications.

> When you delete a user pool, it's no longer visible or operational in your AWS account.

The CLI page has the same text with "Amazon Web Services Support", which names the vendor:

<https://docs.aws.amazon.com/cli/latest/reference/cognito-idp/delete-user-pool.html>

> In case of accidental deletion, contact Amazon Web Services Support within 14 days for restoration assistance.

### Options

| Option | Effect |
| --- | --- |
| `--user-pool-id` | names the thing, required |

Worse option: none.

### Name

One ID, pattern `[\w-]+_[0-9a-zA-Z]+`, 1 to 55 characters, for example `us-west-2_aaaaaaaaa`. Our pattern: `<user-pool-id>`.

> delete-user-pool --user-pool-id <value>

> The ID of the user pool that you want to delete.

### Undo and check

Undo by hand: contact AWS Support and give the ID of the user pool, the Region and the time. The quote is the one above. No CLI command restores a pool. No command can show whether Support will do it, so the check has no command: "it's no longer visible".

### Answer and doubts

`IF AWS Support can restore it`, someone-else condition, fixed period of 14 days. This fits AC2.6.2.

- "Restoration assistance" is not a promise. `IF` carries that. No page says what a restored pool contains (domain, clients, passwords). Leave that out.
- The pages do not say which support plan is needed. A note may say so in neutral words, or leave it out.

## aws logs delete-log-group

### Quotes

<https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_DeleteLogGroup.html>

> Deletes the specified log group and permanently deletes all the archived log events associated with the log group.

### Options

| Option | Effect |
| --- | --- |
| `--log-group-name` | names the thing, required |

Worse option: none.

### Name

One name, 1 to 512 of `[\.\-_/#A-Za-z0-9]`. Names usually hold `/`, for example `/aws/lambda/x`, so the pattern has to be `<log-group...>`. An ARN holds `:` and does not fit the documented pattern, so refuse it.

<https://docs.aws.amazon.com/cli/latest/reference/logs/delete-log-group.html>

> delete-log-group --log-group-name <value>

> pattern: [\.\-_/#A-Za-z0-9]+

### Undo and check

None. Pages read that mention no way back (none has "restore", "recover" or "undo"):

- <https://docs.aws.amazon.com/cli/latest/reference/logs/delete-log-group.html>
- <https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_DeleteLogGroup.html>
- <https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/Working-with-log-groups-and-streams.html>
- <https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/protecting-log-groups-from-deletion.html>

### Answer and doubts

`NO`. The quote says "permanently deletes", which I read as documented (`Documented`). If "the documentation says it cannot be undone" seems too strong for that word, take `NotMentioned` with the four pages. The verdict and the exit code are the same.

- A log group with deletion protection refuses the command. A subscription or an export to S3 may hold copies. Not a way back, a note at most, and I collected no quote for it.

## aws organizations close-account

### Quotes

Way back, by someone else:

<https://docs.aws.amazon.com/cli/latest/reference/organizations/close-account.html>

> To reinstate a closed account, contact Amazon Web Services Support within the 90-day grace period while the account is in SUSPENDED status.

> Closes an Amazon Web Services member account within an organization.

<https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_accounts_reopen.html>

> In the case, ask AWS Support to reopen the member account.

> If the management account closed the member account, you can't reopen it yourself.

> The management account must be active.

Period:

> You can reopen a closed member account during the 90-day post-closure period.

> After 90 days, AWS permanently closes the account, and you can't reopen it.

<https://docs.aws.amazon.com/accounts/latest/reference/manage-acct-closing.html>

> The post-closure period is 90 days.

Losses:

> After the post-closure period, AWS permanently closes your AWS account, and you can no longer reopen it.

> AWS will also delete content and resources in your account (except for CloudTrail trails).

> After 30 days, Route 53 permanently deletes the domain.

> After the domain has been suspended, and depending on the domain's registrar, we will either delete the domain within 30 days or release the domain to its registrar.

> After an account has been closed, AWS will send daily emails for up to five days before we suspend the domain.

<https://docs.aws.amazon.com/cli/latest/reference/organizations/close-account.html>

> Resources remaining within the account after closing will be automatically deleted after 90 days.

> If the Amazon Web Services account you attempt to close is linked to an Amazon Web Services GovCloud (US) account, the CloseAccount request will close both accounts.

### Options

| Option | Effect |
| --- | --- |
| `--account-id` | names the thing, required |

Worse option: none.

### Name

One account ID of 12 digits, pattern `^\d{12}$`. Our pattern: `<account-id>`.

> close-account --account-id <value>

### Undo and check

Undo by hand: sign in to the management account, open a case of the type "Account and billing" in the AWS Support Center, and ask to reopen the member account, with its ID.

<https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_accounts_reopen.html>

> For the case type, choose Account and billing.

> Include the member account ID.

No command shows whether Support will do it, so the check has no command. Note, read-only: `aws organizations describe-account --account-id <account-id>` shows the state. It works only from the management account or a delegated administrator.

<https://docs.aws.amazon.com/cli/latest/reference/organizations/describe-account.html>

> describe-account --account-id <value>

> Retrieves Organizations-related information about the specified account.

> Each state represents a specific phase in the account lifecycle.

### Answer and doubts

`IF AWS Support reopens it`, someone-else condition, fixed period of 90 days.

- **The quote in `docs/sources.md` misleads for this command.** "you can reopen it within 90 days" is for an account that its owner closed. This command is run from the management account, and then only AWS Support can reopen it.
- Domains registered in the account through Route 53 can go for good long before the 90 days are over. Name them under `lost`, for every case.
- The closing runs in the background and can take minutes, so the 90 days start at the command or a little later. Counting from the command is the safe side. The page counts "from the day you closed the account".
- The state is in change: `close-account` speaks of `SUSPENDED`, the account state page of `CLOSED`. The field `Status` was to be retired on 2026-09-09. In the note, tell the person to read `State`, and do not name one value.

## Found on the way

- `docs/sources.md` has the EC2 quote on `terminating-instances.html` right, but see the disagreement about volumes above.
- These old addresses lead to the start page of the guide without an error, so a quote check would only say "not found": `ebs/latest/userguide/recycle-bin-considerations.html` (now `recycle-bin-factors.html`) and `amazondynamodb/latest/developerguide/pointintimerecovery_beforeyoubegin.html` (now part of `Point-in-time-recovery.html`).
- No undo was tried, so `Tried` is `NotOnARealAccount` for each.
