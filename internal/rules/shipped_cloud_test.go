package rules

import (
	"slices"
	"testing"
)

const (
	googleDocs    = "https://docs.cloud.google.com/"
	googleCLI     = googleDocs + "sdk/gcloud/reference/"
	projectGuide  = googleDocs + "resource-manager/docs/delete-restore-projects"
	bucketGuide   = googleDocs + "storage/docs/soft-delete"
	secretBackups = googleDocs + "secret-manager/docs/secret-backup-and-restore-overview"

	azureDocs     = "https://learn.microsoft.com/en-us/"
	softDeletion  = azureDocs + "azure/key-vault/general/soft-delete-overview"
	recovering    = azureDocs + "azure/key-vault/general/key-vault-recovery"
	vaultCLI      = azureDocs + "cli/azure/keyvault?view=azure-cli-latest"
	secretCLI     = azureDocs + "cli/azure/keyvault/secret?view=azure-cli-latest"
	vaultREST     = azureDocs + "rest/api/keyvault/keyvault/vaults/get?view=rest-keyvault-keyvault-2024-11-01"
	deletedVault  = azureDocs + "rest/api/keyvault/keyvault/vaults/get-deleted?view=rest-keyvault-keyvault-2024-11-01"
	deletedSecret = azureDocs + "rest/api/keyvault/secrets/get-deleted-secret/get-deleted-secret?view=rest-keyvault-secrets-2025-07-01"
	groupGuide    = azureDocs + "azure/azure-resource-manager/management/delete-resource-group"
)

// These were looked up on 2026-12-28.
const (
	mostResources = "You can recover most resources if you restore a project within the 30-day period."
	undeleteRight = "To restore a project, you must have the resourcemanager.projects.undelete permission on the project."
	linkLater     = "You might need to wait a few hours before you can successfully link a recently restored project to a billing account."
	oauthClients  = "In particular, OAuth clients may take 1 to 3 days to be fully operational after a project is restored."
	usedDiscounts = "If you have active CUDs in a project, deleting the project can lead to unexpected billing issues or cancellation of the discounts."

	backupCreates = "Restoring a backup creates a new secret and doesn't change the source secret."
	backupExpires = "By default, secret backups expire after 180 days."

	whoRecovers  = "Only a specifically privileged user can restore a key vault or key vault object by issuing a recover command on the corresponding proxy resource."
	whoLists     = "Only users with special permissions can list deleted vaults."
	whoPurges    = "In general, only the subscription owner or a user with the \"Key Vault Purge Operator\" Azure RBAC role can purge a key vault."
	inaccessible = "When a key vault object, such as a key, is deleted, the service places the object in a deleted state, making it inaccessible to any retrieval operations."
	retention    = "softDelete data retention days. It accepts >=7 and <=90."
	onlyService  = "Setting this property to true activates protection against purge for this vault and its content - only the Key Vault service may initiate a hard, irrecoverable deletion."
	latest       = "Recovers the deleted secret to the latest version."

	after7Days    = "For example, Cloud Storage resources that are protected by soft delete might be deleted after 7 days, depending on the soft delete retention duration"
	unusable      = "The project is immediately marked for deletion and becomes unusable."
	idNotReused   = "Once a project is fully deleted, its ID can't be reused."
	notReplicated = "Source replication policy and CMEK settings."
	recreateThem  = "They must be recreated."
	nodeGroup     = "When you delete your cluster, the node resource group and all its resources are also deleted."
	in14Days      = "The storage account was deleted within the past 14 days."
	recreateGroup = "If the resource group was deleted, you must recreate it."
	noGuarantee   = "Recovery of a deleted storage account is not guaranteed."

	nested      = "All the child (nested) resources are deleted."
	supportCase = "Request that the support engineer check if the resources can be restored."
)

var cloudLater = []string{
	mostResources, undeleteRight, linkLater, oauthClients, usedDiscounts, backupCreates, backupExpires,
	whoRecovers, whoLists, whoPurges, inaccessible, retention, onlyService, latest, nested, supportCase,
	after7Days, unusable, idNotReused, notReplicated, recreateThem, nodeGroup, in14Days, recreateGroup, noGuarantee,
}

