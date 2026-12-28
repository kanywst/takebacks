package rules

import "slices"

const (
	restoringApp  = azureDocs + "entra/identity-platform/howto-restore-app"
	removingApp   = azureDocs + "entra/identity-platform/howto-remove-app"
	aboutApps     = azureDocs + "entra/identity-platform/app-objects-and-service-principals"
	restoreItem   = azureDocs + "graph/api/directory-deleteditems-restore?view=graph-rest-1.0"
	listItems     = azureDocs + "graph/api/directory-deleteditems-list?view=graph-rest-1.0"
	deletionFAQ   = azureDocs + "entra/identity/enterprise-apps/delete-recover-faq"
	restoringSP   = azureDocs + "entra/identity/enterprise-apps/restore-application"
	afterDeletion = azureDocs + "entra/architecture/recover-from-deletions"

	noPersonalApp  = "It isn't available for applications from a personal Microsoft account, which can't be restored."
	nobodyRestores = "Neither you nor Microsoft customer support can restore a permanently deleted application or an application deleted more than 30 days ago."
	principalToo   = "Deleting an application will also delete its service principal object in the application's home directory."

	volumeReference = "https://docs.railway.com/volumes/reference"
	volumeAPI       = "https://docs.railway.com/integrations/api/manage-volumes"
	volumeCLI       = "https://docs.railway.com/cli/volume"
	volumeBackups   = "https://docs.railway.com/volumes/backups"

	emailedLink   = "You can restore the volume during this period using the restoration link sent via email."
	within48Hours = "When a volume is deleted, it is queued for deletion and will be permanently deleted within 48 hours."
	callsItGone   = "This will permanently delete the volume and all its data."
)

var (
	removeAndRm = [3]string{aboutTheName, "delete remove, rm Delete a volume", volumeCLI}
	volumesToo  = [3]string{aboutTheName, "Aliases railway volumes", volumeCLI}
)

const aboutTheName = "the name of the command"

// azureRailwayQuotes were all looked up on 2026-12-28.
var azureRailwayQuotes = map[string][][3]string{
	"az ad app delete": {
		{"it can be undone", "During that 30-day window, the app registration can be restored, along with all its properties.", restoringApp},
		{"it can be undone", noPersonalApp, restoringApp},
		{"it can be undone", "You can manually permanently delete an application from your organization.", restoringApp},
		{"the period", "After you delete an app registration, the app remains in a suspended state for 30 days.", restoringApp},
		{"the period", "Only applications deleted less than 30 days ago can be restored.", restoringApp},
		{"the period", "A recently deleted item remains available for up to 30 days. After 30 days, the item is permanently deleted.", restoreItem},
		{"what is always lost", "When you restore a service principal, you have to configure the policies again.", deletionFAQ},
		{"what is always lost", "its previous policies such as Conditional Access policies, which aren't restored", restoringSP},
		{"lost if it cannot be restored", noPersonalApp, restoringApp},
		{"lost if it cannot be restored", nobodyRestores, restoringApp},
		{"the undo", "Browse to Entra ID > App registrations, and then select the Deleted applications tab.", restoringApp},
		{"the undo", "Select Restore app registration.", restoringApp},
		{"until the undo", "they enter a suspended state in which they aren't available for use by other services.", afterDeletion},
		{"the service principal", principalToo, removingApp},
		{"the service principal", "However, restoring that application object through the app registrations UI won't restore its corresponding service principal.", aboutApps},
		{"the service principal", "You must call this API to explicitly restore the deleted service principal.", restoreItem},
		{"the service principal", "If the application registration and its corresponding service principal got deleted, the service principal is also restored.", deletionFAQ},
		{"the service principal", "Deleted service principals can't be viewed through the Microsoft Entra admin center.", deletionFAQ},
		{"the application proxy", "App proxy configurations can't be recovered through the portal UI.", deletionFAQ},
		{"the application proxy", "Use the API to recover app proxy settings. Expect a delay of up to 24 hours as the app proxy data gets synced back.", deletionFAQ},
		{"the secrets", "Anytime an application, service principal, or user is recovered from soft-delete, the secret is recovered to the state it was in when the delete action occurred.", azureDocs + "entra/backup/recover-applications"},
		{"an agent identity blueprint", "This API can also delete an agentIdentityBlueprint object by its ID.", azureDocs + "graph/api/application-delete?view=graph-rest-1.0"},
		{"an agent identity blueprint", "Restoring agent identity objects isn't supported in the Microsoft Entra admin center.", azureDocs + "entra/agent-id/howto-delete-agent-identity"},
		{"what the list shows", "This API returns 100 objects by default and supports returning up to 999 objects per page using $top.", listItems},
		{"what the list shows", "When there's at least one more page of data available, Microsoft Graph returns an @odata.nextLink property in the response that contains a URL to the next page of results.", azureDocs + "graph/paging"},
		{"what the list shows", "Application objects are not hard deleted automatically even after 30 days when", afterDeletion},
		{"who can undo it", "You must have one of the following roles to restore applications.", restoringApp},
		{"who can undo it", "Hybrid Identity Administrator, Cloud Application Administrator, Application Administrator", restoreItem},
		{"what is lost when the time is over", "After that 30-day window passes, app registrations can't be restored, and the permanent deletion process may be automatically started.", restoringApp},
		{"what is lost when the time is over", principalToo, removingApp},
		{"az rest", "az rest --uri --url [--acquire-policy-token] [--body] [--change-reference] [--headers] [--method {delete, get, head, options, patch, post, put}]", azureDocs + "cli/azure/reference-index?view=azure-cli-latest"},
		{"the output of az rest", "Retrieve a list of recently deleted directory objects", listItems},
		{"how the app is named", "Identifier uri, application id, or object id.", azureDocs + "cli/azure/ad/app?view=azure-cli-latest"},
	},
	"railway volume delete":  railwayQuotes,
	"railway volume remove":  slices.Concat(railwayQuotes, [][3]string{removeAndRm}),
	"railway volume rm":      slices.Concat(railwayQuotes, [][3]string{removeAndRm}),
	"railway volumes delete": slices.Concat(railwayQuotes, [][3]string{volumesToo}),
	"railway volumes remove": slices.Concat(railwayQuotes, [][3]string{volumesToo, removeAndRm}),
	"railway volumes rm":     slices.Concat(railwayQuotes, [][3]string{volumesToo, removeAndRm}),
}

var railwayQuotes = [][3]string{
	{"it can be undone with the email", emailedLink, volumeReference},
	{"the period", within48Hours, volumeReference},
	{"the period", emailedLink, volumeReference},
	{"the period", "After 48 hours, deletion becomes permanent and the volume cannot be restored.", volumeReference},
	{"lost without the email", callsItGone, volumeAPI},
	{"the undo", emailedLink, volumeReference},
	{"it may go sooner", within48Hours, volumeReference},
	{"another page calls it permanent", callsItGone, volumeAPI},
	{"other environments", "Get details about a volume instance (volume in a specific environment)", volumeAPI},
	{"a backup", "Wiping a volume deletes all backups.", volumeBackups},
	{"what is lost when the time is over", "After 48 hours, deletion becomes permanent and the volume cannot be restored.", volumeReference},
}
