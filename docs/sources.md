# Sources

Quotes read on 2026-12-26, one block per command. They are raw material for the rules, not rules yet: the exact conditions still need to be checked.

## AWS

### aws kms schedule-key-deletion

<https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html>

> By default, AWS KMS applies a waiting period of 30 days, but you can specify a waiting period of 7-30 days.
>
> Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key.
>
> If you do not include a value, it defaults to 30.
>
> If the KMS key is a multi-Region primary key with replica keys, the waiting period begins when the last of its replica keys is deleted.
>
> After the waiting period ends, AWS KMS deletes the KMS key.
>
> When a KMS key is deleted, all data that was encrypted under the KMS key is unrecoverable.
>
> The only exception is a multi-Region replica key, or an asymmetric or HMAC KMS key with imported key material.

The last five were read on 2026-12-27.

<https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html>

> However, the actual waiting period might be up to 24 hours longer than the one you scheduled.

<https://docs.aws.amazon.com/cli/latest/reference/kms/describe-key.html>

> `describe-key --key-id <value>`
>
> The date and time after which KMS deletes this KMS key.
>
> When the primary key in a multi-Region key is scheduled for deletion but still has replica keys, its key state is PendingReplicaDeletion and the length of its waiting period is displayed in the PendingDeletionWindowInDays field.

Read on 2026-12-29.

### aws kms cancel-key-deletion (the undo)

<https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html>

> When this operation succeeds, the key state of the KMS key is Disabled.
>
> To enable the KMS key, use EnableKey.

<https://docs.aws.amazon.com/cli/latest/reference/kms/cancel-key-deletion.html>

> `cancel-key-deletion --key-id <value>`

<https://docs.aws.amazon.com/cli/latest/reference/kms/enable-key.html>

> `enable-key --key-id <value>`

Read on 2026-12-27.

### aws secretsmanager delete-secret

<https://docs.aws.amazon.com/secretsmanager/latest/apireference/API_DeleteSecret.html>

> The minimum recovery window is 7 days.
>
> The default recovery window is 30 days.
>
> At any time before recovery window ends, you can use RestoreSecret to remove the DeletionDate and cancel the deletion of the secret.
>
> The number of days from 7 to 30 that Secrets Manager waits before permanently deleting the secret.
>
> If you don't use either, then by default Secrets Manager uses a 30 day recovery window.
>
> This value is the date and time of the delete request plus the number of days in RecoveryWindowInDays.
>
> When a secret is scheduled for deletion, you cannot retrieve the secret value.
>
> At the end of the recovery window, Secrets Manager deletes the secret permanently.
>
> Deletes a secret and all of its versions.
>
> When you delete a replica, it is deleted immediately.

With `--force-delete-without-recovery`, on the same page:

> If you delete a secret with the ForceDeleteWithoutRecovery parameter, then you have no opportunity to recover the secret.
>
> You lose the secret permanently.

The undo, and what shows the state:

<https://docs.aws.amazon.com/cli/latest/reference/secretsmanager/restore-secret.html>

> `restore-secret --secret-id <value>`

<https://docs.aws.amazon.com/cli/latest/reference/secretsmanager/describe-secret.html>

> `describe-secret --secret-id <value>`
>
> If it is not scheduled for deletion, this field is omitted.

All but the first two were read on 2026-12-27.

### aws s3 rm

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectVersions.html>

> When versioning is enabled, a simple DELETE cannot permanently delete an object.
>
> You cannot recover permanently removed objects.

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjects.html>

> If your bucket is unversioned, you can specify the object's key in the Delete API operations and Amazon S3 will permanently delete the object.

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectsfromVersioningSuspendedBuckets.html>

> you'll lose the content for the null version when a delete marker replaces it.

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/intro-lifecycle-rules.html>

> Use this action to direct Amazon S3 to permanently delete noncurrent versions of objects.

<https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetBucketLifecycleConfiguration.html>

> The lifecycle configuration does not exist.

The last four were read on 2026-12-27.

### aws s3api delete-object (the undo) and the checks for aws s3 rm

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/ManagingDelMarkers.html>

> To undelete the object, you must delete this delete marker.

<https://docs.aws.amazon.com/cli/latest/reference/s3api/delete-object.html>

> `delete-object --bucket <value> --key <value>`
>
> Required to permanently delete a versioned object if versioning is configured with MFA delete enabled.

The last one was read on 2026-12-29.

<https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html>

> `get-bucket-versioning --bucket <value>`
>
> Returns the versioning state of a bucket.
>
> Specifies whether MFA delete is enabled in the bucket versioning configuration.

The last one was read on 2026-12-29.

<https://docs.aws.amazon.com/cli/latest/reference/s3api/list-object-versions.html>

> `list-object-versions --bucket <value>`
>
> Returns metadata about all versions of the objects in a bucket.

<https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html>

> `get-bucket-lifecycle-configuration --bucket <value>`
>
> Returns the lifecycle configuration information set on the bucket.

Read on 2026-12-27.

### aws s3 rb

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/delete-bucket.html>

> If a bucket is deleted, it can't be restored by AWS.
>
> If you delete a bucket in the shared global namespace, be aware that another AWS account can use the same general purpose bucket name for a new bucket and can therefore potentially receive requests intended for the deleted bucket.
>
> We recommend creating buckets in your account regional namespace for assurance that only your account can ever own these bucket names.
>
> If versioning is enabled, using the rb command with the --force parameter doesn't delete versioned objects, so the bucket deletion fails because the bucket isn't empty.

<https://docs.aws.amazon.com/cli/latest/reference/s3/rb.html>

> Deletes an empty S3 bucket.
>
> Deletes all objects in the bucket including the bucket itself.

The quote about a namespace of your own was read on 2026-12-28, the others after the first one on 2026-12-27.

### aws dynamodb delete-table

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html>

> When you delete a table that has point-in-time recovery enabled, DynamoDB automatically creates a backup snapshot called a system backup and retains it for 35 days (at no additional cost).
>
> The system backup will be created upon table deletion, and is a snapshot of the table right before the table is deleted.
>
> You can use the system backup to restore the deleted table to the state it was in before deletion.
>
> ContinuousBackupsStatus is always ENABLED for a DynamoDB table and can't be disabled.

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/delete-table.html>

> The DeleteTable operation deletes a table and all of its items.

The undo and the checks:

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/restore-table-from-backup.html>

> `restore-table-from-backup --target-table-name <value> --backup-arn <value>`

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/describe-continuous-backups.html>

> `describe-continuous-backups --table-name <value>`
>
> If point in time recovery is enabled, PointInTimeRecoveryStatus will be set to ENABLED.

<https://docs.aws.amazon.com/cli/latest/reference/dynamodb/list-backups.html>

> `list-backups [--table-name <value>]`
>
> SYSTEM - If you delete a table with point-in-time recovery enabled, a SYSTEM backup is automatically created and is retained for 35 days (at no additional cost).
>
> This SYSTEM on-demand backup expires automatically 35 days after its creation.
>
> Time at which the backup was created.
>
> Possible values: CREATING DELETED AVAILABLE

What a restore does not bring back, and what it needs:

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/CreateBackup.html>

> You must manually set up the following on the restored table: Auto scaling policies AWS Identity and Access Management (IAM) policies Amazon CloudWatch metrics and alarms Tags Stream settings Time to Live (TTL) settings Deletion protection settings Point in time recovery (PITR) settings

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/encryption.usagenotes.html>

> Any existing on-demand backups remain encrypted with the customer managed key that was used when those backups were created. You will need that same key to restore those backups.

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Point-in-time-recovery.html>

> When you restore the table, the backup restores to an independent table that is not part of the global table.

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Restore.Tutorial.html>

> Tables restored from backups are always created using the DynamoDB Standard table class.

The last two about `list-backups` and those about a restore were read on 2026-12-28, the others after the first one on 2026-12-27.

### aws rds delete-db-instance

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_DeleteInstance.html>

> If you don't take a final snapshot, then no final snapshot exists that you can restore later.
>
> If you retain automated backups, RDS keeps them for the retention period that is in effect for the DB instance at the time when you delete it.
>
> If you take a final snapshot, you can use it to restore your deleted DB instance.
>
> You can't recover these backups.
>
> If your automated backups have been replicated to another AWS Region, RDS keeps them even if you don't choose to retain automated backups.
>
> If you need to restore an unintentionally deleted instance, contact AWS Support immediately.
>
> Recovery might be possible for a limited time after deletion, but it isn't guaranteed.
>
> Deleting a database instance removes all its data and can affect related resources.
>
> When you delete your DB instance, RDS doesn't delete manual DB snapshots.
>
> If you delete a DB instance that has read replicas in the same AWS Region, each read replica is automatically promoted to a standalone DB instance.

The last one was read on 2026-12-29.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.Promote.html>

> You can't use the DB instance as a replication target because it is no longer a read replica.

Read on 2026-12-29.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.XRgn.html>

> For Db2, MariaDB, Microsoft SQL Server, MySQL, and Oracle DB instances, when the source DB instance for a cross-Region read replica is deleted, the read replica is promoted.
>
> For PostgreSQL DB instances, when the source DB instance for a cross-Region read replica is deleted, the replication status of the read replica is set to `terminated`. The read replica isn't promoted. You have to promote the read replica manually or delete it.

Read on 2026-12-29.

<https://docs.aws.amazon.com/cli/latest/reference/rds/delete-db-instance.html>

> The default is to remove automated backups immediately after the DB instance is deleted.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.Retaining.html>

> The final snapshot doesn't expire.
>
> Retained automated backups are removed by the system after their last system snapshot expires.
>
> You can remove a retained automated backup in the same way that you can delete a DB instance.
>
> Retained automated backups don't contain information about parameters or option groups.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_WorkingWithAutomatedBackups.BackupRetention.html>

> Setting the backup retention period to 0 disables automated backups.

<https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/USER_DeleteCluster.html>