// vaultShared are the quotes that both Key Vault rules have.
var vaultShared = [][3]string{
	{"it can be undone if soft-delete was on", "Once a secret, key, certificate, or key vault is deleted, it remains recoverable for a configurable period of 7 to 90 calendar days.", softDeletion},
	{"it can be undone if soft-delete was on", "When creating a new key vault, soft-delete is on by default. Once soft-delete is enabled on a key vault, it can't be disabled.", softDeletion},
	{"the period", "Once a secret, key, certificate, or key vault is deleted, it remains recoverable for a configurable period of 7 to 90 calendar days.", softDeletion},
	{"the period", "If no configuration is specified, the default recovery period is set to 90 days to provide users with sufficient time to notice an accidental secret deletion and respond.", softDeletion},
	{"a purge can end it early", "Purge protection is an optional Key Vault behavior and is not enabled by default.", softDeletion},
	{"a purge can end it early", "When purge protection is on, a vault or an object in the deleted state can't be purged until the retention period passes.", softDeletion},
	{"lost if soft-delete was off", "If a key vault does not have soft-delete protection enabled, deleting a key deletes it permanently.", softDeletion},
	{"what is lost when the time is over", "Unless a key vault or key vault object is recovered, at the end of the retention interval the service performs a purge of the soft-deleted key vault or key vault object and its content.", softDeletion},
	{"who can undo it", whoRecovers, softDeletion},
	{"what the settings of the vault show", retention, vaultREST},
	{"what the settings of the vault show", onlyService, vaultREST},
	{"az keyvault show", "az keyvault show [--hsm-name] [--name] [--resource-group]", vaultCLI},
	{"the output of az keyvault show", "Property to specify whether the 'soft delete' functionality is enabled for this key vault.", vaultREST},
}

// cloudQuotes are those for gcloud and az.
var cloudQuotes = map[string][][3]string{
	"gcloud projects delete": {
		{"it can be undone", "Project owners can restore a deleted project within the 30-day recovery period that begins when the project is shut down.", projectGuide},
		{"it can be undone", mostResources, projectGuide},
		{"the period", "This action immediately moves the project into a 30-day recovery period, after which the project and all associated data are permanently deleted.", projectGuide},
		{"what goes sooner", "While most resources are recoverable within the 30-day window, some services—such as Cloud Storage and Pub/Sub—might delete resources much sooner.", projectGuide},
		{"what goes sooner", "These might not be fully recoverable even if the project is restored.", projectGuide},
		{"what goes sooner", "Buckets that don't have soft delete enabled might be deleted immediately when a project is deleted, and might not be restorable.", bucketGuide},
		{"what goes sooner", "If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter.", bucketGuide},
		{"what goes sooner", after7Days, projectGuide},
		{"until the undo", unusable, projectGuide},
		{"what is lost when the time is over", idNotReused, projectGuide},
		{"after the undo", "You must manually link the project to a Cloud Billing account.", projectGuide},
		{"after the undo", linkLater, projectGuide},
		{"after the undo", "It can take up to 36 hours for all services within a restored project to become fully functional.", projectGuide},
		{"after the undo", oauthClients, projectGuide},
		{"after the undo", "Some services might need to be restarted manually.", projectGuide},
		{"who can undo it", undeleteRight, projectGuide},
		{"committed use discounts", usedDiscounts, projectGuide},
		{"what is lost when the time is over", "After 30 days, the project and all its resources are permanently deleted and can't be recovered.", projectGuide},
		{"gcloud projects undelete", "gcloud projects undelete PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]", googleCLI + "projects/undelete"},
		{"gcloud projects describe", "gcloud projects describe PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]", googleCLI + "projects/describe"},
		{"the output of gcloud projects describe", "The output displays the lifecycleState and other project details, as shown in the following example:", projectGuide},
	},
	"gcloud secrets delete": {
		{"it cannot be undone", "This action is irreversible.", googleCLI + "secrets/delete"},
		{"it cannot be undone", "Deleting a secret is permanent: Secret Manager removes the secret, all of its versions, and its metadata, and you can't undo the deletion.", secretBackups},
		{"what is lost", "Deleting a secret is permanent: Secret Manager removes the secret, all of its versions, and its metadata, and you can't undo the deletion.", secretBackups},
		{"a backup that was made before", "With a backup, you can restore the secret, including the payloads of all versions that were enabled or disabled when you created the backup.", secretBackups},
		{"a backup that was made before", backupCreates, secretBackups},
		{"a backup that was made before", backupExpires, secretBackups},
		{"a backup that was made before", "A restored secret doesn't keep the Identity and Access Management (IAM) policy, rotation schedule, expiration settings, or Pub/Sub notification topics of the source secret.", secretBackups},
		{"a backup that was made before", notReplicated, secretBackups},
	},
	"az keyvault delete": slices.Concat(vaultShared, [][3]string{
		{"a purge can end it early", whoPurges, softDeletion},
		{"a purge can end it early", "The POST operation triggers the immediate and irrecoverable deletion of that vault.", softDeletion},
		{"what is always lost", "When a Key Vault is soft-deleted, services that are integrated with the Key Vault are deleted.", softDeletion},
		{"what is always lost", "Recovering a soft-deleted Key Vault does not restore these services.", softDeletion},
		{"what is always lost", "For example: Azure RBAC roles assignments and Event Grid subscriptions.", softDeletion},
		{"what is always lost", recreateThem, softDeletion},
		{"who can undo it", whoLists, softDeletion},
		{"az keyvault recover", "az keyvault recover [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name] [--no-wait] [--resource-group]", vaultCLI},
		{"az keyvault show-deleted", "az keyvault show-deleted [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name]", vaultCLI},
		{"the output of az keyvault show-deleted", "The scheduled purged date.", deletedVault},
		{"the output of az keyvault show-deleted", "Show details of a deleted Vault or HSM.", vaultCLI},
	}),
	"az keyvault secret delete": slices.Concat(vaultShared, [][3]string{
		{"it can be undone if soft-delete was on", "When soft-delete is enabled on your key vault (which is now the default), this command moves the secret to a soft-deleted state rather than permanently deleting it.", recovering},
		{"a purge can end it early", "Second, a user must purge the object in the soft-deleted state.", softDeletion},
		{"a purge can end it early", "This level guarantees the recoverability of the deleted entity during the retention interval, unless a Purge operation is requested, or the subscription is cancelled.", deletedSecret},
		{"lost if soft-delete was off", "Delete all versions of a secret.", secretCLI},
		{"what is lost when the time is over", "Delete all versions of a secret.", secretCLI},
		{"until it is recovered", inaccessible, softDeletion},
		{"which versions come back", latest, secretCLI},
		{"az keyvault secret recover", "az keyvault secret recover [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]", secretCLI},
		{"az keyvault secret show-deleted", "az keyvault secret show-deleted [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]", secretCLI},
		{"the output of az keyvault secret show-deleted", "The Get Deleted Secret operation returns the specified deleted secret along with its attributes.", secretCLI},
		{"the output of az keyvault secret show-deleted", "The time when the secret is scheduled to be purged, in UTC", deletedSecret},
	}),
	"az group delete": {
		{"it cannot be undone", "Resource group deletion is irreversible.", groupGuide},
		{"it cannot be undone", "No, you can't recover a deleted resource group.", groupGuide},
		{"what is lost", "When you delete a resource group, Resource Manager determines the order to delete resources.", groupGuide},
		{"what is lost", nested, groupGuide},
		{"what is lost", "However, you might be able to restore some recently deleted resources.", groupGuide},
		{"a group that Azure manages", nodeGroup, azureDocs + "azure/aks/faq"},
		{"a storage account", in14Days, azureDocs + "azure/storage/common/storage-account-recover"},
		{"a storage account", recreateGroup, azureDocs + "azure/storage/common/storage-account-recover"},
		{"a storage account", noGuarantee, azureDocs + "azure/storage/common/storage-account-recover"},
		{"Azure support", supportCase, groupGuide},
		{"Azure support", "Recovery of deleted resources isn't possible under all circumstances.", groupGuide},
	},
}

