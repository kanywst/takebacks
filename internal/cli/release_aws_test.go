package cli

import (
	"slices"
	"strings"
	"testing"
)

// atTheEnd has the first lines just before the end of a period, at the end and
// just after it. The moment is the time of day at which the period ran out.
type atTheEnd struct {
	command, day string // the day on which it ran
	code         int
	before       string // the start of the first line while there is time
	rows, over   []string
}

func (e atTheEnd) check(t *testing.T) {
	t.Helper()
	const ended = "NO the time to undo it ended 2026-12-26 05:"
	for _, test := range []expected{
		{e.command, e.day + "T05:10:01", e.code, e.before + "2026-12-26 05:10 +09:00 (less than 1 minute left)", e.rows},
		{e.command, e.day + "T05:10:00", 4, ended + "10 +09:00 (just now)", e.over},
		{e.command, e.day + "T05:09:59", 4, ended + "09 +09:00 (just now)", e.over},
	} {
		test.check(t)
	}
}

func TestExpectedAnswersForSecretsManager(t *testing.T) {
	const (
		command   = "aws secretsmanager delete-secret --secret-id "
		lost      = "lost: the secret and all its versions"
		ofReplica = "note: a replica in another Region is deleted at once, so do not count on the time for one"
	)
	rows := func(secret string) []string {
		return []string{
			"undo: | aws secretsmanager restore-secret --secret-id " + secret,
			"note: until it is restored, nobody can read the secret",
			`note: "DeletedDate" stands in this as long as the secret is scheduled for deletion: | aws secretsmanager describe-secret --secret-id ` + secret,
			ofReplica,
			notOnARealAccount,
		}
	}
	forced := []string{lost}
	for _, test := range []expected{
		{command + "db", "", 0, "UNTIL 30 days after you run it", rows("db")},
		{command + "prod/db --no-force-delete-without-recovery", "", 0, "UNTIL 30 days after you run it", rows("prod/db")},
		{command + "db --recovery-window-in-days 7", "", 0, "UNTIL 7 days after you run it", rows("db")},
		{command + "db", "2h", 0, "UNTIL 2027-01-25 03:10 +09:00 (29 days 22 hours left)", rows("db")},
		{command + "db --region eu-west-1", "", 0, "UNTIL 30 days after you run it", rows("db --region eu-west-1")},
		{command + "db --force-delete-without-recovery", "", 4, isDocumented, forced},
		{command + "db --force-delete-without-recovery", "2h", 4, isDocumented, forced},
		{command + "db --force-delete-without-recovery --no-force-delete-without-recovery", "", 4, isDocumented, forced},
		{command + "db --no-force-delete-without-recovery --force-delete-without-recovery", "", 4, isDocumented, forced},
		{command + "db --force-delete-without-recovery --recovery-window-in-days 7", "", 4, isDocumented, forced},
	} {
		test.check(t)
	}
	over := []string{lost, ofReplica}
	atTheEnd{command + "db", "2026-11-26", 0, "UNTIL ", rows("db"), over}.check(t)
	atTheEnd{command + "db --recovery-window-in-days=7", "2026-12-19", 0, "UNTIL ", rows("db"), over}.check(t)
}

func TestExpectedAnswersForS3Rb(t *testing.T) {
	const name = "note: unless the name of the bucket is in the namespace of your account, somebody else can take it, and then gets the requests that are still sent to it"
	for _, test := range []expected{
		{"aws s3 rb s3://my-bucket", "", 4, isDocumented, []string{"lost: the bucket", name}},
		{"aws s3 rb s3://my-bucket --force", "2h", 4, isDocumented, []string{
			"lost: the bucket and every object in it", name,
			"note: a bucket with versioning is not deleted, and its old versions stay. Its objects are then a case of their own",
		}},
	} {
		test.check(t)
	}
}

