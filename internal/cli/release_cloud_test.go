package cli

import (
	"slices"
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

// cloudCase is what one case of a Google Cloud rule says. A row with a command
// gets the place at its end.
type cloudCase struct {
	command, first string // the first line up to the time
	lost           []string
	before, after  []string
	undo           []string
	ahead          []string // notes that are shown only before the run
	notes          []string
}

func (c cloudCase) rows(ranGiven bool, place string) []string {
	groups := [][]string{c.lost, c.before, c.after, c.undo, c.ahead, c.notes}
	if ranGiven {
		groups = [][]string{c.lost, c.after, c.undo, c.notes}
	}
	var rows []string
	for _, row := range slices.Concat(groups...) {
		if strings.Contains(row, " | ") {
			row += place
		}
		rows = append(rows, row)
	}
	return append(rows, notOnARealAccount)
}

const deleteAccount = "gcloud iam service-accounts delete ci@my-project.iam.gserviceaccount.com"

func serviceAccount() cloudCase {
	const describe = " | gcloud iam service-accounts describe ci@my-project.iam.gserviceaccount.com"
	return cloudCase{
		command: deleteAccount, first: "IF Google Cloud still lets you undelete it, until ",
		lost:   []string{"lost: the service account and its roles, if Google Cloud does not let you undelete it"},
		before: []string{"before: nothing can show this in advance"},
		undo:   []string{"undo: | gcloud iam service-accounts undelete <unique-id>"},
		ahead:  []string{`note: before the run, write down the "uniqueId" that this shows. It is the number that the undo needs:` + describe},
		notes: []string{
			"note: Google Cloud says that the undo does not always work, so do it as soon as you can",
			"note: after the run, the number still stands behind the name of the deleted account in every allow policy that has it, and in the audit logs, in the entry for DeleteServiceAccount",
			"note: if this finds an account after the run, a new one has taken the name, and has to be deleted before the undo. Ask with the email address, because the number belongs to the old account:" + describe,
			"note: a role that somebody took away from the deleted account in the meantime does not come back",
		},
	}
}

func TestExpectedAnswersForAServiceAccount(t *testing.T) {
	account := serviceAccount()
	for _, test := range []expected{
		{account.command, "", 3, account.first + "30 days after you run it", account.rows(false, "")},
		{account.command + " --quiet --project main", "", 3, account.first + "30 days after you run it", account.rows(false, " --project main")},
	} {
		test.check(t)
	}
	account.after = []string{"after: nothing can show this any more"}
	expected{account.command, "2h", 3, account.first + "2027-01-25 03:10 +09:00 (29 days 22 hours left)", account.rows(true, "")}.check(t)
	over := []string{"lost: the service account and its roles"}
	atTheEnd{account.command, "2026-11-26", 3, account.first, account.rows(true, ""), over}.check(t)
}

func storedObject() cloudCase {
	return cloudCase{
		command: "gcloud storage rm gs://photos/2026/a.jpg", first: "IF soft delete was on for the bucket, until at least ",
		lost:   []string{"lost: the object, if soft delete and Object Versioning were both off"},
		before: []string{`before: is the time in "soft_delete_policy" above 0? | gcloud storage buckets describe gs://photos`},
		after:  []string{"after: is the object in the list, deleted at the time of this run? An older one is not what you want back | gcloud storage ls --soft-deleted --exhaustive --full gs://photos/2026/a.jpg"},
		undo:   []string{"undo: | gcloud storage restore gs://photos/2026/a.jpg"},
		ahead:  []string{`note: "soft_delete_policy" in the check before the run also shows how long, which is 7 days unless somebody changed it`},
		notes: []string{
			withVersioning + " | gcloud storage buckets describe gs://photos",
			olderVersions + " | gcloud storage ls --all-versions gs://photos/2026/a.jpg",
			"note: the undo brings back the version that was deleted last, and overwrites an object that has the name by then",
			"note: if the undo finds nothing but the check after the run lists the object, add a # sign and the generation number from the list to the object in the undo, all in single quotes",
			"note: the object comes back with a new generation number, in the Standard storage class and with the default access list of the bucket instead of its own",
			`note: to keep its own access list, add "--preserve-acl" to the undo. You need OWNER access to the object for that`,
			"note: pausing hard deletions for the bucket gives more time. Bring the object back before they are resumed",
			"note: a lifecycle rule of the bucket can delete the object again after the undo",
			"note: if the bucket was deleted too, it has to be restored before the object",
			"note: if the project is deleted too, the time can be shorter",
		},
	}
}

const (
	withVersioning = `note: with Object Versioning on, the object became an older version instead. The undo then finds nothing, or brings back an even earlier one, also when the check after the run lists it. "versioning_enabled" in this shows whether it is on:`
	olderVersions  = "note: with Object Versioning on, copy the older version over the object, with its number after a # sign. This shows the versions and their numbers:"
)

func TestExpectedAnswersForAnObjectOfCloudStorage(t *testing.T) {
	object := storedObject()
	for _, test := range []expected{
		{object.command, "", 3, object.first + "3 days after you run it", object.rows(false, "")},
		{object.command + " --continue-on-error --project main", "", 3, object.first + "3 days after you run it", object.rows(false, " --project main")},
		{object.command + " -c", "2h", 3, object.first + "2026-12-29 03:10 +09:00 (2 days 22 hours left)", object.rows(true, "")},
	} {
		test.check(t)
	}
	// Two objects have the same answer, each with its own commands.
	r := call(object.command + " gs://photos/b.jpg").runBoth(t)
	for _, step := range []string{"gcloud storage restore gs://photos/2026/a.jpg\n", "gcloud storage restore gs://photos/b.jpg\n"} {
		if r.code != 3 || !strings.Contains(r.stdout, step) {
			t.Errorf("two objects: got %d without %q\n%s", r.code, step, r.stdout)
		}
	}
}

const (
	destroyVersion = "gcloud kms keys versions destroy 1"
	ofTheKey       = " --key web --keyring prod --location global"
)

func keyVersion() cloudCase {
	const place = " --keyring prod --location global"
	const describe = " | gcloud kms keys versions describe 1 --key web" + place
	return cloudCase{
		command: destroyVersion + ofTheKey, first: "IF the key is not for imported versions only, until at least ",
		lost: []string{
			"lost: data of services that use the key, if they go without it for too long",
			"lost: the version and everything encrypted with it, if the key is for imported versions only and has no waiting time",
		},
		before: []string{`before: is "importOnly" missing or false? | gcloud kms keys describe web` + place},
		after:  []string{`after: is "state" "DESTROY_SCHEDULED"?` + describe},
		undo: []string{
			"undo: | gcloud kms keys versions restore 1 --key web" + place,
			"undo: | gcloud kms keys versions enable 1 --key web" + place,
		},
		ahead: []string{`note: "destroyScheduledDuration" in the check before the run shows how long the version waits. That is 30 days unless the key was made with another time`},
		notes: []string{
			"note: until both steps of the undo are done, nothing can be encrypted or decrypted with the version, so do it as soon as you can",
			`note: "destroyTime" in this is the exact end:` + describe,
			"note: if the version was disabled before the run, leave out the second step",
		},
	}
}

func TestExpectedAnswersForAKeyVersion(t *testing.T) {
	version := keyVersion()
	for _, test := range []expected{
		{version.command, "", 3, version.first + "1 day after you run it", version.rows(false, "")},
		{version.command + " --account=ci", "", 3, version.first + "1 day after you run it", version.rows(false, " --account ci")},
		{version.command + " -q", "2h", 3, version.first + "2026-12-27 03:10 +09:00 (22 hours left)", version.rows(true, "")},
	} {
		test.check(t)
	}
}

const deleteInstance = "gcloud sql instances delete orders"

// sqlInstance is the case with a final backup in the command, or without one.
func sqlInstance(asksForBackup bool) cloudCase {
	const list = " | gcloud sql backups list"
	instance := cloudCase{
		command: deleteInstance, first: "IF the instance was set to make a final backup, until at least ",
		lost: []string{
			sqlAlwaysLost,
			"lost: the instance and its data, if no backup is left",
		},
		before: []string{`before: is a final backup on in "finalBackupConfig"? | gcloud sql instances describe orders`},
		after:  []string{"after: is there a final backup of the instance, and did it succeed?" + list},
		undo:   []string{"undo: | gcloud sql backups restore <backup-name> --restore-instance <new-instance>"},
		ahead:  []string{`note: "retentionDays" in the check before the run is the number of days, which is 30 unless somebody changed it`},
		notes: []string{
			"note: the undo needs the name of the backup from the list, and not its ID. Only an enhanced backup needs its ID",
			"note: the undo overwrites everything in an instance that has the name you give. Take a new name, or the old one only while this finds nothing: | gcloud sql instances describe orders",
			"note: somebody can delete the backup or shorten its time at any moment. This shows the backups that are left:" + list,
			"note: if there is no backup, ask Google Cloud Customer Care within 4 days of the run. That is a chance and no promise",
			"note: somebody can also give the final backup more time",
			sqlOtherBackups, sqlEnhanced, sqlKey, sqlReplica,
		},
	}
	if asksForBackup {
		instance.command, instance.first = deleteInstance+" --enable-final-backup", "IF the final backup worked, until "
		instance.before = nil
		instance.ahead = []string{"note: if the instance has a setting of its own for final backups, the command works only when it fits that setting"}
	}
	return instance
}

const (
	sqlAlwaysLost   = "lost: its IP address, its database flags, its backup settings, and its earlier backups unless it was set to keep them"
	sqlOtherBackups = "note: an instance can also be set to keep its other backups. This shows them: | gcloud sql backups list"
	sqlReplica      = "note: a replica has no backups of its own. Those of its primary instance have its data"
	sqlEnhanced     = `note: an instance with enhanced backups keeps them in a backup vault, which can be in another project, and this list may not have them. Look for them under Backup and DR in that project`
	sqlKey          = "note: if the instance had a key of its own in Cloud KMS, keep every version of that key. Without it the backups are lost too"
	sqlOver         = "lost: the instance and its data, unless another backup was kept or the final one got more time"
)

func TestExpectedAnswersForASQLInstance(t *testing.T) {
	const place = " --project main"
	plain, withBackup := sqlInstance(false), sqlInstance(true)
	for _, test := range []expected{
		{plain.command, "", 3, plain.first + "1 day after you run it", plain.rows(false, "")},
		{plain.command + " --async -q" + place, "", 3, plain.first + "1 day after you run it", plain.rows(false, place)},
		{plain.command, "2h", 3, plain.first + "2026-12-27 03:10 +09:00 (22 hours left)", plain.rows(true, "")},
		// Without the backup, its number of days says nothing.
		{plain.command + " --final-backup-retention-days 90", "", 3, plain.first + "1 day after you run it", plain.rows(false, "")},
		{withBackup.command, "", 3, withBackup.first + "30 days after you run it", withBackup.rows(false, "")},
		{withBackup.command + " --final-backup-retention-days=7" + place, "", 3, withBackup.first + "7 days after you run it", withBackup.rows(false, place)},
		{withBackup.command + " --final-backup-description last", "2h", 3, withBackup.first + "2027-01-25 03:10 +09:00 (29 days 22 hours left)", withBackup.rows(true, "")},
	} {
		test.check(t)
	}
	over := []string{sqlAlwaysLost, sqlOver, sqlOtherBackups, sqlEnhanced, sqlKey, sqlReplica}
	atTheEnd{withBackup.command, "2026-11-26", 3, withBackup.first, withBackup.rows(true, ""), over}.check(t)
	atTheEnd{withBackup.command + " --final-backup-retention-days 1", "2026-12-25", 3, withBackup.first, withBackup.rows(true, ""), over}.check(t)
	atTheEnd{withBackup.command + " --final-backup-retention-days 365", "2025-12-26", 3, withBackup.first, withBackup.rows(true, ""), over}.check(t)
}

const (
	deleteTable   = "bq rm -f -t shop.orders"
	deleteDataset = "bq rm -r -f shop"

	bqSupport = "note: in the 7 days after that, Google Cloud Customer Care can perhaps still help to restore "
)

func bigQueryTable(before string) cloudCase {
	return cloudCase{
		command: deleteTable, first: "IF it was a standard table, not a view or an external table, until at least ",
		lost: []string{
			"lost: its permissions, its tags and its partitioning",
			"lost: all of it, if it was a view, a materialized view, an external table or an Iceberg table",
		},
		before: []string{
			`before: is "type" "TABLE", and is there no "biglakeConfiguration"? A view, a materialized view, an external table and an Iceberg table cannot be restored | bq` + before + " show --format=prettyjson shop.orders",
		},
		after: []string{"after: nothing can show this any more"},
		undo:  []string{"undo: | bq" + before + " cp --no_clobber shop.orders@<time-before> <new-table>"},
		ahead: []string{`note: "maxTimeTravelHours" of its dataset is the time in hours. That is 168, which are 7 days, unless somebody changed it`},
		notes: []string{
			"note: the time in the undo is in milliseconds since 1970, and the table has to be there at that time",
			"note: the new table can have the old name, as long as no table has it",
			"note: if the table had row-level access policies, only somebody with a special right can restore it",
			"note: if the dataset deletes its tables after a set time, it deletes the new table too, unless that one gets a time of its own",
			"note: if its dataset was deleted too, first try to bring back the whole dataset. A new dataset with the same name ends that way",
			"note: a dataset in AWS or Azure keeps nothing for this undo, so its tables cannot be restored",
			"note: rows that were streamed into the table in the 90 minutes before the run can be missing from the new table",
			`note: if the table had a key of its own in Cloud KMS, give the undo the same key with "--destination_kms_key". Without it the new table can get the default encryption`,
		},
	}
}

func bigQueryDataset(before string) cloudCase {
	show := " | bq" + before + " show --format=prettyjson shop"
	return cloudCase{
		command: deleteDataset, first: "IF it was an ordinary dataset, not a linked one or one in AWS or Azure, until at least ",
		lost: []string{
			datasetLinks,
			"lost: all of it, if it was a dataset in AWS or Azure. A linked dataset has to be subscribed to again",
			"lost: the dataset as a whole, if a new dataset has its name",
		},
		before: []string{`before: is "type" "DEFAULT", and is "location" not one of AWS or Azure?` + show},
		after:  []string{"after: does this say that there is no such dataset?" + show},
		undo:   []string{`undo: run the SQL statement "UNDROP SCHEMA" with the name of the dataset, in the location where the dataset was`},
		ahead:  []string{`note: before the run, "maxTimeTravelHours" in this is the time in hours. That is 168, which are 7 days, unless somebody changed it:` + show},
		notes: []string{
			"note: if this finds a dataset after the run, a new one has the name, and the old one cannot be restored as a whole any more:" + show,
			"note: if a new dataset had the name and was deleted too, the undo brings back that one. Perhaps single tables of the old one can still be recovered",
			"note: after the undo, authorize its views, datasets and routines again and refresh its materialized views. Tables with change data capture do not go on by themselves",
			"note: the undo is a preview feature, which may have limited support",
			"note: a restored dataset cannot be deleted again for 7 days",
		},
	}
}

const datasetLinks = "lost: its tags, and the links that other projects have to it as a linked dataset. They have to subscribe again"

func TestExpectedAnswersForBigQuery(t *testing.T) {
	const place = " --location EU --project_id main"
	for _, test := range []struct {
		of     func(place string) cloudCase
		placed string // the same command with a place
	}{
		{bigQueryTable, "bq --location=EU --project_id main rm --table --force shop.orders"},
		{bigQueryDataset, "bq --location EU --project_id=main rm --recursive --dataset shop"},
	} {
		c := test.of("")
		for _, moment := range []expected{
			{c.command, "", 3, c.first + "2 days after you run it", c.rows(false, "")},
			{test.placed, "", 3, c.first + "2 days after you run it", test.of(place).rows(false, "")},
			{c.command, "2h", 3, c.first + "2026-12-28 03:10 +09:00 (1 day 22 hours left)", c.rows(true, "")},
		} {
			moment.check(t)
		}
	}
	dataset := bigQueryDataset("")
	expected{"bq rm -d shop", "", 3, dataset.first + "2 days after you run it", dataset.rows(false, "")}.check(t)
	inProject := call("bq rm -t my-project:shop.orders").runBoth(t)
	if inProject.code != 3 || !strings.Contains(inProject.stdout, "bq cp --no_clobber my-project:shop.orders@<time-before> <new-table>\n") {
		t.Errorf("a table with its project: got %d\n%s", inProject.code, inProject.stdout)
	}
}

// Only the shortest period is certain. Up to the longest one, the answer is not
// known.
func TestBothEndsOfTheGoogleCloudPeriods(t *testing.T) {
	const mayBeOver = "DON'T KNOW it may be over, or last until "
	object, version := storedObject(), keyVersion()
	for _, test := range []struct {
		cloudCase
		shortest string // the day of the run whose shortest period ends now
		lastEnds string // the longest end of that run
		lastDay  string // the day of the run whose longest period ends now
		over     []string
	}{
		{object, "2026-12-23", "2027-03-23", "2026-09-27", []string{
			"lost: the object, unless Object Versioning was on or hard deletions were paused", object.notes[0], object.notes[1],
			"note: if hard deletions were paused for the bucket, the object can still be there, and can be restored until they are resumed. This shows it: | gcloud storage ls --soft-deleted --exhaustive --full gs://photos/2026/a.jpg",
		}},
		{version, "2026-12-25", "2027-04-24", "2026-08-28", []string{
			version.lost[0], "lost: the version and everything encrypted with it",
			"note: an imported version can be imported again, if you still have its key material",
		}},
		{sqlInstance(false), "2026-12-25", "2036-12-25", "2016-12-25", []string{sqlAlwaysLost, sqlOver, sqlOtherBackups, sqlEnhanced, sqlKey, sqlReplica}},
		{bigQueryTable(""), "2026-12-24", "2026-12-31", "2026-12-19", []string{bigQueryTable("").lost[0], "lost: the table", bqSupport + "it"}},
		{bigQueryDataset(""), "2026-12-24", "2026-12-31", "2026-12-19", []string{datasetLinks, "lost: the dataset and everything in it", bqSupport + "single tables of it"}},
	} {
		stillPossible := append(slices.Clone(test.undo), notOnARealAccount)
		for _, moment := range []expected{
			{test.command, test.shortest + "T05:10:01", 3, test.first + "2026-12-26 05:10 +09:00 (less than 1 minute left)", test.rows(true, "")},
			{test.command, test.shortest + "T05:10:00", 5, mayBeOver + test.lastEnds + " 05:10 +09:00", stillPossible},
			{test.command, test.shortest + "T05:09:59", 5, mayBeOver + test.lastEnds + " 05:09 +09:00", stillPossible},
			{test.command, test.lastDay + "T05:10:01", 5, mayBeOver + "2026-12-26 05:10 +09:00", stillPossible},
			{test.command, test.lastDay + "T05:10:00", 4, "NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)", test.over},
			{test.command, test.lastDay + "T05:09:59", 4, "NO the time to undo it ended 2026-12-26 05:09 +09:00 (just now)", test.over},
		} {
			moment.check(t)
		}
	}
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
		"gcloud beta projects delete my-project":  `no rule for "gcloud beta projects delete my-project"`,
		"gcloud --quiet projects delete a":        `the option --quiet is not in any rule for "gcloud"`,

		"gcloud secrets delete projects/a/locations/b/secrets/c": `"projects/a/locations/b/secrets/c" is not the kind of name this command needs`,
		"gcloud secrets delete db --flags-file=x":                notInRule("--flags-file", "gcloud secrets delete"),
		"gcloud secrets versions destroy 1 --secret db":          `no rule for "gcloud secrets versions destroy 1"`,

		"gcloud iam service-accounts delete":             "the command names no service account",
		"gcloud iam service-accounts delete a b":         `"b" is not expected after "gcloud iam service-accounts delete a"`,
		"gcloud iam service-accounts keys delete a":      `no rule for "gcloud iam service-accounts keys delete"`,
		deleteAccount + " --iam-account=x":               notInRule("--iam-account", "gcloud iam service-accounts delete"),
		"gcloud storage rm":                              "the command names no Cloud Storage object",
		"gcloud storage rm gs://photos":                  `"gs://photos" is not the kind of name this command needs`,
		"gcloud storage rm -r gs://photos":               notInRule("-r", "gcloud storage rm"),
		"gcloud storage rm --recursive gs://photos/a":    notInRule("--recursive", "gcloud storage rm"),
		"gcloud storage rm --all-versions gs://photos/a": notInRule("--all-versions", "gcloud storage rm"),
		"gcloud storage rm -a gs://photos/a":             notInRule("-a", "gcloud storage rm"),
		"gcloud storage rm --read-paths-from-stdin -c":   notInRule("--read-paths-from-stdin", "gcloud storage rm"),
		"gcloud storage rm 'gs://photos/*'":              `the rule does not cover "gs://photos/*"`,
		"gcloud storage rm 'gs://photos/a?.jpg'":         `the rule does not cover "gs://photos/a?.jpg"`,
		"gcloud storage rm 'gs://photos/[ab].jpg'":       `the rule does not cover "gs://photos/[ab].jpg"`,
		"gcloud storage rm 'gs://photos/a.jpg#1234'":     `the rule does not cover "gs://photos/a.jpg#1234"`,
		"gcloud storage rm gs://photos/a $MORE":          "$MORE has no quotes and could add options",
		"gcloud storage buckets delete gs://a":           `no rule for "gcloud storage buckets delete gs://a"`,

		destroyVersion:                                   `the rule does not cover "1"`,
		destroyVersion + " --key web":                    `the rule does not cover "1"`,
		destroyVersion + " --key web --keyring prod":     `the rule does not cover "1"`,
		destroyVersion + " --keyring prod --location eu": `the rule does not cover "1"`,
		destroyVersion + ofTheKey + " --key other":       "--key is given twice",
		"gcloud kms keys versions destroy projects/a/locations/b/keyRings/c/cryptoKeys/d/cryptoKeyVersions/1": `"projects/a/locations/b/keyRings/c/crypto..." is not the kind of name this command needs`,

		"gcloud sql instances delete":                                                          "the command names no Cloud SQL instance",
		deleteInstance + " --no-enable-final-backup":                                           notInRule("--no-enable-final-backup", "gcloud sql instances delete"),
		deleteInstance + " --enable-final-backup --final-backup-expiry-time=2027-01-01T00:00Z": notInRule("--final-backup-expiry-time", "gcloud sql instances delete"),
		deleteInstance + " $FLAGS":                                                             "$FLAGS has no quotes and could add options",
		deleteInstance + " --enable-final-backup --final-backup-retention-days 0":              `"0" is not a value that --final-backup-retention-days accepts`,
		deleteInstance + " --enable-final-backup --final-backup-retention-days 366":            `"366" is not a value that --final-backup-retention-days accepts`,

		"bq rm":                             `the command names no BigQuery table or dataset`,
		"bq rm shop.orders":                 `the rule does not cover "shop.orders"`,
		"bq rm -f shop":                     `the rule does not cover "shop"`,
		"bq rm -t -r shop":                  `the rule does not cover "shop"`,
		"bq rm -t -d shop":                  `the rule does not cover "shop"`,
		"bq rm -rf shop":                    notInRule("-rf", "bq rm"),
		"bq rm --table=true shop.orders":    notInRule("--table=true", "bq rm"),
		"bq rm --force=false -t shop.a":     notInRule("--force=false", "bq rm"),
		"bq rm --notable -r shop":           notInRule("--notable", "bq rm"),
		`bq rm -t "$TABLE"`:                 `"$TABLE" stands alone and could be an option`,
		`gcloud sql instances delete "$DB"`: `"$DB" stands alone and could be an option`,
		"bq rm -m shop.model":               notInRule("-m", "bq rm"),
		"bq rm --routine shop.f":            notInRule("--routine", "bq rm"),
		"bq rm -t 'shop.orders$20261226'":   `the rule does not cover "shop.orders$20261226"`,
		"bq rm -t shop.orders shop.old":     `"shop.old" is not expected after "bq rm -t shop.orders"`,
		"bq --dataset_id shop rm -t orders": `the option --dataset_id is not in any rule for "bq"`,
		"bq --apilog x rm -t shop.orders":   `the option --apilog is not in any rule for "bq"`,
		"bq rm --project_id main -t shop.a": notInRule("--project_id", "bq rm"),
		"bq query 'DROP TABLE shop.orders'": `no rule for "bq query"`,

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
		"gcloud projects delete $P":                                   "undo: | gcloud projects undelete <project>",
		`gcloud projects delete "$P"`:                                 "undo: | gcloud projects undelete <project>",
		`gcloud iam service-accounts delete "$A"`:                     "undo: | gcloud iam service-accounts undelete <unique-id>",
		`gcloud storage rm "gs://$B/a.jpg"`:                           "undo: | gcloud storage restore <object>",
		`gcloud storage rm "gs://photos/$NAME"`:                       "undo: | gcloud storage restore <object>",
		`gcloud kms keys versions destroy "$V"` + ofTheKey:            "undo: | gcloud kms keys versions restore <version> --key web --keyring prod --location global",
		destroyVersion + ` --key "$K" --keyring prod --location "$L"`: "undo: | gcloud kms keys versions enable 1 --key <key> --keyring prod --location <location>",
		`gcloud sql instances delete "db-$NAME"`:                      "undo: | gcloud sql backups restore <backup-name> --restore-instance <new-instance>",
		`bq rm -t "shop.$TABLE"`:                                      "undo: | bq cp --no_clobber <table>@<time-before> <new-table>",
		`bq --project_id "$P" rm -t shop.orders`:                      "undo: | bq --project_id <project> cp --no_clobber shop.orders@<time-before> <new-table>",
		`az keyvault delete --name "$V"`:                              "undo: | az keyvault recover --name <vault>",
		`az keyvault secret delete --vault-name "$V" --name db`:       "undo: | az keyvault secret recover --vault-name <vault> --name db",
		`az keyvault secret delete --vault-name prod -n "$S"`:         "undo: | az keyvault secret recover --vault-name prod --name <secret>",
		`az keyvault delete --name prod --subscription "$OTHER"`:      "undo: | az keyvault recover --name prod --subscription <subscription>",
	} {
		r := call(command).runBoth(t)
		rows := strings.Join(rowsOf(t, call(command, "--json").run(t).stdout), "\n") + "\n"
		if r.code != 3 || !strings.Contains(rows, step+"\n") {
			t.Errorf("%s: got %d %q", command, r.code, rows)
		}
	}
}