const (
	accountGuide  = googleDocs + "iam/docs/service-accounts-delete-undelete"
	accountREST   = googleDocs + "iam/docs/reference/rest/v1/projects.serviceAccounts"
	accountCLI    = googleCLI + "iam/service-accounts/"
	versionGuide  = googleDocs + "storage/docs/using-versioned-objects"
	versionsOn    = googleDocs + "storage/docs/using-object-versioning"
	aboutVersions = googleDocs + "storage/docs/object-versioning"
	keyStates     = googleDocs + "kms/docs/key-states"
	keyDestroying = googleDocs + "kms/docs/destroy-restore"
	keyREST       = googleDocs + "kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys"
	versionCLI    = googleCLI + "kms/keys/versions/"
	sqlGuide      = googleDocs + "sql/docs/mysql/"
	sqlDeleting   = sqlGuide + "delete-instance"
	sqlBackups    = sqlGuide + "backup-recovery/backups"
	sqlLeft       = sqlGuide + "backup-recovery/manage-backups-deleted-instance"
	sqlRestoring  = sqlGuide + "backup-recovery/restore"
	sqlInstances  = sqlGuide + "admin-api/rest/v1/instances"
	sqlCLI        = googleCLI + "sql/"
	bigQueryGuide = googleDocs + "bigquery/docs/"
	bigQueryCLI   = bigQueryGuide + "reference/bq-cli-reference"
	linkedSets    = bigQueryGuide + "analytics-hub-view-subscribe-listings"
	hardDeletions = googleDocs + "storage/docs/pause-hard-deletions"
	tableUndo     = bigQueryGuide + "restore-deleted-tables"
	datasetUndo   = bigQueryGuide + "restore-deleted-datasets"
	timeTravel    = bigQueryGuide + "time-travel"
	datasetREST   = bigQueryGuide + "reference/rest/v2/datasets"
	bigQuerySQL   = bigQueryGuide + "reference/standard-sql/data-definition-language"
)