// tableRows are those of aws dynamodb delete-table until its time is over, with
// the place at the end of the commands.
func tableRows(ranGiven bool, place string) []string {
	rows := []string{
		"lost: " + tableSettings,
		"lost: the table and all its items, if point-in-time recovery was off",
	}
	if !ranGiven {
		rows = append(rows, `before: is "PointInTimeRecoveryStatus" "ENABLED"? | aws dynamodb describe-continuous-backups --table-name orders`+place)
	}
	rows = append(
		rows,
		`after: is there a backup of your table from the time of the run, with "BackupStatus" "AVAILABLE"? | aws dynamodb list-backups --backup-type SYSTEM`+place,
		"undo: | aws dynamodb restore-table-from-backup --target-table-name orders --backup-arn <backup-arn>"+place,
	)
	if !ranGiven {
		rows = append(rows, `note: "ContinuousBackupsStatus" is always "ENABLED" and does not count`)
	}
	return append(
		rows,
		`note: "BackupArn" in the list of backups is the ARN for the undo`,
		"note: if the table was encrypted with a KMS key of your own, the undo needs that key",
		"note: a replica of a global table comes back as a table of its own",
		notOnARealAccount,
	)
}

const tableSettings = "settings that a restore does not bring back: auto scaling, IAM policies, alarms, tags, streams, time to live, table class, deletion protection and point-in-time recovery"

func TestExpectedAnswersForDynamoDB(t *testing.T) {
	const (
		command = "aws dynamodb delete-table --table-name orders"
		first   = "IF point-in-time recovery was on, until "
	)
	for _, test := range []expected{
		{command, "", 3, first + "35 days after you run it", tableRows(false, "")},
		// AC2.6.6
		{command + placed, "2h", 3, first + "2027-01-30 03:10 +09:00 (34 days 22 hours left)", tableRows(true, placed)},
		{command + placed, "", 3, first + "35 days after you run it", tableRows(false, placed)},
	} {
		test.check(t)
	}
	over := []string{"lost: " + tableSettings, "lost: the table and all its items"}
	atTheEnd{command, "2026-11-21", 3, first, tableRows(true, ""), over}.check(t)
}

const (
	placed    = " --region eu-west-1 --profile prod"
	rdsDelete = "aws rds delete-db-instance --db-instance-identifier orders"
	withFinal = rdsDelete + " --final-db-snapshot-identifier last"
	withSkip  = rdsDelete + " --skip-final-snapshot"
	keep      = " --no-delete-automated-backups"
	doNotKeep = " --delete-automated-backups"

	withDefaults = "note: the undo makes a new instance with the default network, security group and parameter group, unless you name others"
	needsTheKey  = "note: if the instance was encrypted with a KMS key of your own, the undo needs that key"
	password     = "lost: its master password, if RDS kept it in Secrets Manager"
	replicas     = "lost: the link to its read replicas"
	promoted     = "note: its read replicas become instances of their own. A PostgreSQL one in another Region has to be promoted by hand"
	forSnapshot  = "note: some instances need more options in the undo, for example with magnetic storage or Oracle TDE"
	forTime      = "note: some instances need more options in the undo, for example Db2 with your own licence"
	inTheRegion  = "note: automated backups that were replicated to another Region are still there"
)

// snapshotRows are those of a deletion with a final snapshot.
func snapshotRows(place string, lost, more []string) []string {
	return append(append(
		lost,
		"undo: | aws rds restore-db-instance-from-db-snapshot --db-instance-identifier orders --db-snapshot-identifier last"+place,
		`note: the snapshot is complete when this says "available": | aws rds describe-db-snapshots --db-snapshot-identifier last`+place,
		promoted, withDefaults, needsTheKey, forSnapshot,
	), append(more, notOnARealAccount)...)
}

// keptRows are those of a deletion that keeps only the automated backups.
func keptRows(ranGiven bool) []string {
	rows := []string{
		"lost: some of its settings",
		password,
		replicas,
		"lost: the changes of its last minutes, if no backup has them yet",
		"lost: all data of the instance, if automated backups were off",
	}
	if !ranGiven {
		rows = append(rows, `before: is "BackupRetentionPeriod" above 0, and is "LatestRestorableTime" only a few minutes ago? | aws rds describe-db-instances --db-instance-identifier orders`)
	}
	return append(
		rows,
		`after: is your instance in the list as "retained", with a "LatestTime" shortly before the run? | aws rds describe-db-instance-automated-backups`,
		"undo: | aws rds restore-db-instance-to-point-in-time --source-dbi-resource-id <resource-id> --target-db-instance-identifier orders --use-latest-restorable-time",
		"note: kept backups expire after a while. This shows the resource ID for the undo, and the times that can still be restored: | aws rds describe-db-instance-automated-backups",
		"note: the kept backups do not say which parameter and option groups it used",
		promoted, withDefaults, needsTheKey, forTime,
		"note: an Aurora instance keeps its data in the cluster, and this undo is not for it",
		notOnARealAccount,
	)
}