> When you delete the DB instances, the cluster and its associated cluster volume remain even after you delete all the DB instances.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-secrets-manager.html>

> If you delete a DB instance that manages a secret in Secrets Manager, the secret and its associated metadata are also deleted.

The last one was read on 2026-12-28, the others after the first two on 2026-12-27.

### The undo and the checks for aws rds delete-db-instance

From the final snapshot:

<https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-from-db-snapshot.html>

> `restore-db-instance-from-db-snapshot --db-instance-identifier <value> [--db-snapshot-identifier <value>]`
>
> The target database is created from the source database restore point with most of the source's original configuration, including the default security group and DB parameter group.

<https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-snapshots.html>

> `describe-db-snapshots [--db-instance-identifier <value>] [--db-snapshot-identifier <value>]`
>
> available - The DB snapshot is complete.
>
> manual - Return all DB snapshots that have been taken by my Amazon Web Services account.
>
> awsbackup - Return the DB snapshots managed by the Amazon Web Services Backup service.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_RestoreFromSnapshot.html>

> When you restore a DB instance, the default virtual private cloud (VPC), DB subnet group, and VPC security group are associated with the restored instance, unless you choose different ones.
>
> The default DB parameter group is associated with the restored instance, unless you choose a different one.
>
> If you don't specify a KMS key, the restored DB instance uses the same encryption settings as the DB snapshot.
>
> The key must be enabled, and you must have permission to use it.
>
> When you restore a snapshot of a magnetic volume, you must choose a different storage type
>
> if the source DB instance uses Oracle Transparent Data Encryption (TDE), the restored DB instance must use an option group that has the TDE option.

From the kept automated backups:

<https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-to-point-in-time.html>

> `restore-db-instance-to-point-in-time [--source-db-instance-identifier <value>] --target-db-instance-identifier <value>`
>
> The resource ID of the source DB instance from which to restore.
>
> Specifies whether the DB instance is restored from the latest backup time.
>
> The target database is created with most of the original configuration, but in a system-selected Availability Zone, with the default security group, the default subnet group, and the default DB parameter group.
>
> This operation doesn't apply to Aurora MySQL and Aurora PostgreSQL.

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_PIT.html>

> RDS uploads transaction logs for DB instances to Amazon S3 every five minutes.
>
> If you don't specify a KMS key, the restored DB instance uses the same encryption settings as the source DB instance.
>
> Setting any database into one of these modes causes the latest restorable time to stop moving ahead for the whole instance.
>
> With the BYOL model, your RDS for Db2 DB instances must be associated with a custom parameter group that contains your IBM Site ID and your IBM Customer ID.

<https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html>

> `describe-db-instances [--db-instance-identifier <value>]`
>
> The number of days for which automatic DB snapshots are retained.
>
> The latest time to which a database in this DB instance can be restored with point-in-time restore.

<https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instance-automated-backups.html>

> `describe-db-instance-automated-backups [--dbi-resource-id <value>]`
>
> For example, use this operation to find details about automated backups for previously deleted instances.
>
> retained - Automated backups for deleted instances and after backup replication is stopped.
>
> The latest time you can restore an instance to.

These were read on 2026-12-27 or 2026-12-28. The rule has the date of each.

### aws ec2 terminate-instances

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/terminating-instances.html>

> Terminating an instance is permanent and irreversible.
>
> After you terminate an instance, you can no longer connect to it, and it can't be recovered.
>
> All attached Amazon EBS volumes that are configured to be deleted on termination are also permanently deleted and can't be recovered.

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/how-ec2-instance-termination-works.html>

> When an instance terminates, the data on any instance store volumes and the data stored in the instance RAM is erased.
>
> For Amazon EBS root volumes and data volumes, the outcome depends on the Delete on termination setting of each volume.
>
> Any Elastic IP addresses associated with the instance are detached.

The page about the Recycle Bin is more exact about the volumes than the first one:

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html>

> Volumes deleted due to instance termination or root volume replacement are protected by Recycle Bin.
>
> Deleted resources are moved to the Recycle Bin only if they match an existing retention rule.
>
> You cannot restore these volumes but you can discover them if they have not yet been deleted.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html>

> `list-volumes-in-recycle-bin [--volume-ids <value>]`
>
> Lists one or more volumes that are currently in the Recycle Bin.
>
> The date and time when the volume is to be permanently deleted from the Recycle Bin.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/terminate-instances.html>

> To bypass the graceful shutdown, use the skipOsShutdown parameter; however, this might risk data integrity.
>
> If the graceful shutdown fails to complete within the timeout period, the instance shuts down forcibly without flushing the file system caches and metadata.

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/using-instance-addressing.html>

> We release the public IP address when the instance is stopped, hibernated, or terminated.

"These volumes" are those whose time in the Recycle Bin is over. This quote, the one about the date and time, and those about IP addresses were read on 2026-12-28, the others after the first one on 2026-12-27.

### aws ec2 delete-volume, delete-snapshot, deregister-image

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin.html>

> You can restore a resource from the Recycle Bin at any time before its retention period expires.
>
> If the retention period expires and the resource is not restored, the resource is permanently deleted from the Recycle Bin and it is no longer available for recovery.
>
> Some resources might still appear in the Recycle Bin console or in the AWS CLI and API output for a short period after their retention periods have expired and they have been permanently deleted.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-concepts.html>

> To enable and use Recycle Bin, you must create retention rules in the AWS Regions in which you want to protect your resources.
>
> Resources (of the specified type) that have at least one of these tag key and value pairs are automatically retained in the Recycle Bin upon deletion.
>
> However, you can specify exclusion tags to exclude resources that have specific tags.
>
> The retention period to retain resources after they are deleted.
>
> EBS volumes: 1 - 7 days
>
> EBS snapshots and EBS-backed AMIs: 1 - 365 days

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html>

> Deleted resources are moved to the Recycle Bin only if they match an existing retention rule.
>
> If you delete a resource that does not match a retention rule, or if you do not have any retention rules at that time, that resource is permanently deleted; it is not moved to the Recycle Bin.
>
> When you create your first retention rule for a resource type in a Region, that rule might not become active and start retaining resources immediately.
>
> You can't manually delete a resource from the Recycle Bin. The resource will be automatically deleted when its retention period expires.
>
> Volumes of managed instances are not protected by Recycle Bin on deletion.
>
> You cannot restore these volumes but you can discover them if they have not yet been deleted.
>
> If you restore the snapshot, after fast snapshot restore has been disabled, it remains disabled.
>
> If a snapshot is shared when it is deleted, it is automatically unshared when it is sent to the Recycle Bin. If you restore the snapshot, all of the previous sharing permissions are automatically restored.
>
> it is no longer managed by the AWS service that created it
>
> If the snapshot is restored from the Recycle Bin before the policy's retention threshold is reached, Amazon Data Lifecycle Manager will delete the snapshot when the policy's retention threshold is reached.
>
> To use an archived snapshot that is in the Recycle Bin, you must first recover the snapshot from the Recycle Bin and then restore it from the archive tier to the standard tier.
>
> Only Amazon EBS-backed AMIs are supported.
>
> make the retention period for the snapshots the same or longer than the retention period for the AMIs.
>
> If an AMI is shared when it is deleted, it is automatically unshared when it is sent to the Recycle Bin. If you restore the AMI, all of the previous sharing permissions are automatically restored.
>
> Before you can restore an AMI from the Recycle Bin, you must first restore all of its associated snapshots from the Recycle Bin and make sure that they are in the available state.
>
> If the snapshots that are associated with the AMI are deleted from the Recycle Bin, the AMI is no longer recoverable.

"These volumes" are those whose time in the Recycle Bin is over. The page says of an AMI too that it is no longer managed by the service that created it.

<https://docs.aws.amazon.com/ebs/latest/userguide/restore-archived-snapshot.html>

> If you are restoring snapshots that are associated with a disabled AMI, and you intend to use that AMI, you must first permanently restore all of the associated snapshots and then re-enable a disabled AMI before you can use it.

What happens to a rule later does not change the time of what is already in the Recycle Bin:

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-delete-rule.html>

> Resources that were sent to the Recycle Bin before the retention rule was deleted continue to be retained in the Recycle Bin according to the retention period defined in the retention rule.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-update-rule.html>

> the changes only apply to new resources that it retains.

Who can restore:

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-working-with-volumes.html>

> By default, users don't have permission to work with volumes that are in the Recycle Bin.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-working-with-snaps.html>

> By default, users don't have permission to work with snapshots that are in the Recycle Bin.

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-working-with-amis.html>

> By default, users don't have permission to work with AMIs that are in the Recycle Bin.

What the commands do:

<https://docs.aws.amazon.com/ebs/latest/userguide/ebs-deleting-volume.html>

> After deletion, its data is gone and the volume can't be attached to any instance.

The same page names the Recycle Bin as the exception.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html>

> It can be restored before its retention period expires, after which it is permanently deleted.
>
> If the deregistered AMI doesn't match a retention rule, it is permanently deleted immediately.
>
> Default: The snapshots are not deleted.
>
> The deletion result for each snapshot associated with the AMI, including the snapshot ID and its success or error code.

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/deregister-ami.html>

> However, if a snapshot is associated with multiple AMIs, it won't be deleted even if specified for deletion, although the AMI will still be deregistered.

The commands that are shown:

<https://docs.aws.amazon.com/cli/latest/reference/rbin/list-rules.html>

> `list-rules --resource-type <value>`
>
> Lists the Recycle Bin retention rules in the Region.

<https://docs.aws.amazon.com/cli/latest/reference/rbin/get-rule.html>

> `get-rule --identifier <value>`
>
> Only retention rules that are in the available state retain resources.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html>

> `list-volumes-in-recycle-bin [--volume-ids <value>]`
>
> Lists one or more volumes that are currently in the Recycle Bin.
>
> The date and time when the volume is to be permanently deleted from the Recycle Bin.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-snapshots-in-recycle-bin.html>