// These are in more than one place. projectWindow was looked up on 2026-12-27.
const (
	projectWindow = "If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter."
	mightNot      = "After you delete a service account, you might not be able to undelete it."
	shortestWait  = "The minimum duration is 24 hours for all keys, except for import-only keys which have a minimum duration of 0. The maximum duration is 120 days."
	noExternal    = "You can't restore a deleted external table directly."
	recreateView  = "If you delete a materialized view, you must recreate it."
	noViewBack    = "Deleting a view cannot be undone."
	noIcebergCopy = "Iceberg managed tables don't support table copies or CREATE TABLE COPY statements."
	deletedWindow = "A deleted table or dataset uses the time travel window duration that was in effect at the time of deletion."
	hoursOfWindow = "The value can be from 48 to 168 hours (2 to 7 days). The default value is 168 hours if this is not set."
	readsTables   = "bq show [FLAGS] [RESOURCE]"
	describesKey  = "gcloud kms keys versions describe VERSION [--attestation-file=ATTESTATION_FILE] [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]"
	keptForever   = "When you pause hard deletions for a bucket, soft-deleted objects are instead retained in a soft-deleted state indefinitely, regardless of their soft delete retention durations."
	losesUndo     = "If you delete a dataset and then create a new dataset with the same ID, you lose the ability to undelete the original dataset."
	noOmni        = "Because time travel and fail-safe aren't supported in BigQuery Omni regions, you are billed only for active and long-term physical storage."
	noLinkedBack  = "You can't retrieve a linked dataset after you delete it. However, you can recreate the deleted linked dataset at any time by subscribing to the listing again."
	typesOfSets   = "The type of the dataset, one of: DEFAULT - only accessible by owner and authorized accounts, PUBLIC - accessible by everyone, LINKED - linked dataset, EXTERNAL - dataset with definition in external metadata catalog"
	listsObjects  = "gcloud storage ls [PATH …] [--additional-headers=HEADER=VALUE] [--all-versions, -a]"
)

// sqlShared are the quotes that both cases of the rule for Cloud SQL have.
var sqlShared = [][3]string{
	{"the backup can go early", "You can delete a final or retained on-demand and automated backup for a deleted instance at any time.", sqlLeft},
	{"the backup can go early", "Once you manually delete a retained or final backup, it can't be recovered.", sqlLeft},
	{"the backup can go early", "To shorten the retention period of a final backup (set an expiration time that's earlier than the current one), you need the", sqlLeft},
	{"what is always lost", "Restoring from a backup doesn't retain the IP address of the deleted instance.", sqlBackups},
	{"what is always lost", "The flags from the source instance aren't restored.", sqlRestoring},
	{"what is always lost", "the target instance's backup configurations are set to default values", sqlRestoring},
	{"what is always lost", "When you delete an instance, Cloud SQL deletes all resources for the instance, including on-demand backups and automated backups.", sqlDeleting},
	{"what is always lost", "When this parameter is set to true, Cloud SQL retains backups of the instance even after the instance is deleted.", sqlInstances},
	{"lost if there is no backup", "If you delete an instance without taking a final backup of the data, then no data recovery is possible.", sqlBackups},
	{"what is lost when the time is over", "You can then restore the instance from the backup as long as it's available.", sqlBackups},
	{"what the undo does", "The restore operation overwrites all data on the target instance.", sqlRestoring},
	{"what the undo does", "The deleted instance name can be reused immediately to create a new instance.", sqlDeleting},
	{"what the undo does", "When backup Name is used to restore it lets you restore to an existing instance or a new instance.", sqlCLI + "backups/restore"},
	{"what the undo does", "The ID of the backup run to restore from or the backup NAME for restore to existing/new instance.", sqlCLI + "backups/restore"},
	{"without a backup", "you can request to recover the instance by contacting Cloud Customer Care within 4 days from the time that the instance is deleted.", sqlDeleting},
	{"without a backup", "If the instance can be recovered,", sqlDeleting},
	{"other backups that are kept", "Retained backups are backups that are retained by Cloud SQL after an instance is deleted.", sqlBackups},
	{"enhanced backups", "any backups created when the plan is active on your Cloud SQL instance are stored in the backup vault in the backups project.", sqlGuide + "backup-recovery/backup-options"},
	{"enhanced backups", "If you delete your instance, then all of your instance's backups that were created when your instance was live are retained automatically and follow the same retention settings set by the backup plan when the instance was live.", sqlGuide + "backup-recovery/backup-options"},
	{"enhanced backups", "If your instance is using enhanced backups, see List all backups in a backup vault.", sqlGuide + "backup-recovery/restoring"},
	{"enhanced backups", "To restore using a backupDR backup, use the backupDR ID.", sqlCLI + "backups/restore"},
	{"enhanced backups", "gcloud backup-dr backups list - list Backups", googleCLI + "backup-dr/backups/list"},
	{"the key of the instance", "If you destroy it, you also destroy the backups created from the instance, because the key is used to decrypt the backup.", sqlGuide + "cmek"},
	{"more time for the backup", "Update a backup's description or extend a final backup's retention", sqlLeft},
	{"a replica has no backups", "Since replica instances are copies of primary instances, backups are maintained with the primary instance.", sqlBackups},
	{"a replica has no backups", "Final backups aren't supported for replica instances.", sqlBackups},
	{"gcloud sql backups restore", "gcloud sql backups restore ID --restore-instance=RESTORE_INSTANCE", sqlCLI + "backups/restore"},
	{"gcloud sql backups list", "gcloud sql backups list [--instance=INSTANCE, -i INSTANCE]", sqlCLI + "backups/list"},
	{"the output of gcloud sql backups list", "Lists all backups associated with the project or a given Cloud SQL instance", sqlCLI + "backups/list"},
	{"gcloud sql instances describe", "gcloud sql instances describe INSTANCE [GCLOUD_WIDE_FLAG …]", sqlCLI + "instances/describe"},
	{"the output of gcloud sql instances describe", "Displays configuration and metadata about a Cloud SQL instance.", sqlCLI + "instances/describe"},
}

