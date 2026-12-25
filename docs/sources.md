# Sources

Quotes read on 2026-12-26, one block per command. They are raw material for the rules, not rules yet: undo commands and exact conditions still need to be checked.

## AWS

### aws kms schedule-key-deletion

<https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html>

> By default, AWS KMS applies a waiting period of 30 days, but you can specify a waiting period of 7-30 days.
>
> Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key.

### aws kms cancel-key-deletion (the undo)

<https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html>

> When this operation succeeds, the key state of the KMS key is Disabled.

### aws secretsmanager delete-secret

<https://docs.aws.amazon.com/secretsmanager/latest/apireference/API_DeleteSecret.html>

> The minimum recovery window is 7 days.
>
> The default recovery window is 30 days.

### aws s3 rm

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectVersions.html>

> When versioning is enabled, a simple DELETE cannot permanently delete an object.
>
> You cannot recover permanently removed objects.

### aws s3 rb

<https://docs.aws.amazon.com/AmazonS3/latest/userguide/delete-bucket.html>

> If a bucket is deleted, it can't be restored by AWS.

### aws dynamodb delete-table

<https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html>

> When you delete a table that has point-in-time recovery enabled, DynamoDB automatically creates a backup snapshot called a system backup and retains it for 35 days (at no additional cost).

### aws rds delete-db-instance

<https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_DeleteInstance.html>

> If you don't take a final snapshot, then no final snapshot exists that you can restore later.
>
> If you retain automated backups, RDS keeps them for the retention period that is in effect for the DB instance at the time when you delete it.

### aws ec2 terminate-instances

<https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/terminating-instances.html>

> Terminating an instance is permanent and irreversible.

### aws ec2 delete-volume, delete-snapshot, deregister-image

<https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin.html>

> You can restore a resource from the Recycle Bin at any time before its retention period expires.

### aws cognito-idp delete-user-pool

<https://docs.aws.amazon.com/cognito-user-identity-pools/latest/APIReference/API_DeleteUserPool.html>

> In case of accidental deletion, contact Support within 14 days for restoration assistance.

### aws organizations close-account

<https://docs.aws.amazon.com/accounts/latest/reference/manage-acct-closing.html>

> After you've closed it, you can reopen it within 90 days from the day you closed the account.

### aws logs delete-log-group

<https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_DeleteLogGroup.html>

> Deletes the specified log group and permanently deletes all the archived log events associated with the log group.

### aws sqs purge-queue

<https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html>

> When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue.

## Google Cloud

### gcloud projects delete

<https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>

> During this period, project owners can restore the project.

### gcloud iam service-accounts delete

<https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>

> After 30 days, IAM permanently removes the service account.

### gcloud storage rm

<https://docs.cloud.google.com/storage/docs/soft-delete>

> The default retention duration is 7 days and you can customize the retention duration between 3 days and 90 days.

### gcloud kms keys versions destroy

<https://docs.cloud.google.com/kms/docs/destroy-restore>

> The default scheduled for destruction duration is 30 days.

### gcloud secrets delete

<https://docs.cloud.google.com/sdk/gcloud/reference/secrets/delete>

> This action is irreversible.

### gcloud sql instances delete

<https://docs.cloud.google.com/sql/docs/mysql/delete-instance>

> Because deletion permanently erases instance data and backups, you can take a final backup or export data to Cloud Storage beforehand to preserve your information.

### bq rm

<https://docs.cloud.google.com/bigquery/docs/time-travel>

> You can access changed or deleted data from any point within the time travel window, which covers the past seven days by default.

## Azure

### az keyvault delete, az keyvault secret delete

<https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>

> Once a secret, key, certificate, or key vault is deleted, it remains recoverable for a configurable period of 7 to 90 calendar days.

### az group delete

<https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>

> Resource group deletion is irreversible.

### az ad app delete

<https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>

> After you delete an app registration, the app remains in a suspended state for 30 days.

## Kubernetes, Helm, Terraform

### kubectl delete namespace

<https://kubernetes.io/docs/tasks/administer-cluster/namespaces/>

> This deletes everything under the namespace!

### kubectl delete pvc

<https://kubernetes.io/docs/concepts/storage/persistent-volumes/>

> Volumes that were dynamically provisioned inherit the reclaim policy of their StorageClass, which defaults to Delete.

### helm uninstall

<https://helm.sh/docs/helm/helm_uninstall/>

> It removes all of the resources associated with the last release of the chart as well as the release history, freeing it up for future use.

### terraform destroy

<https://developer.hashicorp.com/terraform/cli/commands/destroy>

> The terraform destroy command deprovisions all objects managed by a Terraform configuration.

### terraform state rm

<https://developer.hashicorp.com/terraform/cli/commands/state>

> All terraform state subcommands that modify the state write backup files.

## git, GitHub, npm, Docker, files

### git reset --hard, git branch -D

<https://git-scm.com/docs/git-gc>

> git reflog expire removes reflog entries older than this time and are not reachable from the current tip; defaults to 30 days.

### git stash drop, git stash clear

<https://git-scm.com/docs/git-stash>

> If you mistakenly drop or clear stash entries, they cannot be recovered through the normal safety mechanisms.

### git clean

<https://git-scm.com/docs/git-clean>

> Cleans the working tree by recursively removing files that are not under version control, starting from the current directory.

### git push --force

<https://git-scm.com/docs/git-push>

> blindly pushing with --force will lose their work.

### gh repo delete

<https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

> A deleted repository can be restored within 90 days, unless the repository was part of a fork network that is not currently empty.

### npm unpublish

<https://docs.npmjs.com/policies/unpublish>

> Once package@version has been used, you can never use it again.

### docker volume rm

<https://docs.docker.com/reference/cli/docker/volume/rm/>

> Remove one or more volumes.

### docker compose down -v

<https://docs.docker.com/reference/cli/docker/compose/down/>

> Remove named volumes declared in the "volumes" section of the Compose file and anonymous volumes attached to containers

### railway volume delete

<https://docs.railway.com/volumes/reference>

> When a volume is deleted, it is queued for deletion and will be permanently deleted within 48 hours.

### rm

<https://manpages.debian.org/bookworm/coreutils/rm.1.en.html>

> Note that if you use rm to remove a file, it might be possible to recover some of its contents, given sufficient expertise and/or time.
