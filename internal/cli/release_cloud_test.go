package cli

import (
	"strings"
	"testing"
)

const deleteProject = "gcloud projects delete my-project"

// projectRows are those of gcloud projects delete until its time is over, with
// the place at the end of the commands.
func projectRows(place string) []string {
	return []string{
		projectLoss, servicesLoss,
		"undo: | gcloud projects undelete my-project" + place,
		`note: "lifecycleState" in this shows the state of the project: | gcloud projects describe my-project` + place,
		"note: until the undo, nothing in the project can be used",
		"note: the undo needs the right to restore the project, which its owners have",
		"note: after the undo, link the project to its billing account again. That may work only after a few hours",
		"note: after the undo, it can take up to 36 hours until everything works, and up to 3 days for OAuth clients. Some services may have to be started again by hand",
		discounts,
		notOnARealAccount,
	}
}

const (
	projectLoss  = "lost: some of its data"
	servicesLoss = "lost: what services such as Cloud Storage and Pub/Sub delete sooner. A bucket without soft delete may be gone at once, and one with it after 7 days"
	discounts    = "note: if the project has committed use discounts, they may be cancelled or lead to unexpected costs"
)

func TestExpectedAnswersForAGoogleCloudProject(t *testing.T) {
	const (
		first  = "IF you can do without some of its data, until "
		notRan = first + "30 days after you run it"
	)
	for _, test := range []expected{
		// AC2.6.7
		{deleteProject, "", 3, notRan, projectRows("")},
		{deleteProject, "2h", 3, first + "2027-01-25 03:10 +09:00 (29 days 22 hours left)", projectRows("")},
		{deleteProject + " --quiet --format=json --verbosity error", "", 3, notRan, projectRows("")},
		{deleteProject + " -q --billing-project other --flatten x --log-http", "", 3, notRan, projectRows("")},
		{
			deleteProject + " --account ci@example.com --project=main", "", 3, notRan,
			projectRows(" --account ci@example.com --project main"),
		},
		{
			deleteProject + " --configuration work --impersonate-service-account ci", "", 3, notRan,
			projectRows(" --configuration work --impersonate-service-account ci"),
		},
	} {
		test.check(t)
	}
	over := []string{projectLoss, servicesLoss, "lost: the project, its ID and all its data", discounts}
	atTheEnd{deleteProject, "2026-11-26", 3, first, projectRows(""), over}.check(t)
}

func TestExpectedAnswersForAGoogleCloudSecret(t *testing.T) {
	rows := []string{
		"lost: the secret, all its versions and its metadata",
		"note: a backup of the secret that was made before can be restored, but only as a new secret. By default, a backup expires after 180 days",
		"note: such a new secret does not have the IAM policy, the rotation schedule, the expiration settings, the Pub/Sub topics, the replication policy and the CMEK settings of the old one",
	}
	for _, command := range []string{
		"gcloud secrets delete db", "gcloud secrets delete projects/my-project/secrets/db", "gcloud secrets delete db --quiet --project my-project",
		"gcloud secrets delete db --etag abc --location=europe-west1",
	} {
		expected{command, "", 4, isDocumented, rows}.check(t)
	}
	expected{"gcloud secrets delete db", "2h", 4, isDocumented, rows}.check(t)
}

const (
	deleteVault  = "az keyvault delete --name prod"
	deleteSecret = "az keyvault secret delete --vault-name prod --name db"
	softDelete   = "IF soft-delete was on for the vault and nobody purges it, until at least "

	integrated = "lost: services that were connected to the vault, such as role assignments and Event Grid subscriptions"
	howLong    = `note: the check before the run also shows "softDeleteRetentionInDays", which is the number of days. If "enablePurgeProtection" is true there, nobody can purge it earlier`
)

// vaultRows are those of az keyvault delete until its time may be over.
func vaultRows(ranGiven bool, place string) []string {
	rows := []string{integrated, "lost: the vault and everything in it, if soft-delete was off"}
	if !ranGiven {
		rows = append(rows, `before: is "enableSoftDelete" true? | az keyvault show --name prod`+place)
	}
	rows = append(
		rows,
		"after: is the vault shown? | az keyvault show-deleted --name prod"+place,
		"undo: | az keyvault recover --name prod"+place,
	)
	if !ranGiven {
		rows = append(rows, howLong)
	}
	return append(
		rows,
		`note: unless purge protection is on, somebody with the right to purge can end it at any time. "scheduledPurgeDate" in this is the latest end: | az keyvault show-deleted --name prod`+place,
		"note: only somebody with special rights can see a deleted vault and recover it",
		"note: after the undo, the role assignments and the Event Grid subscriptions have to be made again",
		notOnARealAccount,
	)
}