// moreGoogleQuotes are those for five more commands of Google Cloud. All but
// projectWindow were looked up on 2026-12-28.
var moreGoogleQuotes = map[string][][3]string{
	"gcloud iam service-accounts delete": {
		{"it can be undone if Google Cloud allows it", "You can usually undelete a deleted service account if it meets these criteria:", accountGuide},
		{"it can be undone if Google Cloud allows it", "It is not always possible to restore a deleted service account. Use this method only as a last resort.", accountREST + "/undelete"},
		{"it can be undone if Google Cloud allows it", mightNot, accountREST + "/delete"},
		{"the period", "The service account was deleted less than 30 days ago.", accountGuide},
		{"a new account ends it early", "There is no existing service account with the same name as the deleted service account.", accountGuide},
		{"a new account ends it early", "However, you cannot undelete the original service account, because the new service account has the same name.", accountGuide},
		{"a new account ends it early", "To address this issue, delete the new service account, then try to undelete the original service account.", accountGuide},
		{"lost if Google Cloud does not allow it", mightNot, accountREST + "/delete"},
		{"the number that the undo needs", "When you undelete a service account, you must provide its numeric ID.", accountGuide},
		{"the number that the undo needs", "The numeric ID is appended to the name of the deleted service account.", accountGuide},
		{"the number that the undo needs", "Alternatively, you can search your audit logs for the DeleteServiceAccount operation that deleted the service account:", accountGuide},
		{"the number that the undo needs", "The deleted service account's unique ID must be provided when using the undelete command.", accountCLI + "undelete"},
		{"what comes back", "the service account's identity does not change, and the service account retains its roles.", accountGuide},
		{"what comes back", "If you remove a deleted principal from a role binding, then undelete the principal, the principal is not added back to the role binding.", googleDocs + "iam/docs/allow-policies"},
		{"what is lost when the time is over", "After 30 days, IAM permanently removes the service account. Google Cloud cannot recover the service account after it is permanently removed, even if you file a support request.", accountGuide},
		{"gcloud iam service-accounts undelete", "gcloud iam service-accounts undelete ACCOUNT_ID [GCLOUD_WIDE_FLAG …]", accountCLI + "undelete"},
		{"gcloud iam service-accounts describe", "gcloud iam service-accounts describe SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …]", accountCLI + "describe"},
		{"the output of gcloud iam service-accounts describe", "The unique, stable numeric ID for the service account.", accountREST},
		{"the output of gcloud iam service-accounts describe", "This command shows metadata for a service account.", accountCLI + "describe"},
	},
	"gcloud storage rm": {
		{"it can be undone if soft delete was on", "Soft delete is enabled by default for all buckets that support it, with a default retention duration of 7 days.", bucketGuide},
		{"it can be undone if soft delete was on", "To disable soft delete, you set the retention duration to 0.", bucketGuide},
		{"it can be undone if soft delete was on", "During this time, the object or bucket can't be permanently deleted and can be restored.", bucketGuide},
		{"it can be undone if soft delete was on", "Zonal buckets that use Rapid Bucket don't support soft delete.", bucketGuide},
		{"the period", "The default retention duration is 7 days and you can customize the retention duration between 3 days and 90 days.", bucketGuide},
		{"the period", "Resources that were deleted before the new policy took effect are retained for the retention period that was active at their time of deletion.", bucketGuide},
		{"lost if soft delete was off", "If you disable soft delete on a bucket, you can't recover deleted objects from that bucket.", googleDocs + "storage/docs/deleting-objects"},
		{"with Object Versioning on", "If you also have Object Versioning enabled on your bucket, deleted live objects become noncurrent", bucketGuide},
		{"with Object Versioning on", "When you delete a noncurrent object, it becomes soft-deleted.", bucketGuide},
		{"with Object Versioning on", "Cloud Storage retains a noncurrent object version each time you replace or delete a live object version, as long as you don't specify the generation number of the live version.", aboutVersions},
		{"with Object Versioning on", "gcloud storage cp gs://BUCKET_NAME/OBJECT_NAME#GENERATION_NUMBER gs://BUCKET_NAME", versionGuide},
		{"what the undo does", "Restore latest soft-deleted version of object in a bucket.", googleCLI + "storage/restore"},
		{"what the undo does", "When you restore an object, Cloud Storage generates a new version of the object.", bucketGuide},
		{"what the undo does", "all restored objects are written to the Standard storage class", bucketGuide},
		{"what the undo does", "the restored object will overwrite the existing live version.", bucketGuide},
		{"what the undo does", "The overwritten object that was formerly live is then automatically soft-deleted.", bucketGuide},
		{"the list can be empty", "For features like soft delete, the API may return an empty list. If present, continue querying.", googleCLI + "storage/ls"},
		{"the list can be empty", "Restore a specific soft-deleted version of object in a bucket by specifying the generation.", googleCLI + "storage/restore"},
		{"an older one can be in the list", "The soft delete feature preserves objects and buckets that get deleted or overwritten by retaining them in a soft-deleted state for a specified period of time.", bucketGuide},
		{"the access list", "The restored object inherits the bucket's default object ACL, unless copySourceAcl is true.", googleDocs + "storage/docs/json_api/v1/objects/restore"},
		{"more time", keptForever, hardDeletions},
		{"more time", "If any objects have passed their retention duration, they're permanently deleted when you resume hard deletions.", hardDeletions},
		{"when hard deletions were paused", keptForever, hardDeletions},
		{"the output of gcloud storage ls", "List all available metadata about items in rows.", googleCLI + "storage/ls"},
		{"a lifecycle rule", "When an object meets the criteria of one of the rules, Cloud Storage automatically performs a specified action on the object.", googleDocs + "storage/docs/lifecycle"},
		{"when the bucket or the project is deleted too", "After a bucket is soft deleted, you must restore the bucket before you can list or restore the soft-deleted objects in it.", googleDocs + "storage/docs/use-soft-deleted-buckets"},
		{"when the bucket or the project is deleted too", projectWindow, bucketGuide},
		{"what is lost when the time is over", "The soft delete policy includes a retention duration that defines how long soft-deleted resources are retained before they're permanently deleted.", bucketGuide},
		{"gcloud storage restore", "gcloud storage restore [URLS …]", googleCLI + "storage/restore"},
		{"gcloud storage buckets describe", "gcloud storage buckets describe URL", googleCLI + "storage/buckets/describe"},
		{"the output of gcloud storage buckets describe", `gcloud storage buckets describe gs://BUCKET_NAME --format="default(soft_delete_policy)"`, googleDocs + "storage/docs/use-soft-delete"},
		{"the output of gcloud storage buckets describe", `gcloud storage buckets describe gs://BUCKET_NAME --format="default(versioning_enabled)"`, versionsOn},
		{"gcloud storage ls", listsObjects, googleCLI + "storage/ls"},
		{"the output of gcloud storage ls", "Displays soft-deleted resources only.", googleCLI + "storage/ls"},
		{"the output of gcloud storage ls", "Include noncurrent object versions in the listing.", googleCLI + "storage/ls"},
	},
	"gcloud kms keys versions destroy": {
		{"it can be undone unless the key is for imported versions only", shortestWait, keyStates},
		{"it can be undone unless the key is for imported versions only", "The key version can be restored into the disabled state within the scheduled destruction period.", keyStates},
		{"the period", shortestWait, keyStates},
		{"the period", "The duration is only configurable during key creation.", keyStates},
		{"the period", "The default scheduled for destruction duration is 30 days.", keyDestroying},
		{"the period", "Schedules the given version for destruction in 24 hours.", versionCLI + "destroy"},
		{"what is always lost", "Some services can experience permanent data loss when the CMEK remains disabled or inaccessible for too long.", googleDocs + "kms/docs/cmek"},
		{"lost if there is no waiting time", shortestWait, keyStates},
		{"until the undo", "While a key version is in this state, it can't be used for cryptographic operations, and requests to use the key fail.", keyStates},
		{"the two steps of the undo", "This moves the version from Scheduled for destruction to Disabled.", versionCLI + "restore"},
		{"the two steps of the undo", "Only a version which is Disabled can be Enabled.", versionCLI + "enable"},
		{"how long the version waits", "If not specified at creation time, the default duration is 30 days.", keyREST},
		{"what is lost when the time is over", "However, after the configured scheduled for destruction duration, destruction isn't reversible. Any data encrypted with this key version can't be decrypted.", keyDestroying},
		{"an imported version", "which lets you restore a previously imported key by providing the same original key material.", keyDestroying},
		{"gcloud kms keys versions restore", "gcloud kms keys versions restore VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]", versionCLI + "restore"},
		{"gcloud kms keys versions enable", "gcloud kms keys versions enable VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]", versionCLI + "enable"},
		{"gcloud kms keys describe", "gcloud kms keys describe (KEY : --keyring=KEYRING --location=LOCATION) [GCLOUD_WIDE_FLAG …]", googleCLI + "kms/keys/describe"},
		{"the output of gcloud kms keys describe", "Whether this key may contain imported versions only.", keyREST},
		{"gcloud kms keys versions describe", describesKey, versionCLI + "describe"},
		{"the output of gcloud kms keys versions describe", "This version is scheduled for destruction, and will be destroyed soon.", keyREST + ".cryptoKeyVersions"},
		{"the output of gcloud kms keys versions describe", "The time this CryptoKeyVersion's key material is scheduled for destruction. Only present if state is DESTROY_SCHEDULED.", keyREST + ".cryptoKeyVersions"},
	},
	"gcloud sql instances delete": slices.Concat(sqlShared, [][3]string{
		{"it can be undone from the final backup", "If you take a final backup as part of deleting an instance, then you can use this backup to recover the instance, either by creating an instance from the final backup or by restoring the final backup to an existing instance.", sqlDeleting},
		{"it can be undone from the final backup", "the status of the final backup is FAILED", sqlDeleting},
		{"it can be undone from the final backup", "Enables the final backup to be taken at the time of instance deletion.", sqlCLI + "instances/delete"},
		{"the period", "The valid range is between 1 and 365. For instances managed by BackupDR, the valid range is between 1 day and 10 years (3653 days). Default value is 30 days.", sqlCLI + "instances/delete"},
		{"a setting of the instance for final backups", "the selection you make when you delete your instance must match the final backup instance configuration you set when you enabled final backup for your instance.", sqlBackups},
		{"it can be undone if the instance was set to make a final backup", "If the instance-level final backup setting is enabled, then Cloud SQL takes a final backup by using the instance setting", sqlDeleting},
		{"the period", "This can range from 1 day to 365 days for standard backups, or 1 day to 10 years for enhanced backups.", sqlBackups},
		{"the period", "By default, Cloud SQL retains the final backup for 30 days.", sqlBackups},
		{"the number of days", "The number of days to retain the final backup after the instance deletion.", sqlInstances},
		{"the output of gcloud sql instances describe", "The final backup configuration for the instance.", sqlInstances},
	}),
	"bq rm": {
		{"it can be undone if it was a standard table", "You can restore a deleted table within the time travel window specified for the dataset", tableUndo},
		{"it can be undone if it was a standard table", "To delete a table or view, set to true.", bigQueryCLI},
		{"it can be undone if it was a standard table", noExternal, tableUndo},
		{"lost if it was something else", noExternal, tableUndo},
		{"lost if it was something else", recreateView, tableUndo},
		{"lost if it was something else", noViewBack, bigQueryGuide + "managing-views"},
		{"lost if it was something else", noIcebergCopy, bigQueryGuide + "biglake-iceberg-tables-in-bigquery"},
		{"lost if it was something else", "Specifies the configuration of a BigQuery table for Apache Iceberg.", bigQueryGuide + "reference/rest/v2/tables"},
		{"the period", "The time travel window can have a duration between two and seven days.", tableUndo},
		{"the period", deletedWindow, timeTravel},
		{"the period", hoursOfWindow, datasetREST},
		{"what is always lost", "When you restore a table from historical data, tags from the source table aren't copied to the destination table. Table partitioning information also isn't copied to the destination table.", tableUndo},
		{"what is always lost", "Deleting a table also deletes any permissions associated with this table.", bigQueryGuide + "managing-tables"},
		{"what the undo does", "where TIME is the number of milliseconds since the Unix epoch.", tableUndo},
		{"what the undo does", "If you delete a table and then create a new table with the same name, you can restore data from the original deleted table", tableUndo},
		{"what the undo does", "To disallow overwriting the destination table, if it exists, set to true.", bigQueryCLI},
		{"who can undo it", "If a table has, or has had, row-level access policies, only a principal that is granted the bigquery.rowAccessPolicies.overrideTimeTravelRestrictions permission can access historical data for the table.", timeTravel},
		{"the new table can go by itself", "If you set the expiration when the table is created, the dataset's default table expiration is ignored.", bigQueryGuide + "managing-tables"},
		{"when the dataset is deleted too", "If you are restoring a table from a deleted dataset, you must recreate the dataset in the same region where it was originally stored.", tableUndo},
		{"when the dataset is deleted too", losesUndo, datasetUndo},
		{"a dataset in AWS or Azure", noOmni, timeTravel},
		{"rows that were streamed", "Some recently streamed rows might not be available for table copy typically for a few minutes. In rare cases, this can take up to 90 minutes.", bigQueryGuide + "write-api-rest"},
		{"the key of the table", "If you want to change a table from Cloud KMS protection to default encryption, copy the file to itself by running bq cp without using the --destination_kms_key flag.", bigQueryGuide + "customer-managed-encryption"},
		{"what is lost when the time is over", "Once the fail-safe period has passed, it isn't possible to restore a table using any method, including opening a support ticket.", tableUndo},
		{"what support can do", "After the time travel window has passed, BigQuery provides a fail-safe period where the deleted data is automatically retained for an additional seven days.", tableUndo},
		{"what support can do", "Data is recoverable at the table level from the point in time represented by the timestamp of when that data was deleted.", timeTravel},
		{"what support can do", "To recover a table from fail-safe storage, contact Cloud Customer Care to request fail-safe recovery access for your dataset", timeTravel},
		{"bq cp", "bq cp [FLAGS] SOURCE_TABLE DESTINATION_TABLE", bigQueryCLI},
		{"bq show", readsTables, bigQueryCLI},
		{"the output of bq show", "VIEW: A virtual table defined by a SQL query.", bigQueryGuide + "reference/rest/v2/tables"},

		{"it can be undone if it was an ordinary dataset", "You can only restore datasets that are within your time travel window.", datasetUndo},
		{"it can be undone if it was an ordinary dataset", noLinkedBack, linkedSets},
		{"it can be undone if it was an ordinary dataset", noOmni, timeTravel},
		{"lost if it was another kind", noLinkedBack, linkedSets},
		{"lost if it was another kind", noOmni, timeTravel},
		{"the output of bq show", typesOfSets, datasetREST},
		{"it can be undone if it was an ordinary dataset", "To delete a dataset and any tables, table data, or models in it, set to true.", bigQueryCLI},
		{"a new dataset with its name ends it", losesUndo, datasetUndo},
		{"a new dataset with its name ends it", "Only the most recent dataset for a given dataset ID can be restored.", datasetUndo},
		{"what is always lost", "Business tags aren't restored when you perform this action. You must manually refresh materialized views and reauthorize authorized views, authorized datasets, and authorized routines.", datasetUndo},
		{"what is always lost", "References to a deleted dataset in linked datasets aren't restored when you perform this action.", datasetUndo},
		{"what is always lost", "Subscribers must subscribe again to manually restore the links.", datasetUndo},
		{"lost if a new dataset has its name", "However, you still might be able to recover specific tables from the deleted dataset", datasetUndo},
		{"after the undo", "Once a dataset is undeleted it cannot be deleted within the next seven days.", datasetUndo},
		{"after the undo", "A BigQuery CDC-enabled table doesn't resume background apply jobs when restored as part of an undeleted dataset.", datasetUndo},
		{"the undo is a preview", `Pre-GA features are available "as is" and might have limited support.`, bigQuerySQL},
		{"the undo", "UNDROP SCHEMA [IF NOT EXISTS] [project_name.]dataset_name", bigQuerySQL},
		{"the output of bq show", "The output displays the dataset's information such as access control, labels, and location.", bigQueryGuide + "listing-datasets"},
	},
}

