package rules

import (
	"slices"
	"testing"
)

const (
	kubernetesDocs = "https://kubernetes.io/docs/"
	namespaceTask  = kubernetesDocs + "tasks/administer-cluster/namespaces/"
	reclaimTask    = kubernetesDocs + "tasks/administer-cluster/change-pv-reclaim-policy/"
	volumes        = kubernetesDocs + "concepts/storage/persistent-volumes/"
	kubectlPage    = kubernetesDocs + "reference/kubectl/"
	helmDocs       = "https://helm.sh/docs/"
	terraformDocs  = "https://developer.hashicorp.com/terraform/cli/"

	helmRollsBack = "This command rolls back a release to a previous revision."
	helmReplace   = "reuse the given name, only if that name is a deleted release which remains in the history. This is unsafe in production"
	targetOption  = "You can use the -target option to destroy a particular resource and its dependencies."

	customObjects  = "When you delete a CustomResourceDefinition, the server will uninstall the RESTful API endpoint and delete all custom objects stored in it."
	cleanUpVolume  = "Manually clean up the data on the associated storage asset accordingly. Manually delete the associated storage asset."
	preBind        = "However, if you want a PVC to bind to a specific PV, you need to pre-bind them."
	bindsTheVolume = "By specifying a PersistentVolume in a PersistentVolumeClaim, you declare a binding between that specific PV and PVC."
	reservesVolume = "Specify the relevant PersistentVolumeClaim in the claimRef field of the PV so that other PVCs can not bind to it."

	forceNotRecommended = "Both of these safety checks can be disabled with the -force flag. This is not recommended."
	otherState          = "A differing lineage suggests that the states are completely different and you may lose data."
	noUndo              = "Terraform will destroy all your managed infrastructure, as shown above. There is no undo."
	targetTutorial      = "https://developer.hashicorp.com/terraform/tutorials/state/resource-targeting"
)

var (
	namespaceQuotes = [][3]string{
		{"what the command does", "This deletes everything under the namespace!", namespaceTask},
		{"what is lost", "This deletes everything under the namespace!", namespaceTask},
		{"the volumes of its claims", "This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.", reclaimTask},
		{"the volumes of its claims", `With the "Retain" policy, if a user deletes a PersistentVolumeClaim, the corresponding PersistentVolume will not be deleted.`, reclaimTask},
	}
	claimQuotes = [][3]string{
		{"it can be undone with the policy Retain", `With the "Retain" policy, if a user deletes a PersistentVolumeClaim, the corresponding PersistentVolume will not be deleted.`, reclaimTask},
		{"it can be undone with the policy Retain", `For dynamically provisioned PersistentVolumes, the default reclaim policy is "Delete".`, reclaimTask},
		{"the undo", "Instead, it is moved to the Released phase, where all of its data can be manually recovered.", reclaimTask},
		{"the undo", "But it is not yet available for another claim because the previous claimant's data remains on the volume.", volumes},
		{"the undo", "If you want to reuse the same storage asset, create a new PersistentVolume with the same storage asset definition.", volumes},
		{"the undo", preBind, volumes},
		{"the undo", bindsTheVolume, volumes},
		{"the undo", reservesVolume, volumes},
		{"steps that would delete the data", cleanUpVolume, volumes},
		{"lost without the policy Retain", "This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.", reclaimTask},
		{"lost without the policy Retain", "For volume plugins that support the Delete reclaim policy, deletion removes both the PersistentVolume object from Kubernetes, as well as the associated storage asset in the external infrastructure.", volumes},
		{"kubectl get pv", "List the PersistentVolumes in your cluster: kubectl get pv", reclaimTask},
		{"the output of kubectl get pv", "In the preceding output, you can see that the volume bound to claim default/claim3 has reclaim policy Retain.", reclaimTask},
	}
	namesOfKinds = [3]string{"the name of the command", "Resource types are case-insensitive and you can specify the singular, plural, or abbreviated forms.", kubectlPage}
	namespaceRow = [3]string{"the name of the command", "namespaces ns v1 false Namespace", kubectlPage}
	claimRow     = [3]string{"the name of the command", "persistentvolumeclaims pvc v1 true PersistentVolumeClaim", kubectlPage}
)

