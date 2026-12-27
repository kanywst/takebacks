package cli

import (
	"strings"
	"testing"
)

const notOnARealAccount = "tried: not-on-a-real-account"

func TestExpectedAnswersForKubectlDeleteNamespace(t *testing.T) {
	rows := func(lost string) []string {
		return []string{
			"lost: everything in the " + lost,
			"note: the volumes of the deleted claims go too, unless their reclaim policy is Retain",
			"page: https://kubernetes.io/docs/tasks/administer-cluster/namespaces/",
			"page: https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/",
			"page: https://kubernetes.io/docs/reference/kubectl/generated/kubectl_delete/",
		}
	}
	for _, test := range []expected{
		{"kubectl delete namespace web", "", 4, notMentioned, rows("namespace web")},
		{"kubectl delete namespaces web", "", 4, notMentioned, rows("namespace web")},
		{"kubectl delete ns web --context prod --wait", "2h", 4, notMentioned, rows("namespace web")},
		{"kubectl -n x delete ns web db", "", 4, notMentioned, rows("namespaces web and db")},
		{"kubectl delete ns $NAMES", "", 4, notMentioned, rows("deleted namespaces")},
	} {
		test.check(t)
	}
}

// claimRows are those of kubectl delete pvc, with the place at the end of the
// command that is shown.
func claimRows(ranGiven bool, lost, place string) []string {
	const question = ` is the reclaim policy of the volume with your claim "Retain"? | kubectl get pv`
	rows := []string{"lost: " + lost}
	if !ranGiven {
		rows = append(rows, "before:"+question+place)
	}
	return append(
		rows,
		"after:"+question+place,
		"undo: make a new PersistentVolume with the same storage asset and with your new claim in its claimRef, and then the claim that names this volume",
		"note: do not clean up the data and do not delete the storage asset. The page has both as steps right before the undo, and they would delete what you want back",
		`note: after the run, a kept volume is "Released". When it is not in the list, it is gone`,
		notOnARealAccount,
	)
}

func TestExpectedAnswersForKubectlDeletePvc(t *testing.T) {
	const (
		first = "IF the reclaim policy of its volume was Retain"
		one   = "the volume of the claim data and its data, unless its reclaim policy was Retain"
	)
	for _, test := range []expected{
		{"kubectl delete pvc data", "", 3, first, claimRows(false, one, "")},
		{"kubectl delete persistentvolumeclaim data", "", 3, first, claimRows(false, one, "")},
		{"kubectl delete persistentvolumeclaims data", "", 3, first, claimRows(false, one, "")},
		{"kubectl delete pvc data --grace-period 0", "400d", 3, first, claimRows(true, one, "")},
		{"kubectl -n prod delete pvc data --context=east", "", 3, first, claimRows(false, one, " --namespace prod --context east")},
		{"kubectl delete pvc data logs", "", 3, first, claimRows(false, "the volumes of the claims data and logs and their data, unless their reclaim policy was Retain", "")},
	} {
		test.check(t)
	}
}

func TestExpectedAnswersForHelmUninstall(t *testing.T) {
	const (
		notFromTheChart = "everything in the removed resources that did not come from the chart, such as data in volumes and custom objects"
		first           = "IF you can do without " + notFromTheChart
	)
	kept := []string{
		"lost: " + notFromTheChart,
		"undo: | helm rollback web <revision>",
		"note: if the release was installed again since, this replaces the new one",
		"note: name the last revision from before the uninstall, because without a number Helm goes to the one before it. It is the last in this list, unless the release was installed again: | helm history web",
		notOnARealAccount,
	}
	placed := append([]string{}, kept...)
	for i := range placed {
		if strings.Contains(placed[i], "| helm") {
			placed[i] += " --namespace prod --kube-context east"
		}
	}
	for _, test := range []expected{
		{"helm uninstall web", "", 4, isDocumented, []string{"lost: the release web, its resources and its history"}},
		{"helm uninstall web db --wait", "2h", 4, isDocumented, []string{"lost: the releases web and db, their resources and their history"}},
		{"helm uninstall web --wait legacy", "", 4, isDocumented, []string{"lost: the releases web and legacy, their resources and their history"}},
		{"helm uninstall web --cascade foreground", "", 4, isDocumented, []string{"lost: the release web, its resources and its history"}},
		{"helm uninstall web --keep-history", "", 3, first, kept},
		{"helm uninstall --keep-history web", "400d", 3, first, kept},
		{"helm uninstall web --keep-history -n prod --kube-context=east", "", 3, first, placed},
	} {
		test.check(t)
	}
}