// quotesLookedUpLater gives all quotes of the map that have the later date.
func quotesLookedUpLater(all map[string][][3]string) []string {
	var later []string
	for _, quotes := range all {
		for _, quote := range quotes {
			if quote[1] != projectWindow {
				later = append(later, quote[1])
			}
		}
	}
	return later
}

// undoStepsOfTheClouds are all that a rule for one of the clouds may show as an
// undo, so that a command that removes something for good is never near it.
var undoStepsOfTheClouds = map[string][]string{
	"gcloud projects delete":             {"gcloud projects undelete <project>"},
	"gcloud secrets delete":              nil,
	"gcloud iam service-accounts delete": {"gcloud iam service-accounts undelete <unique-id>"},
	"gcloud storage rm":                  {"gcloud storage restore <object>"},
	"gcloud kms keys versions destroy": {
		"gcloud kms keys versions restore <version> --key <key>", "gcloud kms keys versions enable <version> --key <key>",
	},
	// Without --no_clobber, the copy could overwrite a table. The restored backup
	// always overwrites its target, so that is never filled in.
	"gcloud sql instances delete": {"gcloud sql backups restore <backup-name> --restore-instance <new-instance>"},
	"bq rm":                       {"bq cp --no_clobber <table>@<time-before> <new-table>", ""},
	"az keyvault delete":          {"az keyvault recover --name <vault>"},
	"az keyvault secret delete":   {"az keyvault secret recover --vault-name <vault> --name <secret>"},
	"az group delete":             nil,
	"az ad app delete":            {""},
	"railway volume delete":       {""},
}