> `list-snapshots-in-recycle-bin`
>
> Lists one or more snapshots that are currently in the Recycle Bin.
>
> The date and time when the snapshot is to be permanently deleted from the Recycle Bin.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/list-images-in-recycle-bin.html>

> `list-images-in-recycle-bin`
>
> Lists one or more AMIs that are currently in the Recycle Bin.
>
> The date and time when the AMI is to be permanently deleted from the Recycle Bin.

<https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-volume-from-recycle-bin.html>

> `restore-volume-from-recycle-bin --volume-id <value>`

<https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-snapshot-from-recycle-bin.html>

> `restore-snapshot-from-recycle-bin --snapshot-id <value>`

<https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-image-from-recycle-bin.html>

> `restore-image-from-recycle-bin --image-id <value>`

These were read on 2026-12-28, but the one about an existing rule and the first two about the list of volumes on 2026-12-27.

### aws cognito-idp delete-user-pool

<https://docs.aws.amazon.com/cognito-user-identity-pools/latest/APIReference/API_DeleteUserPool.html>

> In case of accidental deletion, contact Support within 14 days for restoration assistance.
>
> Amazon Cognito retains deleted user pools in an inactive state for 14 days, then begins a cleanup process that fully removes them from AWS systems.
>
> After you delete a user pool, users can no longer sign in to any associated applications.
>
> Amazon Cognito begins full deletion of all resources from deleted user pools after 14 days.

All but the first were read on 2026-12-27.

### aws organizations close-account

This command is run from the management account, and then only AWS Support can reopen the member account:

<https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_accounts_reopen.html>

> If the management account closed the member account, you can't reopen it yourself.
>
> In the case, ask AWS Support to reopen the member account.
>
> You can reopen a closed member account during the 90-day post-closure period.
>
> After 90 days, AWS permanently closes the account, and you can't reopen it.
>
> If the management account isn't active or has a billing issue, you can't reopen the member account.
>
> Your organization can block reopening with a service control policy (SCP) that denies the account:ReopenAccount action.

<https://docs.aws.amazon.com/cli/latest/reference/organizations/close-account.html>

> To reinstate a closed account, contact Amazon Web Services Support within the 90-day grace period while the account is in SUSPENDED status.
>
> Resources remaining within the account after closing will be automatically deleted after 90 days.
>
> If the Amazon Web Services account you attempt to close is linked to an Amazon Web Services GovCloud (US) account, the CloseAccount request will close both accounts.

<https://docs.aws.amazon.com/cli/latest/reference/organizations/describe-account.html>

> `describe-account --account-id <value>`
>
> Each state represents a specific phase in the account lifecycle.

Domains can go earlier, and the account with them:

<https://docs.aws.amazon.com/accounts/latest/reference/manage-acct-closing.html>

> After 30 days, Route 53 permanently deletes the domain.
>
> After the domain has been suspended, and depending on the domain's registrar, we will either delete the domain within 30 days or release the domain to its registrar.
>
> Without email, you cannot recover the account, and without the account, you cannot reinstate the domain.
>
> This also applies to member accounts whose root user email addresses use domains registered in this account.

After it is reopened:

<https://docs.aws.amazon.com/accounts/latest/reference/manage-acct-reopening.html>

> Some resources and subscriptions are not restored to a running state automatically.

The page then names EC2 instances, RDS databases and AWS Marketplace subscriptions.

The page about closing has this for an account that its owner closed, so the rule does not use it:

> After you've closed it, you can reopen it within 90 days from the day you closed the account.

The last two quotes about reopening from the management account, the last two about domains and the one about what is not restored were read on 2026-12-28, the others on 2026-12-27.

### aws logs delete-log-group

<https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_DeleteLogGroup.html>

> Deletes the specified log group and permanently deletes all the archived log events associated with the log group.

<https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_PutLogEvents.html>

> Events older than 14 days or preceding the log group's retention period are rejected while processing remaining valid events.

The second page was read on 2026-12-28. The pages without a word about a way back were read on 2026-12-27:

- <https://docs.aws.amazon.com/cli/latest/reference/logs/delete-log-group.html>
- <https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_DeleteLogGroup.html>
- <https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/Working-with-log-groups-and-streams.html>
- <https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/protecting-log-groups-from-deletion.html>

### aws sqs purge-queue

<https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html>

> When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue.
>
> The message deletion process takes up to 60 seconds.
>
> Messages sent to the queue after you call PurgeQueue might be deleted while the queue is being purged.

The last two were read on 2026-12-28.

## Google Cloud

### gcloud projects delete

<https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>

> During this period, project owners can restore the project.
>
> Project owners can restore a deleted project within the 30-day recovery period that begins when the project is shut down.
>
> This action immediately moves the project into a 30-day recovery period, after which the project and all associated data are permanently deleted.
>
> After 30 days, the project and all its resources are permanently deleted and can't be recovered.
>
> You can recover most resources if you restore a project within the 30-day period.
>
> While most resources are recoverable within the 30-day window, some services—such as Cloud Storage and Pub/Sub—might delete resources much sooner.
>
> These might not be fully recoverable even if the project is restored.
>
> To restore a project, you must have the resourcemanager.projects.undelete permission on the project.
>
> If you have active CUDs in a project, deleting the project can lead to unexpected billing issues or cancellation of the discounts.
>
> For example, Cloud Storage resources that are protected by soft delete might be deleted after 7 days, depending on the soft delete retention duration
>
> The project is immediately marked for deletion and becomes unusable.
>
> Once a project is fully deleted, its ID can't be reused.

After the undo, on the same page:

> You must manually link the project to a Cloud Billing account.
>
> You might need to wait a few hours before you can successfully link a recently restored project to a billing account.
>
> It can take up to 36 hours for all services within a restored project to become fully functional.
>
> In particular, OAuth clients may take 1 to 3 days to be fully operational after a project is restored.
>
> Some services might need to be restarted manually.
>
> The output displays the lifecycleState and other project details, as shown in the following example:

A bucket can go at once:

<https://docs.cloud.google.com/storage/docs/soft-delete>

> Buckets that don't have soft delete enabled might be deleted immediately when a project is deleted, and might not be restorable.
>
> If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter.

The undo, and what shows the state:

<https://docs.cloud.google.com/sdk/gcloud/reference/projects/undelete>

> `gcloud projects undelete PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]`

<https://docs.cloud.google.com/sdk/gcloud/reference/projects/describe>

> `gcloud projects describe PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]`

The sentences about most resources, the permission, the discounts, the 7 days, the project that becomes unusable, its ID, the few hours and the OAuth clients were read on 2026-12-28, the others after the first on 2026-12-27.

### gcloud iam service-accounts delete

<https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>

> You can usually undelete a deleted service account if it meets these criteria:
>
> The service account was deleted less than 30 days ago.
>
> There is no existing service account with the same name as the deleted service account.
>
> However, you cannot undelete the original service account, because the new service account has the same name.
>
> To address this issue, delete the new service account, then try to undelete the original service account.
>
> After 30 days, IAM permanently removes the service account. Google Cloud cannot recover the service account after it is permanently removed, even if you file a support request.
>
> When you undelete a service account, you must provide its numeric ID.
>
> The numeric ID is appended to the name of the deleted service account.
>
> Alternatively, you can search your audit logs for the DeleteServiceAccount operation that deleted the service account:
>
> the service account's identity does not change, and the service account retains its roles.

"Usually" is not a promise, and the pages of the API are more careful still:

<https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts/undelete>

> It is not always possible to restore a deleted service account. Use this method only as a last resort.

<https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts/delete>

> After you delete a service account, you might not be able to undelete it.

A role that was taken away in the meantime stays away:

<https://docs.cloud.google.com/iam/docs/allow-policies>

> If you remove a deleted principal from a role binding, then undelete the principal, the principal is not added back to the role binding.

The undo, which is no longer only in beta, and what shows the number for it:

<https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/undelete>

> `gcloud iam service-accounts undelete ACCOUNT_ID [GCLOUD_WIDE_FLAG …]`
>
> The deleted service account's unique ID must be provided when using the undelete command.

<https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe>

> `gcloud iam service-accounts describe SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …]`
>
> This command shows metadata for a service account.

<https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts>

> The unique, stable numeric ID for the service account.

All were read on 2026-12-28.

### gcloud storage rm

<https://docs.cloud.google.com/storage/docs/soft-delete>

> Soft delete is enabled by default for all buckets that support it, with a default retention duration of 7 days.
>
> The default retention duration is 7 days and you can customize the retention duration between 3 days and 90 days.
>
> To disable soft delete, you set the retention duration to 0.
>
> During this time, the object or bucket can't be permanently deleted and can be restored.
>
> Zonal buckets that use Rapid Bucket don't support soft delete.
>
> Resources that were deleted before the new policy took effect are retained for the retention period that was active at their time of deletion.
>
> The soft delete policy includes a retention duration that defines how long soft-deleted resources are retained before they're permanently deleted.
>
> The soft delete feature preserves objects and buckets that get deleted or overwritten by retaining them in a soft-deleted state for a specified period of time.

An overwritten object is kept too, so the list can have an older one. Pausing changes the end:

<https://docs.cloud.google.com/storage/docs/pause-hard-deletions>

> When you pause hard deletions for a bucket, soft-deleted objects are instead retained in a soft-deleted state indefinitely, regardless of their soft delete retention durations.
>
> If any objects have passed their retention duration, they're permanently deleted when you resume hard deletions.

So only 3 days are certain, and only when soft delete is on:

<https://docs.cloud.google.com/storage/docs/deleting-objects>

> If you disable soft delete on a bucket, you can't recover deleted objects from that bucket.

The undo, and what it does. On the page about soft delete:

