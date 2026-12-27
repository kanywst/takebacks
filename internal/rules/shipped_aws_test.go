package rules

import "slices"

const (
	awsSite = "https://docs.aws.amazon.com/"

	secretAPI   = awsSite + "secretsmanager/latest/apireference/API_DeleteSecret.html"
	deleteTable = awsCLI + "dynamodb/delete-table.html"
	systemList  = awsCLI + "dynamodb/list-backups.html"
	tablePITR   = awsSite + "amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html"
	rdsPages    = awsSite + "AmazonRDS/latest/UserGuide/"
	retaining   = rdsPages + "USER_WorkingWithAutomatedBackups.Retaining.html"
	fromSnap    = "rds/restore-db-instance-from-db-snapshot.html"
	toTime      = "rds/restore-db-instance-to-point-in-time.html"
	backupList  = "rds/describe-db-instance-automated-backups.html"
	ec2Guide    = awsSite + "AWSEC2/latest/UserGuide/"
	cognitoAPI  = awsSite + "cognito-user-identity-pools/latest/APIReference/API_DeleteUserPool.html"
	reopening   = awsSite + "organizations/latest/userguide/orgs_manage_accounts_reopen.html"
	closing     = awsSite + "accounts/latest/reference/manage-acct-closing.html"
	closeRef    = awsCLI + "organizations/close-account.html"
	logsAPI     = awsSite + "AmazonCloudWatchLogs/latest/APIReference/"
	logsGuide   = awsSite + "AmazonCloudWatch/latest/logs/"
)

// These were looked up on 2026-12-28.
const (
	tableSettings   = "You must manually set up the following on the restored table: Auto scaling policies AWS Identity and Access Management (IAM) policies Amazon CloudWatch metrics and alarms Tags Stream settings Time to Live (TTL) settings Deletion protection settings Point in time recovery (PITR) settings"
	tableKey        = "Any existing on-demand backups remain encrypted with the customer managed key that was used when those backups were created. You will need that same key to restore those backups."
	tableReplica    = "When you restore the table, the backup restores to an independent table that is not part of the global table."
	tableBackupTime = "Time at which the backup was created."

	snapDefaults  = "When you restore a DB instance, the default virtual private cloud (VPC), DB subnet group, and VPC security group are associated with the restored instance, unless you choose different ones."
	snapParameter = "The default DB parameter group is associated with the restored instance, unless you choose a different one."
	snapKey       = "If you don't specify a KMS key, the restored DB instance uses the same encryption settings as the DB snapshot."
	snapKeyOn     = "The key must be enabled, and you must have permission to use it."
	timeKey       = "If you don't specify a KMS key, the restored DB instance uses the same encryption settings as the source DB instance."
	everyFive     = "RDS uploads transaction logs for DB instances to Amazon S3 every five minutes."
	notForAurora  = "This operation doesn't apply to Aurora MySQL and Aurora PostgreSQL."
	latestBefore  = "The latest time to which a database in this DB instance can be restored with point-in-time restore."
	latestAfter   = "The latest time you can restore an instance to."

	secretGoes   = "If you delete a DB instance that manages a secret in Secrets Manager, the secret and its associated metadata are also deleted."
	timeStops    = "Setting any database into one of these modes causes the latest restorable time to stop moving ahead for the whole instance."
	noMagnetic   = "When you restore a snapshot of a magnetic volume, you must choose a different storage type"
	needsTDE     = "if the source DB instance uses Oracle Transparent Data Encryption (TDE), the restored DB instance must use an option group that has the TDE option."
	needsIBM     = "With the BYOL model, your RDS for Db2 DB instances must be associated with a custom parameter group that contains your IBM Site ID and your IBM Customer ID."
	backupsOfAWS = "awsbackup - Return the DB snapshots managed by the Amazon Web Services Backup service."

	standardClass = "Tables restored from backups are always created using the DynamoDB Standard table class."
	tableStatus   = "Possible values: CREATING DELETED AVAILABLE"
	ownNamespace  = "We recommend creating buckets in your account regional namespace for assurance that only your account can ever own these bucket names."
	exitTime      = "The date and time when the volume is to be permanently deleted from the Recycle Bin."
	afterExit     = "You cannot restore these volumes but you can discover them if they have not yet been deleted."
	notRunning    = "Some resources and subscriptions are not restored to a running state automatically."
	purgeTakes    = "The message deletion process takes up to 60 seconds."
	purgeAfter    = "Messages sent to the queue after you call PurgeQueue might be deleted while the queue is being purged."

	elasticIP = "Any Elastic IP addresses associated with the instance are detached."
	publicIP  = "We release the public IP address when the instance is stopped, hibernated, or terminated."

	oldEvents = "Events older than 14 days or preceding the log group's retention period are rejected while processing remaining valid events."

	billingIssue = "If the management account isn't active or has a billing issue, you can't reopen the member account."
	policyBlocks = "Your organization can block reopening with a service control policy (SCP) that denies the account:ReopenAccount action."
	noEmail      = "Without email, you cannot recover the account, and without the account, you cannot reinstate the domain."
	noEmailToo   = "This also applies to member accounts whose root user email addresses use domains registered in this account."
)