func TestNoCloudRuleShowsAPurge(t *testing.T) {
	for _, rule := range Shipped().All() {
		name := rule.CommandName
		if first := secondNames[name]; first != "" {
			name = first
		}
		allowed, known := undoStepsOfTheClouds[name]
		if !known {
			if slices.Contains([]string{"gcloud", "bq", "az", "railway"}, rule.VendorTool) {
				t.Errorf("%s is not in the list", rule.CommandName)
			}
			continue
		}
		for _, outcome := range rule.Outcomes {
			for _, step := range outcome.UndoSteps {
				text := "" // a step by hand
				if step.Command != nil {
					text = step.Command.Text
				}
				if !slices.Contains(allowed, text) {
					t.Errorf("%s: got the step %q", rule.CommandName, text)
				}
			}
		}
	}
}

// The person has to fill in the instance and the table that an undo writes to.
func TestWhatAnUndoOverwritesIsLeftToThePerson(t *testing.T) {
	for command, target := range map[string]string{"gcloud sql instances delete": "<new-instance>", "bq rm": "<new-table>"} {
		found := false
		for _, outcome := range shippedRule(t, command).Outcomes {
			for _, step := range outcome.UndoSteps {
				if step.Command != nil {
					found = found || slices.Contains(step.Command.Placeholders, Placeholder{Name: target, FilledFrom: Person})
				}
			}
		}
		if !found {
			t.Errorf("%s: no step leaves %s to the person", command, target)
		}
	}
}