func TestExpectedAnswersForTerraform(t *testing.T) {
	removed := []string{
		"lost: every change of the state since then, if you use the undo",
		`after: is this the same as the backup file, apart from what you removed and the number "serial"? | terraform state pull`,
		"undo: | terraform state push -force <backup-file>",
		`note: with local state the command writes a new backup file. In a trial it was next to the state, with a long number in its name: "terraform.tfstate.1798390662.backup"`,
		"note: with remote state the command wrote no backup in a trial, although the page says that it does. Before you run it, save the output of this command in a file: | terraform state pull",
		`note: do not take "terraform.tfstate.backup". In the trial it was older, and the check did not show that`,
		"note: do the check above first, and the undo in the same folder and workspace. -force also turns off the check that the file belongs to this state",
		"note: the undo discards every change of the state since, so do not use it when something has changed",
		"note: run no apply until it is undone, because it would create the objects again",
		"note: when the state has changed, import the objects one at a time instead",
		"tried: yes 2026-12-28 terraform 1.17.3",
	}
	destroyed := []string{
		"lost: every object that this configuration manages, or with -target the chosen ones and also objects that are connected to them",
		"note: in a trial, -target also destroyed the objects that depend on the chosen one",
		"note: some vendors keep a deleted object for a while. Ask about the vendor's own delete command",
	}
	const first = "IF you have the backup file and nothing has changed the state since"
	for _, test := range []expected{
		{"terraform state rm aws_instance.web", "", 3, first, removed},
		{`terraform state rm -lock=true 'module.a["b"].aws_instance.web' module.c`, "400d", 3, first, removed},
		{"terraform destroy", "", 4, isDocumented, destroyed},
		{"terraform destroy -auto-approve -target=aws_instance.web -lock=false", "2h", 4, isDocumented, destroyed},
		{"terraform destroy -var 'size=1' -input=false -no-color", "", 4, isDocumented, destroyed},
	} {
		test.check(t)
	}
}

func TestClusterCommandsWithoutAnAnswer(t *testing.T) {
	for command, first := range map[string]string{
		"terraform state rm -ignore-remote-version aws_instance.web": `the option -ignore-remote-version is not in the rule for "terraform state rm"`,
		"kubectl delete pvc":                                 "the command names no claim",
		"kubectl delete pvc --all":                           `the option --all is not in the rule for "kubectl delete pvc"`,
		"kubectl delete pvc -l app=web":                      `the option -l is not in the rule for "kubectl delete pvc"`,
		"kubectl delete pvc data --force":                    `the option --force is not in the rule for "kubectl delete pvc"`,
		"kubectl delete pvc $CLAIM":                          "$CLAIM has no quotes and could add options",
		"kubectl delete pvc/data":                            `no rule for "kubectl delete pvc/data"`,
		"kubectl delete pod web":                             `no rule for "kubectl delete pod"`,
		"kubectl delete pvc a --cascade b":                   `the option --cascade is not in the rule for "kubectl delete pvc"`,
		"kubectl delete ns web --cascade=background":         `the option --cascade is not in the rule for "kubectl delete ns"`,
		"helm uninstall web --wait=legacy":                   `the option --wait=legacy is not in the rule for "helm uninstall"`,
		"terraform state rm -lock=false aws_instance.web":    `"false" is not a value that -lock accepts`,
		"terraform state rm -lock aws_instance.web":          `"aws_instance.web" is not a value that -lock accepts`,
		"kubectl delete ns web --dry-run=client":             `the option --dry-run is not in the rule for "kubectl delete ns"`,
		"kubectl --context prod delete ns web":               `the option --context is not in any rule for "kubectl"`,
		"sudo kubectl delete ns web":                         "sudo may make kubectl act on another account",
		"helm uninstall":                                     "the command names no release",
		"helm uninstall web --dry-run":                       `the option --dry-run is not in the rule for "helm uninstall"`,
		"helm uninstall web --keep-history=false":            `the option --keep-history=false is not in the rule for "helm uninstall"`,
		"helm uninstall web --keep-history --cascade orphan": `"orphan" is not a value that --cascade accepts`,
		"helm uninstall web $FLAGS":                          "$FLAGS has no quotes and could add options",
		"helm -n prod uninstall web":                         `the option -n is not in any rule for "helm"`,
		"terraform -chdir=prod state rm aws_instance.web":    "-chdir may lead to another place",
		"terraform -chdir=prod destroy":                      "-chdir may lead to another place",
		"terraform state rm":                                 "the command names no address",
		"terraform state rm -backup=- aws_instance.web":      `the option -backup is not in the rule for "terraform state rm"`,
		"terraform state rm -state=a aws_instance.web":       `the option -state is not in the rule for "terraform state rm"`,
		"terraform state rm -dry-run aws_instance.web":       `the option -dry-run is not in the rule for "terraform state rm"`,
		"terraform destroy web":                              `"web" is not expected after "terraform destroy"`,
		"terraform destroy -help":                            `the option -help is not in the rule for "terraform destroy"`,
		"terraform state mv a.b a.c":                         `no rule for "terraform state mv"`,
	} {
		noAnswer(t, command, first)
	}
}