var awsLater = []string{
	tableSettings, tableKey, tableReplica, tableBackupTime,
	snapDefaults, snapParameter, snapKey, snapKeyOn, timeKey, everyFive, notForAurora, latestBefore, latestAfter,
	"manual - Return all DB snapshots that have been taken by my Amazon Web Services account.",
	elasticIP, publicIP, oldEvents, billingIssue, policyBlocks, noEmail, noEmailToo,
	secretGoes, timeStops, noMagnetic, needsTDE, needsIBM, backupsOfAWS,
	standardClass, tableStatus, ownNamespace, exitTime, afterExit, notRunning, purgeTakes, purgeAfter,
}

var (
	replicated = [3]string{"backups in another Region", "If your automated backups have been replicated to another AWS Region, RDS keeps them even if you don't choose to retain automated backups.", rdsPages + "USER_DeleteInstance.html"}
	auroraKept = [3]string{"Aurora is different", "When you delete the DB instances, the cluster and its associated cluster volume remain even after you delete all the DB instances.", awsSite + "AmazonRDS/latest/AuroraUserGuide/USER_DeleteCluster.html"}

	rdsWithSnapshot = [][3]string{
		{"it can be undone from the final snapshot", "If you take a final snapshot, you can use it to restore your deleted DB instance.", rdsPages + "USER_DeleteInstance.html"},
		{"it can be undone from the final snapshot", "The final snapshot doesn't expire.", retaining},
		{"its settings", "The target database is created from the source database restore point with most of the source's original configuration, including the default security group and DB parameter group.", awsCLI + fromSnap},
		{"its settings", snapDefaults, rdsPages + "USER_RestoreFromSnapshot.html"},
		{"its settings", snapParameter, rdsPages + "USER_RestoreFromSnapshot.html"},
		{"its master password", secretGoes, rdsPages + "rds-secrets-manager.html"},
		{"what the undo needs more", noMagnetic, rdsPages + "USER_RestoreFromSnapshot.html"},
		{"what the undo needs more", needsTDE, rdsPages + "USER_RestoreFromSnapshot.html"},
		{"the key of the instance", snapKey, rdsPages + "USER_RestoreFromSnapshot.html"},
		{"the key of the instance", snapKeyOn, rdsPages + "USER_RestoreFromSnapshot.html"},
		{"its automated backups are lost", "The default is to remove automated backups immediately after the DB instance is deleted.", awsCLI + "rds/delete-db-instance.html"},
		{"its automated backups are lost", "You can't recover these backups.", rdsPages + "USER_DeleteInstance.html"},
		{"aws rds restore-db-instance-from-db-snapshot", "restore-db-instance-from-db-snapshot --db-instance-identifier <value> [--db-snapshot-identifier <value>]", awsCLI + fromSnap},
		{"aws rds describe-db-snapshots", "describe-db-snapshots [--db-instance-identifier <value>] [--db-snapshot-identifier <value>]", awsCLI + "rds/describe-db-snapshots.html"},
		{"the output of aws rds describe-db-snapshots", "available - The DB snapshot is complete.", awsCLI + "rds/describe-db-snapshots.html"},
	}
	rdsWithBackups = [][3]string{
		{"it can be undone if automated backups were on", "If you retain automated backups, RDS keeps them for the retention period that is in effect for the DB instance at the time when you delete it.", rdsPages + "USER_DeleteInstance.html"},
		{"it can be undone if automated backups were on", "Setting the backup retention period to 0 disables automated backups.", rdsPages + "USER_WorkingWithAutomatedBackups.BackupRetention.html"},
		{"the backups expire", "Retained automated backups are removed by the system after their last system snapshot expires.", retaining},
		{"the backups expire", "You can remove a retained automated backup in the same way that you can delete a DB instance.", retaining},
		{"its settings", "The target database is created with most of the original configuration, but in a system-selected Availability Zone, with the default security group, the default subnet group, and the default DB parameter group.", awsCLI + toTime},
		{"its last minutes", everyFive, rdsPages + "USER_PIT.html"},
		{"what the undo needs more", needsIBM, rdsPages + "USER_PIT.html"},
		{"what shows that there are backups", timeStops, rdsPages + "USER_PIT.html"},
		{"the key of the instance", timeKey, rdsPages + "USER_PIT.html"},
		{"what the backups do not say", "Retained automated backups don't contain information about parameters or option groups.", retaining},
		{"lost if automated backups were off", "If you don't take a final snapshot, then no final snapshot exists that you can restore later.", rdsPages + "USER_DeleteInstance.html"},
		{"Aurora is different", notForAurora, awsCLI + toTime},
		{"what shows that there are backups", latestBefore, awsCLI + "rds/describe-db-instances.html"},
		{"what shows that there are backups", "retained - Automated backups for deleted instances and after backup replication is stopped.", awsCLI + backupList},
		{"what shows that there are backups", latestAfter, awsCLI + backupList},
		{"aws rds restore-db-instance-to-point-in-time", "restore-db-instance-to-point-in-time [--source-db-instance-identifier <value>] --target-db-instance-identifier <value>", awsCLI + toTime},
		{"the undo", "The resource ID of the source DB instance from which to restore.", awsCLI + toTime},
		{"the undo", "Specifies whether the DB instance is restored from the latest backup time.", awsCLI + toTime},
		{"aws rds describe-db-instances", "describe-db-instances [--db-instance-identifier <value>]", awsCLI + "rds/describe-db-instances.html"},
		{"the output of aws rds describe-db-instances", "The number of days for which automatic DB snapshots are retained.", awsCLI + "rds/describe-db-instances.html"},
		{"aws rds describe-db-instance-automated-backups", "describe-db-instance-automated-backups [--dbi-resource-id <value>]", awsCLI + backupList},
		{"the output of aws rds describe-db-instance-automated-backups", "For example, use this operation to find details about automated backups for previously deleted instances.", awsCLI + backupList},
	}
	rdsWithNothing = [][3]string{
		{"only a chance", "If you need to restore an unintentionally deleted instance, contact AWS Support immediately.", rdsPages + "USER_DeleteInstance.html"},
		{"only a chance", "Recovery might be possible for a limited time after deletion, but it isn't guaranteed.", rdsPages + "USER_DeleteInstance.html"},
		{"what is lost", "Deleting a database instance removes all its data and can affect related resources.", rdsPages + "USER_DeleteInstance.html"},
		{"what is lost", "If you don't take a final snapshot, then no final snapshot exists that you can restore later.", rdsPages + "USER_DeleteInstance.html"},
		{"what is lost", "The default is to remove automated backups immediately after the DB instance is deleted.", awsCLI + "rds/delete-db-instance.html"},
		{"the output of aws rds describe-db-snapshots", backupsOfAWS, awsCLI + "rds/describe-db-snapshots.html"},
		{"earlier manual snapshots stay", "When you delete your DB instance, RDS doesn't delete manual DB snapshots.", rdsPages + "USER_DeleteInstance.html"},
		{"the output of aws rds describe-db-snapshots", "manual - Return all DB snapshots that have been taken by my Amazon Web Services account.", awsCLI + "rds/describe-db-snapshots.html"},
	}
)