func TestExpectedAnswersForRDS(t *testing.T) {
	const (
		settings    = "IF you can do without some of its settings"
		backups     = "IF you can do without its automated backups"
		backupsOn   = "IF automated backups were on"
		lostSetting = "lost: some of its settings"
		lostBackups = "lost: its automated backups"
	)
	nothing := []string{
		"lost: all data of the instance and its automated backups, unless a recovery happens to work",
		replicas,
		"note: contact AWS Support at once, because a recovery is possible only for a limited time, if at all",
		"note: a manual snapshot that was taken earlier is still there. Is there one of your instance? | aws rds describe-db-snapshots --snapshot-type manual",
		"note: a snapshot of AWS Backup is not in that list. Is there one of your instance in this one? | aws rds describe-db-snapshots --snapshot-type awsbackup",
		promoted,
		inTheRegion,
		"note: an Aurora instance keeps its data in the cluster",
	}
	final := func(place string) []string {
		return snapshotRows(place, []string{lostBackups, lostSetting, password, replicas}, []string{inTheRegion})
	}
	for _, test := range []expected{
		{withSkip, "", 4, onlyChance, nothing},
		{withSkip, "2h", 4, onlyChance, nothing},
		{withSkip + doNotKeep, "", 4, onlyChance, nothing},
		{`aws rds delete-db-instance --db-instance-identifier "$DB" --skip-final-snapshot`, "", 4, onlyChance, nothing}, // AC2.6.5
		{withSkip + keep, "", 3, backupsOn, keptRows(false)},
		{withSkip + keep, "400d", 3, backupsOn, keptRows(true)},
		{withFinal, "", 3, backups, final("")},
		{withFinal + placed, "400d", 3, backups, final(placed)},
		{withFinal + " --no-skip-final-snapshot" + doNotKeep, "", 3, backups, final("")},
		{withFinal + keep, "", 3, settings, snapshotRows("", []string{lostSetting, password, replicas}, nil)},

		// Two opposite switches, in both orders.
		{rdsDelete + " --skip-final-snapshot --no-skip-final-snapshot", "", 4, onlyChance, nothing},
		{rdsDelete + " --no-skip-final-snapshot --skip-final-snapshot", "", 4, onlyChance, nothing},
		{withSkip + keep + doNotKeep, "", 4, onlyChance, nothing},
		{withSkip + doNotKeep + keep, "", 4, onlyChance, nothing},
		{withFinal + keep + doNotKeep, "", 3, backups, final("")},
		{withFinal + doNotKeep + keep, "", 3, backups, final("")},
	} {
		test.check(t)
	}
}

func TestExpectedAnswersForEC2(t *testing.T) {
	rows := []string{
		"lost: the instance, its memory and its instance store data",
		"lost: the EBS volumes that are set to go with it, unless a Recycle Bin rule covered them",
		"lost: its public IP address, unless it is an Elastic IP address",
		"note: a volume that is not set to go with the instance is still there",
		`note: this shows the volumes that a Recycle Bin rule has kept. One can be restored only until its "RecycleBinExitTime": | aws ec2 list-volumes-in-recycle-bin`,
		"note: when the instance is not shut down properly, as with --skip-os-shutdown, data that was not written yet can be missing on every volume",
	}
	for _, command := range []string{
		"", " --force", " --no-force", " --skip-os-shutdown", " --no-skip-os-shutdown", " --force --skip-os-shutdown",
	} {
		expected{"aws ec2 terminate-instances --instance-ids i-1234567890abcdef0" + command, "", 4, isDocumented, rows}.check(t)
	}
	expected{"aws ec2 terminate-instances --instance-ids i-1", "2h", 4, isDocumented, rows}.check(t)
}