func secretRows(ranGiven bool, place string) []string {
	const shown = " | az keyvault secret show-deleted --vault-name prod --name db"
	rows := []string{"lost: the secret and all its versions, if soft-delete was off"}
	if !ranGiven {
		rows = append(rows, `before: is "enableSoftDelete" true? | az keyvault show --name prod`+place)
	}
	rows = append(
		rows,
		"after: is the secret shown?"+shown+place,
		"undo: | az keyvault secret recover --vault-name prod --name db"+place,
	)
	if !ranGiven {
		rows = append(rows, howLong)
	}
	return append(
		rows,
		`note: unless purge protection is on, somebody with the right to purge can end it at any time. "scheduledPurgeDate" in this is the latest end:`+shown+place,
		"note: it also ends when the subscription is cancelled",
		"note: until it is recovered, nobody can read the secret, and only somebody with special rights can recover it",
		"note: the documentation speaks of the latest version, and does not say whether the undo brings back older ones too",
		notOnARealAccount,
	)
}

func TestExpectedAnswersForKeyVault(t *testing.T) {
	const place = " --subscription main"
	for _, test := range []expected{
		{deleteVault, "", 3, softDelete + "7 days after you run it", vaultRows(false, "")},
		{"az keyvault delete -n prod -g web --no-wait -o json" + place, "", 3, softDelete + "7 days after you run it", vaultRows(false, place)},
		{deleteVault, "2h", 3, softDelete + "2027-01-02 03:10 +09:00 (6 days 22 hours left)", vaultRows(true, "")},
		{deleteSecret, "", 3, softDelete + "7 days after you run it", secretRows(false, "")},
		{deleteSecret + " --only-show-errors --query id" + place, "", 3, softDelete + "7 days after you run it", secretRows(false, place)},
		{deleteSecret, "2h", 3, softDelete + "2027-01-02 03:10 +09:00 (6 days 22 hours left)", secretRows(true, "")},
	} {
		test.check(t)
	}
}

// Only the 7 days are certain. Between them and the 90 days that a vault can have
// at most, the answer is not known.
func TestBothEndsOfKeyVault(t *testing.T) {
	const mayBeOver = "DON'T KNOW it may be over, or last until "
	for _, vault := range []struct {
		command string
		rows    []string
		over    []string
		undo    string
	}{
		{deleteVault, vaultRows(true, ""), []string{integrated, "lost: the vault and everything in it"}, "undo: | az keyvault recover --name prod"},
		{
			deleteSecret, secretRows(true, ""), []string{"lost: the secret and all its versions"},
			"undo: | az keyvault secret recover --vault-name prod --name db",
		},
	} {
		stillPossible := []string{vault.undo, notOnARealAccount}
		for _, test := range []expected{
			{vault.command, "2026-12-19T05:10:01", 3, softDelete + "2026-12-26 05:10 +09:00 (less than 1 minute left)", vault.rows},
			{vault.command, "2026-12-19T05:10:00", 5, mayBeOver + "2027-03-19 05:10 +09:00", stillPossible},
			{vault.command, "2026-12-19T05:09:59", 5, mayBeOver + "2027-03-19 05:09 +09:00", stillPossible},
			{vault.command, "2026-09-27T05:10:01", 5, mayBeOver + "2026-12-26 05:10 +09:00", stillPossible},
			{vault.command, "2026-09-27T05:10:00", 4, "NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)", vault.over},
			{vault.command, "2026-09-27T05:09:59", 4, "NO the time to undo it ended 2026-12-26 05:09 +09:00 (just now)", vault.over},
		} {
			test.check(t)
		}
	}
}

func TestExpectedAnswersForAResourceGroup(t *testing.T) {
	rows := []string{
		"lost: the resource group and every resource in it, unless one can be restored by itself",
		"note: a group that Azure manages for one of the resources can go too, such as the node resource group of an AKS cluster",
		"note: a storage account can perhaps be recovered within 14 days, but the resource group has to be made again first",
		"note: some resources can perhaps be restored one by one. Ask about the delete command of each",
		"note: Azure support can look whether something can be restored, but that is not certain",
	}
	for _, command := range []string{
		"az group delete --name web", "az group delete -n web --yes --no-wait", "az group delete --resource-group web -y", "az group delete -g web",
		"az group delete -n web --force-deletion-types Microsoft.Compute/virtualMachines --subscription main",
	} {
		expected{command, "", 4, isDocumented, rows}.check(t)
	}
	expected{"az group delete --name web", "2h", 4, isDocumented, rows}.check(t)
}

