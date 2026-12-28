package rules

const (
	kubernetes  = "https://kubernetes.io/docs/"
	reclaimPage = kubernetes + "tasks/administer-cluster/change-pv-reclaim-policy/"
)

// kubectlOptions gives the options of every rule for kubectl. Left out are those
// that name other things, such as --all, and those that take a secret. --cascade is
// left out too: its value stands only after =, so in "--cascade b" the b is a name.
func kubectlOptions() []Option {
	namespace := carriedPlace("--namespace", "-n")
	namespace.Position = Anywhere // the pages show only this one before the subcommand
	return []Option{
		namespace,
		carriedPlace("--context"),
		carriedPlace("--cluster"),
		carriedPlace("--user"),
		carriedPlace("--kubeconfig"),
		carriedPlace("--server", "-s"),
		carriedPlace("--as"),
		carriedPlace("--as-group"),
		carriedPlace("--as-uid"),
		harmlessValue("--timeout"),
		harmlessValue("--output", "-o"),
		harmlessValue("--grace-period"),
		harmlessValue("--request-timeout"),
		harmlessValue("--cache-dir"),
		harmlessSwitch("--ignore-not-found"),
		harmlessSwitch("--wait"),
		harmlessSwitch("--interactive", "-i"),
		harmlessSwitch("--now"),
		harmlessSwitch("--disable-compression"),
		harmlessSwitch("--match-server-version"),
		harmlessSwitch("--warnings-as-errors"),
	}
}

func keptWithRetain() Evidence {
	return onDecember29(reclaimPage, `With the "Retain" policy, if a user deletes a PersistentVolumeClaim, the corresponding PersistentVolume will not be deleted.`)
}

func deletedWithItsClaim() Evidence {
	return onDecember29(reclaimPage, "This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.")
}

// kindWithName gives a rule another name of its kind of resource. The row is the
// one in the table of the kinds.
func kindWithName(rule Rule, name, row string) Rule {
	const page = kubernetes + "reference/kubectl/"
	return withName(rule, name,
		onDecember29(page, "Resource types are case-insensitive and you can specify the singular, plural, or abbreviated forms."),
		onDecember29(page, row))
}