// clusterQuotes are those of the commands for clusters and infrastructure.
var clusterQuotes = map[string][][3]string{
	"kubectl delete namespace":              namespaceQuotes,
	"kubectl delete namespaces":             slices.Concat(namespaceQuotes, [][3]string{namesOfKinds, namespaceRow}),
	"kubectl delete ns":                     slices.Concat(namespaceQuotes, [][3]string{namesOfKinds, namespaceRow}),
	"kubectl delete pvc":                    claimQuotes,
	"kubectl delete persistentvolumeclaim":  slices.Concat(claimQuotes, [][3]string{namesOfKinds, claimRow}),
	"kubectl delete persistentvolumeclaims": slices.Concat(claimQuotes, [][3]string{namesOfKinds, claimRow}),
	"helm uninstall": {
		{"it cannot be undone", "Note that because releases are now deleted by default, it is no longer possible to rollback an uninstalled resource.", helmDocs + "intro/using_helm/"},
		{"what is lost", "It removes all of the resources associated with the last release of the chart as well as the release history, freeing it up for future use.", helmDocs + "helm/helm_uninstall/"},
		{"it can be undone with the history", "Because Helm tracks your releases even after you've uninstalled them, you can audit a cluster's history, and even undelete a release (with helm rollback).", helmDocs + "intro/quickstart/"},
		{"it can be undone with the history", "If the flag --keep-history is provided, release history will be kept.", helmDocs + "intro/quickstart/"},
		{"what is always lost", "remove all associated resources and mark the release as deleted, but retain the release history", helmDocs + "helm/helm_uninstall/"},
		{"what is always lost", "This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.", reclaimTask},
		{"what is always lost", customObjects, kubernetesDocs + "tasks/extend-kubernetes/custom-resources/custom-resource-definitions/"},
		{"the revision to name", "If this argument is omitted or set to 0, it will roll back to the previous release.", helmDocs + "helm/helm_rollback/"},
		{"the revision to name", helmReplace, helmDocs + "helm/helm_install/"},
		{"what the undo replaces", helmRollsBack, helmDocs + "helm/helm_rollback/"},
		{"helm rollback", "helm rollback <RELEASE> [REVISION] [flags]", helmDocs + "helm/helm_rollback/"},
		{"helm history", "helm history RELEASE_NAME [flags]", helmDocs + "helm/helm_history/"},
		{"the output of helm history", "To see revision numbers, run 'helm history RELEASE'.", helmDocs + "helm/helm_rollback/"},
	},
	"terraform state rm": {
		{"there is a backup", "All terraform state subcommands that modify the state write backup files.", terraformDocs + "commands/state"},
		{"the undo", "Write state data: Run the terraform state push command to write state files to the configured backend.", terraformDocs + "state/recover"},
		{"what the undo discards", "If you disable the safety checks and are pushing state, the destination state will be overwritten.", terraformDocs + "commands/state/push"},
		{"what the undo discards", "A higher serial suggests that data is in the destination state that isn't accounted for in the local state being pushed.", terraformDocs + "commands/state/push"},
		{"what the undo discards", forceNotRecommended, terraformDocs + "commands/state/push"},
		{"what the undo discards", otherState, terraformDocs + "commands/state/push"},
		{"the objects are made again", `This means that although the objects will still continue to exist in the remote system, a subsequent terraform plan will include an action to create a new object for each of the "forgotten" instances.`, terraformDocs + "commands/state/rm"},
		{"when the state has changed", "Import will find the existing resource from ID and import it into your Terraform state at the given ADDRESS.", terraformDocs + "commands/import"},
		{"terraform state push", "Usage: terraform state push [options] PATH", terraformDocs + "commands/state/push"},
		{"what the undo discards", "-force - Disable the safety checks for differing lineage and higher remote serial.", terraformDocs + "commands/state/push"},
		{"terraform state pull", "Usage: terraform state pull [options]", terraformDocs + "commands/state/pull"},
		{"the output of terraform state pull", "The terraform state pull downloads and outputs state information from a remote state or local state.", terraformDocs + "commands/state/pull"},
	},
	"terraform destroy": {
		{"it cannot be undone", noUndo, targetTutorial},
		{"what is lost", "The terraform destroy command deprovisions all objects managed by a Terraform configuration.", terraformDocs + "commands/destroy"},
		{"what is lost", targetOption, terraformDocs + "commands/destroy"},
	},
}

func TestASecondNameSharesNothingThatCanChange(t *testing.T) {
	first := kubectlDeletePvc()
	claims := len(first.Outcomes[0].Claims)
	second := withName(first, "kubectl delete claim", Evidence{Quote: "claim is pvc", Page: "https://example.com/a", CheckedOn: checkDate})
	if second.CommandName != "kubectl delete claim" || first.CommandName != "kubectl delete pvc" {
		t.Errorf("the names: got %q and %q", first.CommandName, second.CommandName)
	}
	if got := len(second.Outcomes[0].Claims); got != claims+1 || len(first.Outcomes[0].Claims) != claims {
		t.Errorf("the claims: got %d and %d", len(first.Outcomes[0].Claims), got)
	}
	if last := second.Outcomes[0].Claims[claims]; last.SourceHeading != "the name of the command" || last.Evidence[0].Quote != "claim is pvc" {
		t.Errorf("got %+v", last)
	}
}