const (
	deleteVolume   = "aws ec2 delete-volume --volume-id vol-1"
	deleteSnapshot = "aws ec2 delete-snapshot --snapshot-id snap-1"
	deregister     = "aws ec2 deregister-image --image-id ami-1"
	withSnapshots  = deregister + " --delete-associated-snapshots"

	aRuleWorks  = `note: a rule works only if "Status" is "available" in this. With "ResourceTags", it covers only what has one of these tags. It never covers what has one of the "ExcludeResourceTags": | aws rbin get-rule --identifier <rule-id>`
	noRight     = "note: by default, users have no right to see or restore what is in the Recycle Bin"
	stillToGo   = `with a "RecycleBinExitTime" that is still to come? | aws ec2 list-`
	exactEnd    = `note: "RecycleBinExitTime" in this is the exact end`
	fromEBS     = "note: only an image that is made of EBS snapshots can be restored"
	ofService   = "that another AWS service made may no longer be managed by it after the undo"
	archivedToo = "note: if its snapshots are archived, they have to be restored from the archive tier as well, and the image may have to be enabled again"
	sharedOne   = "note: if it is shared with other accounts, they cannot use it until it is restored"
)

// recycled is a thing that a rule of the Recycle Bin can keep.
type recycled struct {
	command, first string
	before         []string // the checks before the run
	lost           string
	notCovered     string // what follows the loss when no rule covered it
	after, undo    []string
	notes          []string
}

func (r recycled) rows(ranGiven bool, place string) []string {
	rows := []string{"lost: " + r.lost + r.notCovered}
	if !ranGiven {
		for _, check := range r.before {
			rows = append(rows, check+place)
		}
	}
	for _, line := range slices.Concat(r.after, r.undo) {
		rows = append(rows, line+place)
	}
	if !ranGiven {
		rows = append(rows, aRuleWorks+place)
	}
	for _, note := range r.notes {
		if strings.Contains(note, " | ") {
			note += place
		}
		rows = append(rows, note)
	}
	return append(rows, notOnARealAccount)
}

func recycledVolume() recycled {
	return recycled{
		command: deleteVolume, first: "IF a Recycle Bin rule covered the volume, until at least ",
		before: []string{"before: is there a rule that covers this volume? | aws rbin list-rules --resource-type EBS_VOLUME"},
		lost:   "the volume and its data", notCovered: ", if no Recycle Bin rule covered it",
		after: []string{"after: is the volume in the list, " + stillToGo + "volumes-in-recycle-bin --volume-ids vol-1"},
		undo:  []string{"undo: | aws ec2 restore-volume-from-recycle-bin --volume-id vol-1"},
		notes: []string{
			exactEnd + ": | aws ec2 list-volumes-in-recycle-bin --volume-ids vol-1",
			noRight,
			"note: a volume of a managed instance is never kept in the Recycle Bin",
		},
	}
}

func recycledSnapshot() recycled {
	return recycled{
		command: deleteSnapshot, first: "IF a Recycle Bin rule covered the snapshot, until at least ",
		before: []string{"before: is there a rule that covers this snapshot? | aws rbin list-rules --resource-type EBS_SNAPSHOT"},
		lost:   "the snapshot", notCovered: ", if no Recycle Bin rule covered it",
		after: []string{"after: is the snapshot in the list, " + stillToGo + "snapshots-in-recycle-bin"},
		undo:  []string{"undo: | aws ec2 restore-snapshot-from-recycle-bin --snapshot-id snap-1"},
		notes: []string{
			exactEnd + ": | aws ec2 list-snapshots-in-recycle-bin",
			noRight,
			"note: fast snapshot restore can stay off after the undo",
			"note: a snapshot " + ofService,
			"note: a snapshot that Data Lifecycle Manager made can be deleted by its policy again after the undo",
			"note: an archived snapshot has to be restored from the archive tier as well",
			sharedOne,
		},
	}
}

func recycledImage() recycled {
	return recycled{
		command: deregister, first: "IF a Recycle Bin rule covered the image, until at least ",
		before: []string{"before: is there a rule that covers this image? | aws rbin list-rules --resource-type EC2_IMAGE"},
		lost:   "the image", notCovered: ", if no Recycle Bin rule covered it",
		after: []string{"after: is the image in the list, " + stillToGo + "images-in-recycle-bin"},
		undo:  []string{"undo: | aws ec2 restore-image-from-recycle-bin --image-id ami-1"},
		notes: []string{
			exactEnd + ", unless a snapshot of the image goes earlier: | aws ec2 list-images-in-recycle-bin",
			noRight, fromEBS,
			"note: the command does not delete the snapshots of the image. If one of them is deleted, restore it before the image. If it is gone for good, the image cannot be restored",
			archivedToo,
			"note: an image " + ofService,
			sharedOne,
		},
	}
}