> When you restore an object, Cloud Storage generates a new version of the object.
>
> all restored objects are written to the Standard storage class
>
> the restored object will overwrite the existing live version.
>
> The overwritten object that was formerly live is then automatically soft-deleted.

<https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore>

> `gcloud storage restore [URLS …]`
>
> Restore latest soft-deleted version of object in a bucket.
>
> Restore a specific soft-deleted version of object in a bucket by specifying the generation.
>
> Preserves ACLs when copying in the cloud. This option is Cloud Storage-only, and you need OWNER access to all copied objects.

The last one was read on 2026-12-29.

<https://docs.cloud.google.com/storage/docs/json_api/v1/objects/restore>

> The restored object inherits the bucket's default object ACL, unless copySourceAcl is true.

With Object Versioning on, the undo is another one, a copy of the noncurrent version. On the page about soft delete:

> If you also have Object Versioning enabled on your bucket, deleted live objects become noncurrent
>
> When you delete a noncurrent object, it becomes soft-deleted.

<https://docs.cloud.google.com/storage/docs/object-versioning>

> Cloud Storage retains a noncurrent object version each time you replace or delete a live object version, as long as you don't specify the generation number of the live version.
>
> Even with Object Versioning disabled, you can make a copy of one of the existing noncurrent versions, which effectively restores the version.

<https://docs.cloud.google.com/storage/docs/using-versioned-objects>

> `gcloud storage cp gs://BUCKET_NAME/OBJECT_NAME#GENERATION_NUMBER gs://BUCKET_NAME`

The rule describes this copy only in words, because `#` starts a comment in some shells.

A restored object can go again, and a bucket or project that is deleted too changes the undo:

<https://docs.cloud.google.com/storage/docs/lifecycle>

> When an object meets the criteria of one of the rules, Cloud Storage automatically performs a specified action on the object.

<https://docs.cloud.google.com/storage/docs/use-soft-deleted-buckets>

> After a bucket is soft deleted, you must restore the bucket before you can list or restore the soft-deleted objects in it.

On the page about soft delete:

> If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter.

What shows the settings and the object:

<https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/describe>

> `gcloud storage buckets describe URL`

<https://docs.cloud.google.com/storage/docs/use-soft-delete>

> `gcloud storage buckets describe gs://BUCKET_NAME --format="default(soft_delete_policy)"`

<https://docs.cloud.google.com/storage/docs/using-object-versioning>

> `gcloud storage buckets describe gs://BUCKET_NAME --format="default(versioning_enabled)"`

<https://docs.cloud.google.com/sdk/gcloud/reference/storage/ls>

> `gcloud storage ls [PATH …] [--additional-headers=HEADER=VALUE] [--all-versions, -a]`
>
> Displays soft-deleted resources only.
>
> Include noncurrent object versions in the listing.
>
> For features like soft delete, the API may return an empty list. If present, continue querying.
>
> List all available metadata about items in rows.

The sentence about the copy of a noncurrent version and the one about a deleted project were read on 2026-12-27, all others on 2026-12-28.

### gcloud kms keys versions destroy

<https://docs.cloud.google.com/kms/docs/destroy-restore>

> The default scheduled for destruction duration is 30 days.
>
> However, after the configured scheduled for destruction duration, destruction isn't reversible. Any data encrypted with this key version can't be decrypted.
>
> which lets you restore a previously imported key by providing the same original key material.

The 30 days are only the default. The shortest duration is in another place:

<https://docs.cloud.google.com/kms/docs/key-states>

> The minimum duration is 24 hours for all keys, except for import-only keys which have a minimum duration of 0. The maximum duration is 120 days.
>
> The duration is only configurable during key creation.
>
> The key version can be restored into the disabled state within the scheduled destruction period.
>
> While a key version is in this state, it can't be used for cryptographic operations, and requests to use the key fail.

The page of the command names 24 hours for every key:

<https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/destroy>

> Schedules the given version for destruction in 24 hours.

While the key cannot be used, a service that needs it can lose data for good:

<https://docs.cloud.google.com/kms/docs/cmek>

> Some services can experience permanent data loss when the CMEK remains disabled or inaccessible for too long.

The undo has two steps:

<https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/restore>

> `gcloud kms keys versions restore VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]`
>
> This moves the version from Scheduled for destruction to Disabled.

<https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/enable>

> `gcloud kms keys versions enable VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]`
>
> Only a version which is Disabled can be Enabled.

What shows the key and the version:

<https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/describe>

> `gcloud kms keys describe (KEY : --keyring=KEYRING --location=LOCATION) [GCLOUD_WIDE_FLAG …]`

<https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys>

> Whether this key may contain imported versions only.
>
> If not specified at creation time, the default duration is 30 days.

<https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/describe>

> `gcloud kms keys versions describe VERSION [--attestation-file=ATTESTATION_FILE] [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]`

<https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys.cryptoKeyVersions>

> This version is scheduled for destruction, and will be destroyed soon.
>
> The time this CryptoKeyVersion's key material is scheduled for destruction. Only present if state is DESTROY_SCHEDULED.

All were read on 2026-12-28.

### gcloud secrets delete

<https://docs.cloud.google.com/sdk/gcloud/reference/secrets/delete>

> This action is irreversible.

<https://docs.cloud.google.com/secret-manager/docs/secret-backup-and-restore-overview>

> Deleting a secret is permanent: Secret Manager removes the secret, all of its versions, and its metadata, and you can't undo the deletion.
>
> With a backup, you can restore the secret, including the payloads of all versions that were enabled or disabled when you created the backup.
>
> Restoring a backup creates a new secret and doesn't change the source secret.
>
> By default, secret backups expire after 180 days.
>
> A restored secret doesn't keep the Identity and Access Management (IAM) policy, rotation schedule, expiration settings, or Pub/Sub notification topics of the source secret.
>
> Source replication policy and CMEK settings.

The last one is a row of a table, in the column of what is not preserved.

Such a backup has to be made before. The sentences about the new secret and the 180 days, and the row of the table, were read on 2026-12-28, the others after the first on 2026-12-27.

### gcloud sql instances delete

<https://docs.cloud.google.com/sql/docs/mysql/delete-instance>

> Because deletion permanently erases instance data and backups, you can take a final backup or export data to Cloud Storage beforehand to preserve your information.
>
> If you delete an instance accidentally without taking a final backup, then you can request to recover the instance by contacting Cloud Customer Care within 4 days from the time that the instance is deleted.
>
> If the instance can be recovered, then the instance configuration, including IP addresses used before the deletion, are restored.
>
> If you take a final backup as part of deleting an instance, then you can use this backup to recover the instance, either by creating an instance from the final backup or by restoring the final backup to an existing instance.
>
> the status of the final backup is FAILED
>
> If the instance-level final backup setting is enabled, then Cloud SQL takes a final backup by using the instance setting
>
> When you delete an instance, Cloud SQL deletes all resources for the instance, including on-demand backups and automated backups.
>
> The deleted instance name can be reused immediately to create a new instance.

Another page says that there is no way back without a final backup, so that request is only a chance:

<https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups>

> If you delete an instance without taking a final backup of the data, then no data recovery is possible.
>
> By default, Cloud SQL retains the final backup for 30 days.
>
> This can range from 1 day to 365 days for standard backups, or 1 day to 10 years for enhanced backups.
>
> You can then restore the instance from the backup as long as it's available.
>
> the selection you make when you delete your instance must match the final backup instance configuration you set when you enabled final backup for your instance.
>
> Restoring from a backup doesn't retain the IP address of the deleted instance.
>
> Retained backups are backups that are retained by Cloud SQL after an instance is deleted.
>
> Since replica instances are copies of primary instances, backups are maintained with the primary instance.
>
> Final backups aren't supported for replica instances.

The option of the command:

<https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete>

> Enables the final backup to be taken at the time of instance deletion.
>
> The valid range is between 1 and 365. For instances managed by BackupDR, the valid range is between 1 day and 10 years (3653 days). Default value is 30 days.

A backup can go early:

<https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/manage-backups-deleted-instance>