func TestCloudCommandsWithoutAnAnswer(t *testing.T) {
	notInRule := func(option, command string) string {
		return "the option " + option + ` is not in the rule for "` + command + `"`
	}
	for command, first := range map[string]string{
		deleteProject + " --flags-file=x":         notInRule("--flags-file", "gcloud projects delete"),
		deleteProject + " --access-token-file x":  notInRule("--access-token-file", "gcloud projects delete"),
		deleteProject + " --help":                 notInRule("--help", "gcloud projects delete"),
		"gcloud projects delete":                  "the command names no project",
		"gcloud projects delete a b":              `"b" is not expected after "gcloud projects delete a"`,
		"gcloud projects delete example.com:site": `"example.com:site" is not the kind of name this command needs`,
		"gcloud beta projects delete my-project":  `no rule for "gcloud beta projects"`,
		"gcloud --quiet projects delete a":        `the option --quiet is not in any rule for "gcloud"`,

		"gcloud secrets delete projects/a/locations/b/secrets/c": `"projects/a/locations/b/secrets/c" is not the kind of name this command needs`,
		"gcloud secrets delete db --flags-file=x":                notInRule("--flags-file", "gcloud secrets delete"),
		"gcloud secrets versions destroy 1 --secret db":          `no rule for "gcloud secrets versions"`,

		"az keyvault delete":                              "the command needs --name",
		"az keyvault delete --hsm-name prod":              notInRule("--hsm-name", "az keyvault delete"),
		deleteVault + " --name other":                     "--name is given twice",
		deleteVault + " $MORE":                            `"$MORE" is not expected after "az keyvault delete --name prod"`,
		"az keyvault purge --name prod":                   `no rule for "az keyvault purge"`,
		"az keyvault secret delete --name db":             `the rule does not cover "db"`,
		"az keyvault secret delete --id https://a.net/db": notInRule("--id", "az keyvault secret delete"),
		"az keyvault secret delete --vault-name prod":     "the command needs --name",
		"az keyvault secret purge --name db":              `no rule for "az keyvault secret purge"`,

		"az group delete":                                           "the command needs --name",
		"az group delete --yes":                                     "the command needs --name",
		"az group delete -n web -g other":                           "-g is given twice",
		"az group delete -n web -f other":                           `"other" is not a value that -f accepts`,
		"az group delete -n web -f Microsoft.Databricks/workspaces": `"Microsoft.Databricks/workspaces" is not a value that -f accepts`,
		"az group delete -n web --help":                             notInRule("--help", "az group delete"),
		"sudo az group delete -n web":                               "sudo may make az act on another account",
		"sudo gcloud secrets delete db":                             "sudo may make gcloud act on another account",
		`az group delete -n web --defaults "$X"`:                    notInRule("--defaults", "az group delete"),
		`az keyvault secret delete -n db "$VAULT"`:                  `"$VAULT" is not expected after "az keyvault secret delete -n db"`,
	} {
		noAnswer(t, command, first)
	}
}

// No option makes these answers worse, so they stay, with a place for the name.
func TestNamesInVariablesForTheClouds(t *testing.T) {
	for command, step := range map[string]string{
		"gcloud projects delete $P":                              "undo: | gcloud projects undelete <project>",
		`gcloud projects delete "$P"`:                            "undo: | gcloud projects undelete <project>",
		`az keyvault delete --name "$V"`:                         "undo: | az keyvault recover --name <vault>",
		`az keyvault secret delete --vault-name "$V" --name db`:  "undo: | az keyvault secret recover --vault-name <vault> --name db",
		`az keyvault secret delete --vault-name prod -n "$S"`:    "undo: | az keyvault secret recover --vault-name prod --name <secret>",
		`az keyvault delete --name prod --subscription "$OTHER"`: "undo: | az keyvault recover --name prod --subscription <subscription>",
	} {
		r := call(command).runBoth(t)
		rows := strings.Join(rowsOf(t, call(command, "--json").run(t).stdout), "\n") + "\n"
		if r.code != 3 || !strings.Contains(rows, step+"\n") {
			t.Errorf("%s: got %d %q", command, r.code, rows)
		}
	}
}
