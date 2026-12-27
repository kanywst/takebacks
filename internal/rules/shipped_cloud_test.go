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

// A command that would remove something for good must not be near the undo.
func TestNoCloudRuleShowsAPurge(t *testing.T) {
	for _, command := range []string{"gcloud projects delete", "gcloud secrets delete", "az keyvault delete", "az keyvault secret delete", "az group delete"} {
		for _, outcome := range shippedRule(t, command).Outcomes {
			for _, step := range outcome.UndoSteps {
				if step.Command == nil || !slices.Contains([]string{
					"gcloud projects undelete <project>", "az keyvault recover --name <vault>", "az keyvault secret recover --vault-name <vault> --name <secret>",
				}, step.Command.Text) {
					t.Errorf("%s: got the step %+v", command, step)
				}
			}
		}
	}
}