// awsQuotes are those of the commands for AWS that came with the release.
var awsQuotes = map[string][][3]string{
	"aws secretsmanager delete-secret": {
		{"it can be undone", "At any time before recovery window ends, you can use RestoreSecret to remove the DeletionDate and cancel the deletion of the secret.", secretAPI},
		{"the period", "The number of days from 7 to 30 that Secrets Manager waits before permanently deleting the secret.", secretAPI},
		{"the period", "If you don't use either, then by default Secrets Manager uses a 30 day recovery window.", secretAPI},
		{"the period", "This value is the date and time of the delete request plus the number of days in RecoveryWindowInDays.", secretAPI},
		{"until it is restored", "When a secret is scheduled for deletion, you cannot retrieve the secret value.", secretAPI},
		{"what is lost when the time is over", "At the end of the recovery window, Secrets Manager deletes the secret permanently.", secretAPI},
		{"what is lost when the time is over", "Deletes a secret and all of its versions.", secretAPI},
		{"a replica", "When you delete a replica, it is deleted immediately.", secretAPI},
		{"it cannot be undone", "If you delete a secret with the ForceDeleteWithoutRecovery parameter, then you have no opportunity to recover the secret.", secretAPI},
		{"what is lost", "You lose the secret permanently.", secretAPI},
		{"what is lost", "Deletes a secret and all of its versions.", secretAPI},
		{"aws secretsmanager restore-secret", "restore-secret --secret-id <value>", awsCLI + "secretsmanager/restore-secret.html"},
		{"aws secretsmanager describe-secret", "describe-secret --secret-id <value>", awsCLI + "secretsmanager/describe-secret.html"},
		{"the output of aws secretsmanager describe-secret", "If it is not scheduled for deletion, this field is omitted.", awsCLI + "secretsmanager/describe-secret.html"},
	},
	"aws s3 rb": {
		{"it cannot be undone", "If a bucket is deleted, it can't be restored by AWS.", awsS3 + "userguide/delete-bucket.html"},
		{"what is lost", "Deletes an empty S3 bucket.", awsCLI + "s3/rb.html"},
		{"what is lost", "Deletes all objects in the bucket including the bucket itself.", awsCLI + "s3/rb.html"},
		{"the name of the bucket", "If you delete a bucket in the shared global namespace, be aware that another AWS account can use the same general purpose bucket name for a new bucket and can therefore potentially receive requests intended for the deleted bucket.", awsS3 + "userguide/delete-bucket.html"},
		{"the name of the bucket", ownNamespace, awsS3 + "userguide/delete-bucket.html"},
		{"a bucket with versioning", "If versioning is enabled, using the rb command with the --force parameter doesn't delete versioned objects, so the bucket deletion fails because the bucket isn't empty.", awsS3 + "userguide/delete-bucket.html"},
	},
	"aws dynamodb delete-table": {
		{"it can be undone if point-in-time recovery was on", "When you delete a table that has point-in-time recovery enabled, DynamoDB automatically creates a backup snapshot called a system backup and retains it for 35 days (at no additional cost).", tablePITR},
		{"the period", "This SYSTEM on-demand backup expires automatically 35 days after its creation.", systemList},
		{"the period", "The system backup will be created upon table deletion, and is a snapshot of the table right before the table is deleted.", tablePITR},
		{"the undo", "You can use the system backup to restore the deleted table to the state it was in before deletion.", tablePITR},
		{"what is always lost", tableSettings, awsSite + "amazondynamodb/latest/developerguide/CreateBackup.html"},
		{"what is always lost", standardClass, awsSite + "amazondynamodb/latest/developerguide/Restore.Tutorial.html"},
		{"what the check does not count", tableStatus, systemList},
		{"what is lost without the backup", "The DeleteTable operation deletes a table and all of its items.", deleteTable},
		{"what the check does not count", "ContinuousBackupsStatus is always ENABLED for a DynamoDB table and can't be disabled.", tablePITR},
		{"what the check does not count", tableBackupTime, systemList},
		{"the key of the table", tableKey, awsSite + "amazondynamodb/latest/developerguide/encryption.usagenotes.html"},
		{"a replica of a global table", tableReplica, awsSite + "amazondynamodb/latest/developerguide/Point-in-time-recovery.html"},
		{"aws dynamodb restore-table-from-backup", "restore-table-from-backup --target-table-name <value> --backup-arn <value>", awsCLI + "dynamodb/restore-table-from-backup.html"},
		{"aws dynamodb describe-continuous-backups", "describe-continuous-backups --table-name <value>", awsCLI + "dynamodb/describe-continuous-backups.html"},
		{"the output of aws dynamodb describe-continuous-backups", "If point in time recovery is enabled, PointInTimeRecoveryStatus will be set to ENABLED.", awsCLI + "dynamodb/describe-continuous-backups.html"},
		{"aws dynamodb list-backups", "list-backups [--table-name <value>]", systemList},
		{"the output of aws dynamodb list-backups", "SYSTEM - If you delete a table with point-in-time recovery enabled, a SYSTEM backup is automatically created and is retained for 35 days (at no additional cost).", systemList},
	},
	"aws rds delete-db-instance": slices.Concat(rdsWithSnapshot, rdsWithBackups, rdsWithNothing, [][3]string{replicated, auroraKept}),
	"aws ec2 terminate-instances": {
		{"it cannot be undone", "Terminating an instance is permanent and irreversible.", ec2Guide + "terminating-instances.html"},
		{"it cannot be undone", "After you terminate an instance, you can no longer connect to it, and it can't be recovered.", ec2Guide + "terminating-instances.html"},
		{"what is lost", "When an instance terminates, the data on any instance store volumes and the data stored in the instance RAM is erased.", ec2Guide + "how-ec2-instance-termination-works.html"},
		{"the volumes that go with it", "All attached Amazon EBS volumes that are configured to be deleted on termination are also permanently deleted and can't be recovered.", ec2Guide + "terminating-instances.html"},
		{"the volumes that go with it", "Volumes deleted due to instance termination or root volume replacement are protected by Recycle Bin.", awsSite + "ebs/latest/userguide/recycle-bin-factors.html"},
		{"the volumes that go with it", "Deleted resources are moved to the Recycle Bin only if they match an existing retention rule.", awsSite + "ebs/latest/userguide/recycle-bin-factors.html"},
		{"what the Recycle Bin still has", exitTime, awsCLI + "ec2/list-volumes-in-recycle-bin.html"},
		{"what the Recycle Bin still has", afterExit, awsSite + "ebs/latest/userguide/recycle-bin-factors.html"},
		{"the volumes that stay", "For Amazon EBS root volumes and data volumes, the outcome depends on the Delete on termination setting of each volume.", ec2Guide + "how-ec2-instance-termination-works.html"},
		{"its IP address", publicIP, ec2Guide + "using-instance-addressing.html"},
		{"its IP address", elasticIP, ec2Guide + "how-ec2-instance-termination-works.html"},
		{"data that was not written yet", "To bypass the graceful shutdown, use the skipOsShutdown parameter; however, this might risk data integrity.", awsCLI + "ec2/terminate-instances.html"},
		{"data that was not written yet", "If the graceful shutdown fails to complete within the timeout period, the instance shuts down forcibly without flushing the file system caches and metadata.", awsCLI + "ec2/terminate-instances.html"},
		{"aws ec2 list-volumes-in-recycle-bin", "list-volumes-in-recycle-bin [--volume-ids <value>]", awsCLI + "ec2/list-volumes-in-recycle-bin.html"},
		{"the output of aws ec2 list-volumes-in-recycle-bin", "Lists one or more volumes that are currently in the Recycle Bin.", awsCLI + "ec2/list-volumes-in-recycle-bin.html"},
	},
	"aws cognito-idp delete-user-pool": {
		{"AWS Support can bring it back", "In case of accidental deletion, contact Support within 14 days for restoration assistance.", cognitoAPI},
		{"the undo", "In case of accidental deletion, contact Support within 14 days for restoration assistance.", cognitoAPI},
		{"the period", "Amazon Cognito retains deleted user pools in an inactive state for 14 days, then begins a cleanup process that fully removes them from AWS systems.", cognitoAPI},
		{"until it is restored", "After you delete a user pool, users can no longer sign in to any associated applications.", cognitoAPI},
		{"what is lost when the time is over", "Amazon Cognito begins full deletion of all resources from deleted user pools after 14 days.", cognitoAPI},
	},
	"aws logs delete-log-group": {
		{"what the command does", "Deletes the specified log group and permanently deletes all the archived log events associated with the log group.", logsAPI + "API_DeleteLogGroup.html"},
		{"what is lost", "Deletes the specified log group and permanently deletes all the archived log events associated with the log group.", logsAPI + "API_DeleteLogGroup.html"},
		{"old log events", oldEvents, logsAPI + "API_PutLogEvents.html"},
	},
	"aws organizations close-account": {
		{"AWS Support can bring it back", "To reinstate a closed account, contact Amazon Web Services Support within the 90-day grace period while the account is in SUSPENDED status.", closeRef},
		{"AWS Support can bring it back", "If the management account closed the member account, you can't reopen it yourself.", reopening},
		{"the period", "You can reopen a closed member account during the 90-day post-closure period.", reopening},
		{"the undo", "In the case, ask AWS Support to reopen the member account.", reopening},
		{"what stops the undo", billingIssue, reopening},
		{"what stops the undo", policyBlocks, reopening},
		{"domains can go earlier", "After 30 days, Route 53 permanently deletes the domain.", closing},
		{"domains can go earlier", "After the domain has been suspended, and depending on the domain's registrar, we will either delete the domain within 30 days or release the domain to its registrar.", closing},
		{"the email address of the account", noEmail, closing},
		{"the email address of the account", noEmailToo, closing},
		{"what does not start by itself", notRunning, awsSite + "accounts/latest/reference/manage-acct-reopening.html"},
		{"what is lost when the time is over", "After 90 days, AWS permanently closes the account, and you can't reopen it.", reopening},
		{"what is lost when the time is over", "Resources remaining within the account after closing will be automatically deleted after 90 days.", closeRef},
		{"a linked account", "If the Amazon Web Services account you attempt to close is linked to an Amazon Web Services GovCloud (US) account, the CloseAccount request will close both accounts.", closeRef},
		{"aws organizations describe-account", "describe-account --account-id <value>", awsCLI + "organizations/describe-account.html"},
		{"the output of aws organizations describe-account", "Each state represents a specific phase in the account lifecycle.", awsCLI + "organizations/describe-account.html"},
	},
}