> You can delete a final or retained on-demand and automated backup for a deleted instance at any time.
>
> Once you manually delete a retained or final backup, it can't be recovered.
>
> To shorten the retention period of a final backup (set an expiration time that's earlier than the current one), you need the
>
> Update a backup's description or extend a final backup's retention

It also goes with its key:

<https://docs.cloud.google.com/sql/docs/mysql/cmek>

> If you destroy it, you also destroy the backups created from the instance, because the key is used to decrypt the backup.

Enhanced backups are in another place, and no page says that the list of backups below has them:

<https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backup-options>

> any backups created when the plan is active on your Cloud SQL instance are stored in the backup vault in the backups project.
>
> If you delete your instance, then all of your instance's backups that were created when your instance was live are retained automatically and follow the same retention settings set by the backup plan when the instance was live.

<https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/restoring>

> If your instance is using enhanced backups, see List all backups in a backup vault.

<https://docs.cloud.google.com/sdk/gcloud/reference/backup-dr/backups/list>

> `gcloud backup-dr backups list - list Backups`

The undo, and what it does not bring back:

<https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/restore>

> The restore operation overwrites all data on the target instance.
>
> The flags from the source instance aren't restored.
>
> the target instance's backup configurations are set to default values

<https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore>

> `gcloud sql backups restore ID --restore-instance=RESTORE_INSTANCE`
>
> The ID of the backup run to restore from or the backup NAME for restore to existing/new instance.
>
> When backup Name is used to restore it lets you restore to an existing instance or a new instance.
>
> To restore using a backupDR backup, use the backupDR ID.

What shows the settings and the backups:

<https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/describe>

> `gcloud sql instances describe INSTANCE [GCLOUD_WIDE_FLAG …]`
>
> Displays configuration and metadata about a Cloud SQL instance.

<https://docs.cloud.google.com/sql/docs/mysql/admin-api/rest/v1/instances>

> The final backup configuration for the instance.
>
> The number of days to retain the final backup after the instance deletion.
>
> When this parameter is set to true, Cloud SQL retains backups of the instance even after the instance is deleted.

<https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/list>

> `gcloud sql backups list [--instance=INSTANCE, -i INSTANCE]`
>
> Lists all backups associated with the project or a given Cloud SQL instance

All but the first were read on 2026-12-28.

### bq rm

<https://docs.cloud.google.com/bigquery/docs/time-travel>

> You can access changed or deleted data from any point within the time travel window, which covers the past seven days by default.
>
> A deleted table or dataset uses the time travel window duration that was in effect at the time of deletion.
>
> If a table has, or has had, row-level access policies, only a principal that is granted the bigquery.rowAccessPolicies.overrideTimeTravelRestrictions permission can access historical data for the table.
>
> Data is recoverable at the table level from the point in time represented by the timestamp of when that data was deleted.
>
> To recover a table from fail-safe storage, contact Cloud Customer Care to request fail-safe recovery access for your dataset
>
> Because time travel and fail-safe aren't supported in BigQuery Omni regions, you are billed only for active and long-term physical storage.

The seven days are only the default. The setting is in the dataset:

<https://docs.cloud.google.com/bigquery/docs/reference/rest/v2/datasets>

> The value can be from 48 to 168 hours (2 to 7 days). The default value is 168 hours if this is not set.
>
> The type of the dataset, one of: DEFAULT - only accessible by owner and authorized accounts, PUBLIC - accessible by everyone, LINKED - linked dataset, EXTERNAL - dataset with definition in external metadata catalog

A table:

<https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables>

> You can restore a deleted table within the time travel window specified for the dataset
>
> The time travel window can have a duration between two and seven days.
>
> After the time travel window has passed, BigQuery provides a fail-safe period where the deleted data is automatically retained for an additional seven days.
>
> Once the fail-safe period has passed, it isn't possible to restore a table using any method, including opening a support ticket.
>
> You can't restore a deleted external table directly.
>
> If you delete a materialized view, you must recreate it.
>
> When you restore a table from historical data, tags from the source table aren't copied to the destination table. Table partitioning information also isn't copied to the destination table.
>
> where TIME is the number of milliseconds since the Unix epoch.
>
> If you delete a table and then create a new table with the same name, you can restore data from the original deleted table
>
> If you are restoring a table from a deleted dataset, you must recreate the dataset in the same region where it was originally stored.

<https://docs.cloud.google.com/bigquery/docs/write-api-rest>

> Some recently streamed rows might not be available for table copy typically for a few minutes. In rare cases, this can take up to 90 minutes.

<https://docs.cloud.google.com/bigquery/docs/customer-managed-encryption>

> If you want to change a table from Cloud KMS protection to default encryption, copy the file to itself by running bq cp without using the --destination_kms_key flag.

<https://docs.cloud.google.com/bigquery/docs/managing-tables>

> Deleting a table also deletes any permissions associated with this table.
>
> If you set the expiration when the table is created, the dataset's default table expiration is ignored.

<https://docs.cloud.google.com/bigquery/docs/managing-views>

> Deleting a view cannot be undone.

An Iceberg table looks like a normal one at first, but the undo is a copy, which it does not support:

<https://docs.cloud.google.com/bigquery/docs/biglake-iceberg-tables-in-bigquery>

> Iceberg managed tables don't support table copies or CREATE TABLE COPY statements.

<https://docs.cloud.google.com/bigquery/docs/reference/rest/v2/tables>

> Specifies the configuration of a BigQuery table for Apache Iceberg.
>
> VIEW: A virtual table defined by a SQL query.

A dataset:

<https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets>

> You can only restore datasets that are within your time travel window.
>
> Only the most recent dataset for a given dataset ID can be restored.
>
> If you delete a dataset and then create a new dataset with the same ID, you lose the ability to undelete the original dataset.
>
> However, you still might be able to recover specific tables from the deleted dataset
>
> Business tags aren't restored when you perform this action. You must manually refresh materialized views and reauthorize authorized views, authorized datasets, and authorized routines.
>
> References to a deleted dataset in linked datasets aren't restored when you perform this action.
>
> Subscribers must subscribe again to manually restore the links.
>
> A BigQuery CDC-enabled table doesn't resume background apply jobs when restored as part of an undeleted dataset.
>
> Once a dataset is undeleted it cannot be deleted within the next seven days.

A linked dataset does not come back, but can be made again:

<https://docs.cloud.google.com/bigquery/docs/analytics-hub-view-subscribe-listings>

> You can't retrieve a linked dataset after you delete it. However, you can recreate the deleted linked dataset at any time by subscribing to the listing again.

<https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/data-definition-language>

> `UNDROP SCHEMA [IF NOT EXISTS] [project_name.]dataset_name`
>
> Pre-GA features are available "as is" and might have limited support.

<https://docs.cloud.google.com/bigquery/docs/listing-datasets>

> The output displays the dataset's information such as access control, labels, and location.

The commands and options of `bq`:

<https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference>

> To delete a table or view, set to true.
>
> To delete a dataset and any tables, table data, or models in it, set to true.
>
> `bq cp [FLAGS] SOURCE_TABLE DESTINATION_TABLE`
>
> To disallow overwriting the destination table, if it exists, set to true.
>
> `bq show [FLAGS] [RESOURCE]`

All but the first were read on 2026-12-28.

## Azure

### az keyvault delete, az keyvault secret delete

<https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>

> Once a secret, key, certificate, or key vault is deleted, it remains recoverable for a configurable period of 7 to 90 calendar days.
>
> If no configuration is specified, the default recovery period is set to 90 days to provide users with sufficient time to notice an accidental secret deletion and respond.
>
> When creating a new key vault, soft-delete is on by default. Once soft-delete is enabled on a key vault, it can't be disabled.
>
> If a key vault does not have soft-delete protection enabled, deleting a key deletes it permanently.
>
> Unless a key vault or key vault object is recovered, at the end of the retention interval the service performs a purge of the soft-deleted key vault or key vault object and its content.

A purge ends it early, on the same page:

> Purge protection is an optional Key Vault behavior and is not enabled by default.
>
> When purge protection is on, a vault or an object in the deleted state can't be purged until the retention period passes.
>
> In general, only the subscription owner or a user with the "Key Vault Purge Operator" Azure RBAC role can purge a key vault.
>
> The POST operation triggers the immediate and irrecoverable deletion of that vault.
>
> Second, a user must purge the object in the soft-deleted state.

What does not come back, and who can bring back the rest, on the same page:

> When a Key Vault is soft-deleted, services that are integrated with the Key Vault are deleted.
>
> Recovering a soft-deleted Key Vault does not restore these services.
>
> For example: Azure RBAC roles assignments and Event Grid subscriptions.
>
> They must be recreated.
>
> When a key vault object, such as a key, is deleted, the service places the object in a deleted state, making it inaccessible to any retrieval operations.
>
> Only a specifically privileged user can restore a key vault or key vault object by issuing a recover command on the corresponding proxy resource.
>
> Only users with special permissions can list deleted vaults.

<https://learn.microsoft.com/en-us/azure/key-vault/general/key-vault-recovery>

> When soft-delete is enabled on your key vault (which is now the default), this command moves the secret to a soft-deleted state rather than permanently deleting it.

The undo and the checks:

<https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>

> `az keyvault recover [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name] [--no-wait] [--resource-group]`
>
> `az keyvault show [--hsm-name] [--name] [--resource-group]`
>
> `az keyvault show-deleted [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name]`
>
> Show details of a deleted Vault or HSM.

<https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>

> `az keyvault secret recover [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]`
>
> `az keyvault secret show-deleted [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]`
>
> The Get Deleted Secret operation returns the specified deleted secret along with its attributes.
>
> Delete all versions of a secret.
>
> Recovers the deleted secret to the latest version.

The last one does not say whether older versions come back too.

<https://learn.microsoft.com/en-us/rest/api/keyvault/keyvault/vaults/get?view=rest-keyvault-keyvault-2024-11-01>

> Property to specify whether the 'soft delete' functionality is enabled for this key vault.
>
> `softDelete data retention days. It accepts >=7 and <=90.`
>
> Setting this property to true activates protection against purge for this vault and its content - only the Key Vault service may initiate a hard, irrecoverable deletion.

<https://learn.microsoft.com/en-us/rest/api/keyvault/keyvault/vaults/get-deleted?view=rest-keyvault-keyvault-2024-11-01>

> The scheduled purged date.

<https://learn.microsoft.com/en-us/rest/api/keyvault/secrets/get-deleted-secret/get-deleted-secret?view=rest-keyvault-secrets-2025-07-01>

> The time when the secret is scheduled to be purged, in UTC
>
> This level guarantees the recoverability of the deleted entity during the retention interval, unless a Purge operation is requested, or the subscription is cancelled.

All but the first were read on 2026-12-27 or 2026-12-28. The rules have the date of each.

### az group delete

<https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>

> Resource group deletion is irreversible.
>
> No, you can't recover a deleted resource group.
>
> However, you might be able to restore some recently deleted resources.
>
> When you delete a resource group, Resource Manager determines the order to delete resources.
>
> All the child (nested) resources are deleted.
>
> Request that the support engineer check if the resources can be restored.
>
> Recovery of deleted resources isn't possible under all circumstances.

The sentences about nested resources and the support engineer were read on 2026-12-28, the others after the first on 2026-12-27.

What can go in addition, on 2026-12-28:

<https://learn.microsoft.com/en-us/azure/aks/faq>

> When you delete your cluster, the node resource group and all its resources are also deleted.

What can perhaps come back, on 2026-12-28:

<https://learn.microsoft.com/en-us/azure/storage/common/storage-account-recover>

> The storage account was deleted within the past 14 days.
>
> If the resource group was deleted, you must recreate it.
>
> Recovery of a deleted storage account is not guaranteed.

The value `Microsoft.Databricks/workspaces` of `--force-deletion-types` also deletes data that is kept otherwise, so no rule takes it:

<https://learn.microsoft.com/en-us/azure/databricks/admin/workspace/delete-workspace>

> This permanently removes all data in the workspace catalog, including managed tables and volumes.

### az ad app delete

<https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>

> After you delete an app registration, the app remains in a suspended state for 30 days.
>
> During that 30-day window, the app registration can be restored, along with all its properties.
>
> After that 30-day window passes, app registrations can't be restored, and the permanent deletion process may be automatically started.
>
> It isn't available for applications from a personal Microsoft account, which can't be restored.
>
> You can manually permanently delete an application from your organization.
>
> Neither you nor Microsoft customer support can restore a permanently deleted application or an application deleted more than 30 days ago.
>
> Only applications deleted less than 30 days ago can be restored.
>
> You must have one of the following roles to restore applications.
>
> Browse to Entra ID > App registrations, and then select the Deleted applications tab.
>
> Select Restore app registration.

<https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest>

> Identifier uri, application id, or object id.

The pages do not agree on whether the service principal comes back with the app:

<https://learn.microsoft.com/en-us/entra/identity-platform/howto-remove-app>

> Deleting an application will also delete its service principal object in the application's home directory.

<https://learn.microsoft.com/en-us/entra/identity-platform/app-objects-and-service-principals>

> However, restoring that application object through the app registrations UI won't restore its corresponding service principal.

<https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0>

> A recently deleted item remains available for up to 30 days. After 30 days, the item is permanently deleted.
>
> You must call this API to explicitly restore the deleted service principal.
>
> Hybrid Identity Administrator, Cloud Application Administrator, Application Administrator

<https://learn.microsoft.com/en-us/entra/identity/enterprise-apps/delete-recover-faq>

> If the application registration and its corresponding service principal got deleted, the service principal is also restored.
>
> Deleted service principals can't be viewed through the Microsoft Entra admin center.
>
> When you restore a service principal, you have to configure the policies again.
>
> App proxy configurations can't be recovered through the portal UI.
>
> Use the API to recover app proxy settings. Expect a delay of up to 24 hours as the app proxy data gets synced back.

<https://learn.microsoft.com/en-us/entra/identity/enterprise-apps/restore-application>

> its previous policies such as Conditional Access policies, which aren't restored

The secrets of the app, and a kind of app that the admin center cannot restore:

<https://learn.microsoft.com/en-us/entra/backup/recover-applications>

> Anytime an application, service principal, or user is recovered from soft-delete, the secret is recovered to the state it was in when the delete action occurred.

<https://learn.microsoft.com/en-us/graph/api/application-delete?view=graph-rest-1.0>

> This API can also delete an agentIdentityBlueprint object by its ID.

<https://learn.microsoft.com/en-us/entra/agent-id/howto-delete-agent-identity>

> Restoring agent identity objects isn't supported in the Microsoft Entra admin center.

What shows a deleted app, and what the list means:

<https://learn.microsoft.com/en-us/cli/azure/reference-index?view=azure-cli-latest>

> `az rest --uri --url [--acquire-policy-token] [--body] [--change-reference] [--headers] [--method {delete, get, head, options, patch, post, put}]`

<https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-list?view=graph-rest-1.0>

> Retrieve a list of recently deleted directory objects
>
> This API returns 100 objects by default and supports returning up to 999 objects per page using $top.

<https://learn.microsoft.com/en-us/graph/paging>

> When there's at least one more page of data available, Microsoft Graph returns an @odata.nextLink property in the response that contains a URL to the next page of results.

<https://learn.microsoft.com/en-us/entra/architecture/recover-from-deletions>

> they enter a suspended state in which they aren't available for use by other services.
>
> Application objects are not hard deleted automatically even after 30 days when

The last sentence goes on with the apps that people from other organizations can use. Such an app can stay in the list when it can no longer be restored.

All but the first were read on 2026-12-28.

## Kubernetes, Helm, Terraform

### kubectl delete namespace

<https://kubernetes.io/docs/tasks/administer-cluster/namespaces/>

> This deletes everything under the namespace!

What happens to the volumes of its claims is in the entry for `kubectl delete pvc`.

### The names of the kinds for kubectl delete

<https://kubernetes.io/docs/reference/kubectl/>

> Resource types are case-insensitive and you can specify the singular, plural, or abbreviated forms.
>
> namespaces ns v1 false Namespace
>
> persistentvolumeclaims pvc v1 true PersistentVolumeClaim

The last two are rows of a table. Read on 2026-12-27.

### kubectl delete pvc

<https://kubernetes.io/docs/concepts/storage/persistent-volumes/>

> Volumes that were dynamically provisioned inherit the reclaim policy of their StorageClass, which defaults to Delete.
>
> For volume plugins that support the Delete reclaim policy, deletion removes both the PersistentVolume object from Kubernetes, as well as the associated storage asset in the external infrastructure.
>
> But it is not yet available for another claim because the previous claimant's data remains on the volume.
>
> If you want to reuse the same storage asset, create a new PersistentVolume with the same storage asset definition.
>
> However, if you want a PVC to bind to a specific PV, you need to pre-bind them.
>
> By specifying a PersistentVolume in a PersistentVolumeClaim, you declare a binding between that specific PV and PVC.
>
> Specify the relevant PersistentVolumeClaim in the claimRef field of the PV so that other PVCs can not bind to it.
>
> Manually clean up the data on the associated storage asset accordingly. Manually delete the associated storage asset.

The last one is two steps of a list. They stand right before the sentence about reusing the storage asset, and they would delete the data.

<https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>

> For dynamically provisioned PersistentVolumes, the default reclaim policy is "Delete".
>
> This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.
>
> With the "Retain" policy, if a user deletes a PersistentVolumeClaim, the corresponding PersistentVolume will not be deleted.
>
> Instead, it is moved to the Released phase, where all of its data can be manually recovered.
>
> List the PersistentVolumes in your cluster: kubectl get pv
>
> In the preceding output, you can see that the volume bound to claim default/claim3 has reclaim policy Retain.

The three about binding and the two steps were read on 2026-12-28, the others after the first on 2026-12-27.

### helm uninstall

<https://helm.sh/docs/helm/helm_uninstall/>

> It removes all of the resources associated with the last release of the chart as well as the release history, freeing it up for future use.
>
> remove all associated resources and mark the release as deleted, but retain the release history

<https://helm.sh/docs/intro/using_helm/>

> Note that because releases are now deleted by default, it is no longer possible to rollback an uninstalled resource.

With `--keep-history`, the way back is there:

<https://helm.sh/docs/intro/quickstart/>

> If the flag --keep-history is provided, release history will be kept.
>
> Because Helm tracks your releases even after you've uninstalled them, you can audit a cluster's history, and even undelete a release (with helm rollback).

<https://helm.sh/docs/helm/helm_rollback/>

> `helm rollback <RELEASE> [REVISION] [flags]`
>
> This command rolls back a release to a previous revision.
>
> If this argument is omitted or set to 0, it will roll back to the previous release.
>
> To see revision numbers, run 'helm history RELEASE'.

<https://helm.sh/docs/helm/helm_history/>

> `helm history RELEASE_NAME [flags]`

A new install with `--replace` goes on in the same history:

<https://helm.sh/docs/helm/helm_install/>

> reuse the given name, only if that name is a deleted release which remains in the history. This is unsafe in production

What the chart did not bring, such as custom objects, does not come back:

<https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/>

> When you delete a CustomResourceDefinition, the server will uninstall the RESTful API endpoint and delete all custom objects stored in it.

The last two and the sentence "This command rolls back a release to a previous revision." were read on 2026-12-28, the others after the first on 2026-12-27.

### terraform destroy

<https://developer.hashicorp.com/terraform/cli/commands/destroy>

> The terraform destroy command deprovisions all objects managed by a Terraform configuration.
>
> You can use the -target option to destroy a particular resource and its dependencies.

In a trial with terraform 1.17.3 on 2026-12-28, `-target` also destroyed the objects that depend on the chosen one, and left those that the chosen one depends on.

The prompt of the command, as a tutorial shows it:

<https://developer.hashicorp.com/terraform/tutorials/state/resource-targeting>

> Terraform will destroy all your managed infrastructure, as shown above. There is no undo.

The last two were read on 2026-12-28.

### terraform state rm

<https://developer.hashicorp.com/terraform/cli/commands/state>

> All terraform state subcommands that modify the state write backup files.
>
> Otherwise, backups are still written to disk and the CLI usage is the same as if it were local state.

The second one is about remote state, and no rule quotes it. In a trial with terraform 1.17.3 and an `http` backend on 2026-12-28, `terraform state rm` wrote no backup file. A copy that `terraform state pull` had saved before could be pushed back with `-force`.

<https://developer.hashicorp.com/terraform/cli/commands/state/rm>

> This means that although the objects will still continue to exist in the remote system, a subsequent terraform plan will include an action to create a new object for each of the "forgotten" instances.

<https://developer.hashicorp.com/terraform/cli/state/recover>

> Write state data: Run the terraform state push command to write state files to the configured backend.

The command itself raises the number "serial" of the state, so the undo needs `-force`:

<https://developer.hashicorp.com/terraform/cli/commands/state/push>

> `Usage: terraform state push [options] PATH`
>
> `-force - Disable the safety checks for differing lineage and higher remote serial.`
>
> A differing lineage suggests that the states are completely different and you may lose data.
>
> A higher serial suggests that data is in the destination state that isn't accounted for in the local state being pushed.
>
> Both of these safety checks can be disabled with the -force flag. This is not recommended.
>
> If you disable the safety checks and are pushing state, the destination state will be overwritten.

<https://developer.hashicorp.com/terraform/cli/commands/state/pull>

> `Usage: terraform state pull [options]`
>
> The terraform state pull downloads and outputs state information from a remote state or local state.

<https://developer.hashicorp.com/terraform/cli/commands/import>

> Import will find the existing resource from ID and import it into your Terraform state at the given ADDRESS.

The sentences about a differing lineage and about what is not recommended were read on 2026-12-28, the others after the first on 2026-12-27.

## git, GitHub, npm, Docker, files

### git reset --hard

<https://git-scm.com/docs/git-gc>

> git reflog expire removes reflog entries older than this time and are not reachable from the current tip; defaults to 30 days.
>
> git reflog expire removes reflog entries older than this time; defaults to 90 days.
>
> `the setting applies only to the refs that match the <pattern>.`

The first two count from the age of the entry, not from the reset. The first is the setting `gc.reflogExpireUnreachable`, the second is `gc.reflogExpire`. The third is about settings such as `gc.<pattern>.reflogExpire`.

<https://git-scm.com/docs/git-reset>

> Running git reset --hard ORIG_HEAD will let you go back to where you were, but it will discard your local changes, which you do not want.
>
> `Overwrite all files and directories with the version from <commit>, and may overwrite untracked files.`
>
> using --recurse-submodules will also recursively reset the working tree of all active submodules according to the commit recorded in the superproject
>
> Before the operation, ORIG_HEAD is set to the tip of the current branch.

<https://git-scm.com/docs/git-config>

> A boolean indicating if commands should enable the --recurse-submodules option by default.

<https://git-scm.com/book/en/v2/Git-Tools-Reset-Demystified>

> In this particular case, we still have the v3 version of our file in a commit in our Git DB, and we could get it back by looking at our reflog, but if we had not committed it, Git still would have overwritten the file and it would be unrecoverable.

<https://git-scm.com/book/en/v2/Git-Internals-Maintenance-and-Data-Recovery>

> It looks like the bottom commit is the one you lost, so you can recover it by creating a new branch at that commit.

The two quotes about submodules, the one about 90 days, the one about patterns and the one about ORIG_HEAD were read on 2026-12-28, the others after the first on 2026-12-27.

### git branch -D

The 30 days above do not hold here: the reflog of the branch goes away with the branch. How long the commits stay depends on when git cleans up.

<https://git-scm.com/docs/git-gc>

> Prune loose objects older than date (default is 2 weeks ago, overridable by the config variable gc.pruneExpire).
>
> When common porcelain operations that create objects are run, they will check whether the repository has grown substantially since the last maintenance, and if so run git gc automatically.

<https://git-scm.com/book/en/v2/Git-Basics-Undoing-Things>

> Even commits that were on branches that were deleted or commits that were overwritten with an --amend commit can be recovered (see Data Recovery for data recovery).

<https://git-scm.com/book/en/v2/Git-Internals-Maintenance-and-Data-Recovery>

> For example, you can start a branch named recover-branch at that commit (ab1afef):

Read on 2026-12-27.

<https://git-scm.com/docs/git-branch>

> If the branch currently has a reflog then the reflog will also be deleted.

This one was read on 2026-12-28.

### The undo and the checks for git reset --hard and git branch -D

<https://git-scm.com/docs/git-reflog>

> `git reflog [show] [<log-options>] [<ref>]`
>
> The "show" subcommand (which is also the default, in the absence of any subcommands) shows the log of the reference provided in the command-line (or HEAD, by default).

<https://git-scm.com/docs/git-branch>

> `[--recurse-submodules] <branch-name> [<start-point>]`

<https://git-scm.com/docs/git-status>

> `git status [<options>]`
>
> Displays paths that have differences between the index file and the current HEAD commit, paths that have differences between the working tree and the index file, and paths in the working tree that are not tracked by Git (and are not ignored by gitignore[5]).
>
> Also show individual files in untracked directories.
>
> The default can be changed using the status.showUntrackedFiles configuration variable documented in git-config[1].
>
> none will consider the submodule modified when it either contains untracked or modified files or its HEAD differs from the commit recorded in the superproject and can be used to override any settings of the ignore option in git-config[1] or gitmodules[5].

The last three are about `--untracked-files=all` and `--ignore-submodules=none`, and were read on 2026-12-28.

<https://git-scm.com/docs/git-update-index>

> it makes Git to omit any checking and assume it has not changed.

This is about the mark "assume unchanged", which hides a change from `git status`. Read on 2026-12-28.

<https://git-scm.com/docs/git-config>

> `Replaced by git config get [--value=<pattern>] <name>.`
>
> Emits the value of the specified key.

<https://git-scm.com/docs/git-show>

> `git show [<options>]`
>
> For commits it shows the log message and textual diff.

Read on 2026-12-27.

### git stash drop, git stash clear

<https://git-scm.com/docs/git-stash>

> If you mistakenly drop or clear stash entries, they cannot be recovered through the normal safety mechanisms.
>
> However, you can try the following incantation to get a list of stash entries that are still in your repository, but not reachable any more:
>
> `Unlike pop, <stash> may be any commit that looks like a commit created by stash push or stash create.`
>
> Remove a single stash entry from the list of stash entries.
>
> Remove all the stash entries.
>
> Note that those entries will then be subject to pruning, and may be impossible to recover (see EXAMPLES below for a possible strategy).

<https://git-scm.com/docs/git-fsck>

> `git fsck [--tags] [--root] [--unreachable]`
>
> Print out objects that exist but that aren’t reachable from any of the reference nodes.

All after the first were read on 2026-12-27.

### git clean

<https://git-scm.com/docs/git-clean>

> Cleans the working tree by recursively removing files that are not under version control, starting from the current directory.
>
> Normally, only files unknown to Git are removed, but if the -x option is specified, ignored files are also removed.

<https://git-scm.com/book/en/v2/Git-Tools-Stashing-and-Cleaning>

> If you change your mind, there is often no retrieving the content of those files.

The last two were read on 2026-12-27.

### git push --force

<https://git-scm.com/docs/git-push>

> blindly pushing with --force will lose their work.
>
> `The simplest way to push is git push <remote> <branch>.`
>
> `The format for a refspec is [+]<src>[:<dst>], for example main, main:other, or HEAD^:refs/heads/main.`
>
> This can leave unreferenced commits dangling in the origin repository.
>
> As such, these commits would be removed by a git gc command on the origin repository.
>
> the summary shows the old and new values of the ref in a form suitable for using as an argument to git log
>
> Suppress all output, including the listing of updated refs, unless an error occurs.
>
> Note that --force applies to all the refs that are pushed
>
> `<src> without a :<dst> means to update the same ref as the <src>, unless the remote.<repository>.push configuration specifies a different <dst>.`
>
> `deleted refs will be removed from the remote end. This is the default if the configuration option remote.<remote>.mirror is set.`
>
> Pushing to a remote affects all defined pushurls or all defined urls if no pushurls are defined. Fetch, however, will only fetch from the first defined url if multiple urls are defined.
>
> interacts very badly with anything that implicitly runs git fetch on the remote to be pushed to in the background

The last one is about `--force-with-lease` without a value.

> The only exceptions are that no amount of forcing will make a branch accept a non-commit object
>
> Deletions and creations are always allowed, except when forbidden by configuration or hooks.

Read on 2026-12-29.

<https://git-scm.com/docs/partial-clone>

> Missing objects can later be "demand fetched" if/when needed.

Read on 2026-12-29.

<https://git-scm.com/docs/git-config>

> By default, git-receive-pack will run "git maintenance run --auto" after receiving data from git-push and updating refs.
>
> If set to true, .git/shallow can be updated when new refs require new shallow roots. Otherwise those refs are rejected.

<https://git-scm.com/docs/git-reflog>

> record when the tips of branches and other references were updated in the local repository.

<https://git-scm.com/docs/git-ls-remote>

> `git ls-remote [--branches] [--tags] [--refs] [--upload-pack=<exec>]`
>
> Displays references available in a remote repository along with the associated object IDs.

<https://git-scm.com/docs/git-show>

> `git show [<options>]`
>
> For commits it shows the log message and textual diff.

<https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits>

> ask a collaborator who still has the commit in a local clone to push it to a new branch.
>
> If a force push overwrote branch history, you may be able to recover it on GitHub, including in a private repository.

Read on 2026-12-28.

### gh repo delete

<https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

> A deleted repository can be restored within 90 days, unless the repository was part of a fork network that is not currently empty.
>
> If your repository was part of a fork network, it cannot be restored unless every other repository in the network is deleted or has been detached from the network.
>
> A fork network consists of a parent repository, the repository's forks, and forks of the repository's forks.
>
> Under "Repositories", click Deleted repositories.
>
> Next to the repository you want to restore, click Restore.
>
> Organization owners can restore deleted repositories that were owned by the organization.
>
> It can take up to an hour after a repository is deleted before that repository is available for restoration.
>
> If you want to restore a repository that was part of a fork network that is not currently empty, you can contact us through the GitHub Support portal.
>
> You can only contact GitHub Support to restore a repository if you are on a paid GitHub plan.
>
> Restoring a repository will not restore team permissions.

<https://cli.github.com/manual/gh_repo_delete>

> Deleting a private repository that is not itself a fork also deletes its forks, including forks you may not be able to see.
>
> With no argument, deletes the current repository.

<https://cli.github.com/manual/gh_repo_view>

> `gh repo view [<repository>] [flags]`
>
> isEmpty, isFork, isInOrganization
>
> forkCount, fundingLinks

The two about GitHub Support were read on 2026-12-29, and all others after the first on 2026-12-27.

### gh repo archive

<https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories>

> You can also unarchive repositories that have been archived.
>
> To make changes in an archived repository, you must unarchive the repository first.

Read on 2026-12-27.

<https://docs.github.com/en/code-security/concepts/security-at-scale/security-overview>

> if you archive a repository today, any open alerts in that repository are automatically closed.

Read on 2026-12-29.

### gh repo unarchive (the undo)

<https://cli.github.com/manual/gh_repo_unarchive>

> With no argument, unarchives the current repository.

The usage line is `gh repo unarchive [<repository>] [flags]`. Read on 2026-12-27.

### npm unpublish

<https://docs.npmjs.com/policies/unpublish>

> Once package@version has been used, you can never use it again.
>
> Once you have unpublished a package, you will not be able to undo the unpublish.
>
> If you entirely unpublish all versions of a package, you may not publish any new versions of that package until 24 hours have passed.

<https://docs.npmjs.com/cli/v12/commands/npm-unpublish>

> Even if you unpublish a package version, that specific name and version combination can never be reused.

The last three were read on 2026-12-27.

### docker volume rm

<https://docs.docker.com/reference/cli/docker/volume/rm/>

> Remove one or more volumes.

### docker compose down -v

<https://docs.docker.com/reference/cli/docker/compose/down/>

> Remove named volumes declared in the "volumes" section of the Compose file and anonymous volumes attached to containers
>
> Stops containers and removes containers, networks, volumes, and images created by up.
>
> Networks and volumes defined as external are never removed.
>
> Containers for services defined in the Compose file.
>
> Remove images used by services. "local" remove only images that don't have a custom tag

The first was read on 2026-12-26, the next two on 2026-12-27 and the last two on 2026-12-28.

### railway volume delete

<https://docs.railway.com/volumes/reference>

> When a volume is deleted, it is queued for deletion and will be permanently deleted within 48 hours.
>
> You can restore the volume during this period using the restoration link sent via email.
>
> After 48 hours, deletion becomes permanent and the volume cannot be restored.

<https://docs.railway.com/integrations/api/manage-volumes>

> This will permanently delete the volume and all its data.
>
> Get details about a volume instance (volume in a specific environment)

<https://docs.railway.com/volumes/backups>

> Wiping a volume deletes all backups.

These two are on another site of Railway, which the quote check does not read, because it asks no more than 13 sites. They have to be looked at by hand:

<https://railway.com/features/volumes>

> Restore a deleted volume within 48 hours from the link emailed to workspace admins

<https://railway.com/changelog/2026-05-01-undoable-deletes>

> Volume deletions over the API now soft-delete for 48 hours.

No page says what happens to the data of the other environments. In the [source of Railway's program](https://github.com/railwayapp/cli/blob/master/src/gql/mutations/strings/VolumeDelete.graphql) the delete has only the ID of the volume and no environment, so the rule says to expect all of it to go.

The other names of the command:

<https://docs.railway.com/cli/volume>

> delete remove, rm Delete a volume
>
> Aliases railway volumes

All but the first were read on 2026-12-28.

### rm

<https://manpages.debian.org/bookworm/coreutils/rm.1.en.html>

> Note that if you use rm to remove a file, it might be possible to recover some of its contents, given sufficient expertise and/or time.
>
> rm removes each specified file.

The last one was read on 2026-12-27.

## Undo and check commands

Each command was found on the linked page on 2026-12-26, but those with `aws rbin`, the lists of snapshots and images in the Recycle Bin and all rows for `gcloud iam`, `gcloud storage`, `gcloud kms`, `gcloud sql`, `bq` and `az rest` on 2026-12-28. Those for `git reset --hard` and `git branch -D` were run with git 2.98.0 in a temporary repository on 2026-12-28, that for `git push --force` with a bare repository in a temporary folder as the remote on the same day, and that for `terraform state rm` with terraform 1.17.3 in a temporary folder on the same day, with local state and with an `http` backend. None of the others has been run against a real resource.

| After | Command | Page |
| --- | --- | --- |
| `aws kms schedule-key-deletion` | `aws kms enable-key` | [docs](https://docs.aws.amazon.com/cli/latest/reference/kms/enable-key.html) |
| `aws secretsmanager delete-secret` | `aws secretsmanager restore-secret` | [docs](https://docs.aws.amazon.com/cli/latest/reference/secretsmanager/restore-secret.html) |
| `aws s3 rm` | `aws s3api get-bucket-versioning` | [docs](https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html) |
| `aws s3 rm` | `aws s3api list-object-versions` | [docs](https://docs.aws.amazon.com/cli/latest/reference/s3api/list-object-versions.html) |
| `aws s3 rm` | `aws s3api delete-object --version-id` | [docs](https://docs.aws.amazon.com/cli/latest/reference/s3api/delete-object.html) |
| `aws dynamodb delete-table` | `aws dynamodb describe-continuous-backups` | [docs](https://docs.aws.amazon.com/cli/latest/reference/dynamodb/describe-continuous-backups.html) |
| `aws dynamodb delete-table` | `aws dynamodb list-backups --backup-type SYSTEM` | [docs](https://docs.aws.amazon.com/cli/latest/reference/dynamodb/list-backups.html) |
| `aws dynamodb delete-table` | `aws dynamodb restore-table-from-backup` | [docs](https://docs.aws.amazon.com/cli/latest/reference/dynamodb/restore-table-from-backup.html) |
| `aws rds delete-db-instance` | `aws rds describe-db-instance-automated-backups` | [docs](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instance-automated-backups.html) |
| `aws rds delete-db-instance` | `aws rds restore-db-instance-from-db-snapshot` | [docs](https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-from-db-snapshot.html) |
| `aws rds delete-db-instance` | `aws rds restore-db-instance-to-point-in-time` | [docs](https://docs.aws.amazon.com/cli/latest/reference/rds/restore-db-instance-to-point-in-time.html) |
| `aws ec2 delete-volume`, `delete-snapshot`, `deregister-image` | `aws rbin list-rules --resource-type` | [docs](https://docs.aws.amazon.com/cli/latest/reference/rbin/list-rules.html) |
| `aws ec2 delete-volume`, `delete-snapshot`, `deregister-image` | `aws rbin get-rule --identifier` | [docs](https://docs.aws.amazon.com/cli/latest/reference/rbin/get-rule.html) |
| `aws ec2 delete-snapshot`, `deregister-image` | `aws ec2 list-snapshots-in-recycle-bin` | [docs](https://docs.aws.amazon.com/cli/latest/reference/ec2/list-snapshots-in-recycle-bin.html) |
| `aws ec2 deregister-image` | `aws ec2 list-images-in-recycle-bin` | [docs](https://docs.aws.amazon.com/cli/latest/reference/ec2/list-images-in-recycle-bin.html) |
| `aws ec2 delete-volume` | `aws ec2 list-volumes-in-recycle-bin` | [docs](https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html) |
| `aws ec2 delete-volume` | `aws ec2 restore-volume-from-recycle-bin` | [docs](https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-volume-from-recycle-bin.html) |
| `aws ec2 delete-snapshot` | `aws ec2 restore-snapshot-from-recycle-bin` | [docs](https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-snapshot-from-recycle-bin.html) |
| `aws ec2 deregister-image` | `aws ec2 restore-image-from-recycle-bin` | [docs](https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-image-from-recycle-bin.html) |
| `gcloud projects delete` | `gcloud projects undelete` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/projects/undelete) |
| `gcloud iam service-accounts delete` | `gcloud iam service-accounts undelete` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/undelete) |
| `gcloud iam service-accounts delete` | `gcloud iam service-accounts describe` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe) |
| `gcloud storage rm` | `gcloud storage restore` | [docs](https://docs.cloud.google.com/storage/docs/use-soft-deleted-objects) |
| `gcloud storage rm` | `gcloud storage buckets describe` | [docs](https://docs.cloud.google.com/storage/docs/use-soft-delete) |
| `gcloud storage rm` | `gcloud storage ls` with `--soft-deleted` or `--all-versions` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/storage/ls) |
| `gcloud kms keys versions destroy` | `gcloud kms keys versions restore` | [docs](https://docs.cloud.google.com/kms/docs/destroy-restore) |
| `gcloud kms keys versions destroy` | `gcloud kms keys versions enable` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/enable) |
| `gcloud kms keys versions destroy` | `gcloud kms keys describe` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/describe) |
| `gcloud kms keys versions destroy` | `gcloud kms keys versions describe` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/describe) |
| `gcloud sql instances delete` | `gcloud sql backups restore --restore-instance` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore) |
| `gcloud sql instances delete` | `gcloud sql backups list` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/list) |
| `gcloud sql instances delete` | `gcloud sql instances describe` | [docs](https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/describe) |
| `bq rm` of a table | `bq cp --no_clobber dataset.table@<ms> dataset.restored` | [docs](https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables) |
| `bq rm` of a dataset | `UNDROP SCHEMA` in a query | [docs](https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets) |
| `bq rm` | `bq show --format=prettyjson` | [docs](https://docs.cloud.google.com/bigquery/docs/listing-datasets) |
| `az keyvault delete` | `az keyvault recover` | [docs](https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest) |
| `az keyvault secret delete` | `az keyvault secret recover` | [docs](https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest) |
| `az ad app delete` | `az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application` | [docs](https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-list?view=graph-rest-1.0) |
| `kubectl delete pvc` | `kubectl get pv (RECLAIM POLICY)` | [docs](https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/) |
| `helm uninstall --keep-history` | `helm rollback` | [docs](https://helm.sh/docs/helm/helm_uninstall/) |
| `git reset --hard` | `git reflog`, then `git branch rescue <commit>` | [docs](https://git-scm.com/docs/git-reflog) |
| `git branch -D` | `git branch <branch> <commit>` | [docs](https://git-scm.com/docs/git-branch) |
| `git push --force` | `git push <remote> <old-commit>:refs/heads/rescue` | [docs](https://git-scm.com/docs/git-push) |
| `git stash drop` | `git fsck --unreachable` | [docs](https://git-scm.com/docs/git-stash) |
| `gh repo delete` | Settings > Deleted repositories | [docs](https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository) |
| `terraform state rm` | `terraform state push -force <backup>` | [docs](https://developer.hashicorp.com/terraform/cli/commands/state/push) |