func recycledWithSnapshots() recycled {
	image, snapshot := recycledImage(), recycledSnapshot()
	image.command, image.first = withSnapshots, "IF Recycle Bin rules covered the image and its snapshots, until at least "
	image.before = append(image.before, "before: is there a rule that covers its snapshots? | aws rbin list-rules --resource-type EBS_SNAPSHOT")
	image.lost, image.notCovered = "the image and its snapshots", ", if Recycle Bin rules did not cover both"
	image.after = append(image.after, "after: are the snapshots that went with it in the list, "+stillToGo+"snapshots-in-recycle-bin")
	image.undo = []string{"undo: | aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>", image.undo[0]}
	image.notes = slices.Concat(image.notes[:3], []string{
		`note: restore every snapshot that went with the image, wait until they are available, and only then restore the image. "DeleteSnapshotResults" in the output of the run has their IDs, those with the "ReturnCode" "success"`,
		"note: a snapshot that another image uses too is not deleted",
		"note: once a snapshot is gone for good, the image cannot be restored. That can happen early, when the rule for snapshots keeps them for a shorter time",
	}, image.notes[4:], snapshot.notes[2:3])
	return image
}

func TestExpectedAnswersForTheRecycleBin(t *testing.T) {
	for _, r := range []recycled{recycledVolume(), recycledSnapshot(), recycledImage(), recycledWithSnapshots()} {
		for _, test := range []expected{
			{r.command, "", 3, r.first + "1 day after you run it", r.rows(false, "")},
			{r.command + placed, "", 3, r.first + "1 day after you run it", r.rows(false, placed)},
			{r.command + placed, "2h", 3, r.first + "2026-12-27 03:10 +09:00 (22 hours left)", r.rows(true, placed)},
		} {
			test.check(t)
		}
	}
	// Two opposite switches, in both orders.
	const without = " --no-delete-associated-snapshots"
	keeps, deletes := recycledImage(), recycledWithSnapshots()
	expected{deregister + without, "", 3, keeps.first + "1 day after you run it", keeps.rows(false, "")}.check(t)
	expected{withSnapshots + without, "", 3, deletes.first + "1 day after you run it", deletes.rows(false, "")}.check(t)
	expected{
		deregister + without + " --delete-associated-snapshots", "", 3, deletes.first + "1 day after you run it", deletes.rows(false, ""),
	}.check(t)
}

// Only the first day is certain. After it, the period of the rule decides, which
// has at most 7 days for a volume and 365 days for the others.
func TestBothEndsOfTheRecycleBin(t *testing.T) {
	const mayBeOver = "DON'T KNOW it may be over, or last until "
	for _, test := range []struct {
		recycled
		lastDay  string // the day of the run whose longest period ends now
		lastEnds string // the longest end of a run of a day ago
	}{
		{recycledVolume(), "2026-12-19", "2027-01-01"},
		{recycledSnapshot(), "2025-12-26", "2027-12-25"},
		{recycledImage(), "2025-12-26", "2027-12-25"},
		{recycledWithSnapshots(), "2025-12-26", "2027-12-25"},
	} {
		stillPossible := append(slices.Clone(test.undo), notOnARealAccount)
		over := []string{"lost: " + test.lost}
		for _, moment := range []expected{
			{test.command, "2026-12-25T05:10:01", 3, test.first + "2026-12-26 05:10 +09:00 (less than 1 minute left)", test.rows(true, "")},
			{test.command, "2026-12-25T05:10:00", 5, mayBeOver + test.lastEnds + " 05:10 +09:00", stillPossible},
			{test.command, "2026-12-25T05:09:59", 5, mayBeOver + test.lastEnds + " 05:09 +09:00", stillPossible},
			{test.command, test.lastDay + "T05:10:01", 5, mayBeOver + "2026-12-26 05:10 +09:00", stillPossible},
			{test.command, test.lastDay + "T05:10:00", 4, "NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)", over},
			{test.command, test.lastDay + "T05:09:59", 4, "NO the time to undo it ended 2026-12-26 05:09 +09:00 (just now)", over},
		} {
			moment.check(t)
		}
	}
}

func TestExpectedAnswersForCognitoAndOrganizations(t *testing.T) {
	const (
		deletePool   = "aws cognito-idp delete-user-pool --user-pool-id us-west-2_aaaaaaaaa"
		firstPool    = "IF AWS Support can restore it, until "
		closeAccount = "aws organizations close-account --account-id 123456789012"
		firstAccount = "IF AWS Support reopens it, until "
		inAdvance    = "before: nothing can show this in advance"
		anyMore      = "after: nothing can show this any more"
		domains      = "lost: domains that are registered in the account, because they may be deleted earlier"
	)
	pool := func(check string) []string {
		return []string{
			check,
			"undo: contact AWS Support with the ID of the user pool",
			"note: until it is restored, nobody can sign in with it",
			"note: the page does not say what a restored user pool still has",
			notOnARealAccount,
		}
	}
	linked := "note: a linked AWS GovCloud (US) account is closed as well"
	account := func(check string) []string {
		return []string{
			domains, check,
			`undo: sign in to the management account, open a case of the type "Account and billing" in the AWS Support Center, and ask to reopen the member account with this ID`,
			"note: it cannot be reopened while the management account is not active or has a billing issue, and a service control policy can block it",
			"note: if the email address of its root user has a domain that is registered in the same account, the account may be lost with the domain",
			"note: after it is reopened, EC2 instances have to be started, RDS databases restored from snapshots, and AWS Marketplace subscriptions made again",
			`note: "State" in this shows how far the account is closed: | aws organizations describe-account --account-id 123456789012`,
			linked,
			notOnARealAccount,
		}
	}
	for _, test := range []expected{
		{deletePool, "", 3, firstPool + "14 days after you run it", pool(inAdvance)},
		{deletePool, "2h", 3, firstPool + "2027-01-09 03:10 +09:00 (13 days 22 hours left)", pool(anyMore)},
		{closeAccount, "", 3, firstAccount + "90 days after you run it", account(inAdvance)},
		{closeAccount, "2h", 3, firstAccount + "2027-03-26 03:10 +09:00 (89 days 22 hours left)", account(anyMore)},
	} {
		test.check(t)
	}
	atTheEnd{deletePool, "2026-12-12", 3, firstPool, pool(anyMore), []string{"lost: the user pool and its users"}}.check(t)
	atTheEnd{closeAccount, "2026-09-27", 3, firstAccount, account(anyMore), []string{domains, "lost: everything in the account", linked}}.check(t)
}

func TestExpectedAnswersForLogs(t *testing.T) {
	rows := []string{
		"lost: the log group and all its log events",
		"note: a new log group does not take events that are older than 14 days, so even a copy cannot be put back in full",
		"page: https://docs.aws.amazon.com/cli/latest/reference/logs/delete-log-group.html",
		"page: https://docs.aws.amazon.com/AmazonCloudWatchLogs/latest/APIReference/API_DeleteLogGroup.html",
		"page: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/Working-with-log-groups-and-streams.html",
		"page: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/protecting-log-groups-from-deletion.html",
	}
	expected{"aws logs delete-log-group --log-group-name /aws/lambda/x", "", 4, notMentioned, rows}.check(t)
	expected{"aws logs delete-log-group --log-group-name app --region eu-west-1", "2h", 4, notMentioned, rows}.check(t)
}

func TestAWSCommandsWithoutAnAnswer(t *testing.T) {
	const notInRule = `the option %s is not in the rule for "aws `
	for command, first := range map[string]string{
		"aws secretsmanager delete-secret":                                                "the command needs --secret-id",
		"aws secretsmanager delete-secret --secret-id db --recovery-window-in-days $DAYS": "$DAYS has no quotes and could add options",
		"aws secretsmanager delete-secret --secret-id db --recovery-window-in-days 6":     `"6" is not a value that --recovery-window-in-days accepts`,
		"aws secretsmanager delete-secret --secret-id db --recovery-window-in-days 31":    `"31" is not a value that --recovery-window-in-days accepts`,
		"aws secretsmanager delete-secret --cli-input-json file://x":                      strings.Replace(notInRule, "%s", "--cli-input-json", 1) + `secretsmanager delete-secret"`,
		"aws secretsmanager delete-secret --secret-id db --generate-cli-skeleton":         strings.Replace(notInRule, "%s", "--generate-cli-skeleton", 1) + `secretsmanager delete-secret"`,

		"aws s3 rb my-bucket":             `"my-bucket" is not the kind of name this command needs`,
		"aws s3 rb s3://my-bucket/a":      `"s3://my-bucket/a" is not the kind of name this command needs`,
		"aws s3 rb s3://my-bucket $FLAGS": "$FLAGS has no quotes and could add options",

		"aws dynamodb delete-table --table-name arn:aws:dynamodb:eu:1:table/orders": `"arn:aws:dynamodb:eu:1:table/orders" is not the kind of name this command needs`,

		// AC2.6.5
		"aws rds delete-db-instance --db-instance-identifier $DB":   "$DB has no quotes and could add options",
		`aws rds delete-db-instance --db-instance-identifier "$DB"`: `the rule does not cover "$DB"`,
		rdsDelete: `the rule does not cover "orders"`,

		rdsDelete + " --no-skip-final-snapshot":         `the rule does not cover "orders"`,
		rdsDelete + keep:                                `the rule does not cover "orders"`,
		withFinal + " --skip-final-snapshot":            `the rule does not cover "orders"`,
		withFinal + " --skip-final-snapshot" + keep:     `the rule does not cover "orders"`,
		withSkip + " --cli-input-yaml file://x":         strings.Replace(notInRule, "%s", "--cli-input-yaml", 1) + `rds delete-db-instance"`,
		withFinal + " --final-db-snapshot-identifier b": "--final-db-snapshot-identifier is given twice",

		"aws ec2 terminate-instances --instance-ids i-1 i-2":       `"i-2" is not expected after "aws ec2 terminate-instances --instance-i..."`,
		"aws ec2 terminate-instances --instance-ids i-1 --dry-run": strings.Replace(notInRule, "%s", "--dry-run", 1) + `ec2 terminate-instances"`,

		"aws ec2 delete-volume":                                  "the command needs --volume-id",
		deleteVolume + " --dry-run":                              strings.Replace(notInRule, "%s", "--dry-run", 1) + `ec2 delete-volume"`,
		deleteVolume + " --no-dry-run":                           strings.Replace(notInRule, "%s", "--no-dry-run", 1) + `ec2 delete-volume"`,
		deleteVolume + " vol-2":                                  `"vol-2" is not expected after "` + deleteVolume + `"`,
		deleteVolume + " --volume-id vol-2":                      "--volume-id is given twice",
		"aws ec2 delete-snapshot --volume-id vol-1":              strings.Replace(notInRule, "%s", "--volume-id", 1) + `ec2 delete-snapshot"`,
		deleteSnapshot + " --dry-run":                            strings.Replace(notInRule, "%s", "--dry-run", 1) + `ec2 delete-snapshot"`,
		deleteSnapshot + " --generate-cli-skeleton":              strings.Replace(notInRule, "%s", "--generate-cli-skeleton", 1) + `ec2 delete-snapshot"`,
		"sudo " + deleteSnapshot:                                 "sudo may make aws act on another account",
		"aws ec2 deregister-image --delete-associated-snapshots": "the command needs --image-id",
		deregister + " --dry-run":                                strings.Replace(notInRule, "%s", "--dry-run", 1) + `ec2 deregister-image"`,
		withSnapshots + " --dry-run":                             strings.Replace(notInRule, "%s", "--dry-run", 1) + `ec2 deregister-image"`,
		deregister + " --cli-input-json file://x":                strings.Replace(notInRule, "%s", "--cli-input-json", 1) + `ec2 deregister-image"`,
		deregister + " $MORE":                                    "$MORE has no quotes and could add options",

		"aws logs delete-log-stream --log-group-name a":   `no rule for "aws logs delete-log-stream"`,
		"aws organizations close-account":                 "the command needs --account-id",
		"sudo aws s3 rb s3://my-bucket --force":           "sudo may make aws act on another account",
		"aws cognito-idp delete-user-pool --user-pool-id": "--user-pool-id has no value",
	} {
		noAnswer(t, command, first)
	}
}
