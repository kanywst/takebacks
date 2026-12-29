package rules

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	awsKMS = "https://docs.aws.amazon.com/kms/latest/APIReference/"
	awsS3  = "https://docs.aws.amazon.com/AmazonS3/latest/"
	awsCLI = "https://docs.aws.amazon.com/cli/latest/reference/"

	archiving = "https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories"
	unarchive = "https://cli.github.com/manual/gh_repo_unarchive"
	volumeRm  = "https://docs.docker.com/reference/cli/docker/volume/rm/"
)

var checkDate = Date{Year: 2026, Month: time.December, Day: 27}

// foundDate is the day on which the quote check last found every shipped quote.
var foundDate = Date{Year: 2026, Month: time.December, Day: 29}

// secondNames are other names of a command. They do not count as rules.
var secondNames = map[string]string{
	"kubectl delete namespaces":             "kubectl delete namespace",
	"kubectl delete ns":                     "kubectl delete namespace",
	"kubectl delete persistentvolumeclaim":  "kubectl delete pvc",
	"kubectl delete persistentvolumeclaims": "kubectl delete pvc",
	"railway volume remove":                 "railway volume delete",
	"railway volume rm":                     "railway volume delete",
	"railway volumes delete":                "railway volume delete",
	"railway volumes remove":                "railway volume delete",
	"railway volumes rm":                    "railway volume delete",
}

func TestShippedHasExactlyTheseCommands(t *testing.T) {
	first := []string{
		"aws cognito-idp delete-user-pool",
		"aws dynamodb delete-table",
		"aws ec2 delete-snapshot",
		"aws ec2 delete-volume",
		"aws ec2 deregister-image",
		"aws ec2 terminate-instances",
		"aws kms schedule-key-deletion",
		"aws logs delete-log-group",
		"aws organizations close-account",
		"aws rds delete-db-instance",
		"aws s3 rb",
		"aws s3 rm",
		"aws secretsmanager delete-secret",
		"aws sqs purge-queue",
		"az ad app delete",
		"az group delete",
		"az keyvault delete",
		"az keyvault secret delete",
		"bq rm",
		"docker compose down",
		"docker volume rm",
		"gcloud iam service-accounts delete",
		"gcloud kms keys versions destroy",
		"gcloud projects delete",
		"gcloud secrets delete",
		"gcloud sql instances delete",
		"gcloud storage rm",
		"gh repo archive",
		"gh repo delete",
		"git branch",
		"git clean",
		"git push",
		"git reset",
		"git stash clear",
		"git stash drop",
		"helm uninstall",
		"kubectl delete namespace",
		"kubectl delete pvc",
		"npm unpublish",
		"railway volume delete",
		"rm",
		"terraform destroy",
		"terraform state rm",
	}
	want := slices.Sorted(slices.Values(slices.AppendSeq(first, maps.Keys(secondNames))))
	if got := names(Shipped().All()); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestShippedHasEnoughRulesAndEveryTool(t *testing.T) {
	shipped := names(Shipped().All())
	first := slices.DeleteFunc(slices.Clone(shipped), func(name string) bool { return secondNames[name] != "" })
	if len(first) != 43 || len(shipped) != 52 {
		t.Errorf("there are %d rules with %d names, want 43 with 52", len(first), len(shipped))
	}
	for second, name := range secondNames {
		if !slices.Contains(shipped, second) || !slices.Contains(first, name) {
			t.Errorf("%s and %s have to ship together", second, name)
		}
	}
	tools := map[string]bool{}
	for _, name := range first {
		tool, _, _ := strings.Cut(name, " ")
		tools[tool] = true
	}
	want := []string{"aws", "az", "bq", "docker", "gcloud", "gh", "git", "helm", "kubectl", "npm", "railway", "rm", "terraform"}
	if got := slices.Sorted(maps.Keys(tools)); !slices.Equal(got, want) {
		t.Errorf("the tools: got %q, want %q", got, want)
	}
}

func TestShippedRulesAreComplete(t *testing.T) {
	for _, problem := range Shipped().Problems() {
		t.Error(problem)
	}
}

func TestNoShippedDateIsInTheFuture(t *testing.T) {
	today := time.Now().UTC().AddDate(0, 0, 1).Format(time.DateOnly) // it may already be tomorrow elsewhere
	for _, use := range Shipped().Quotes() {
		if use.CheckedOn.String() > today {
			t.Errorf("%s: the quote %q was checked in the future, on %v", use.CommandName, use.Quote, use.CheckedOn)
		}
	}
	for _, use := range Shipped().PagesRead() {
		if use.ReadOn.String() > today {
			t.Errorf("%s: the page %s was read in the future, on %v", use.CommandName, use.Page, use.ReadOn)
		}
	}
}

// The quotes stand here once more, copied from the pages of the vendors on
// 2026-12-27, so that a slip in a rule is noticed.
func TestShippedQuotes(t *testing.T) {
	want := map[string][][3]string{ // the claim, or the start of the command, then the quote and its page
		"gh repo archive": {
			{"it can be undone", "You can also unarchive repositories that have been archived.", archiving},
			{"it can be undone", "To make changes in an archived repository, you must unarchive the repository first.", archiving},
			{"the repository without a name", "With no argument, unarchives the current repository.", unarchive},
			{"its security alerts", "if you archive a repository today, any open alerts in that repository are automatically closed.", "https://docs.github.com/en/code-security/concepts/security-at-scale/security-overview"},
			{"gh repo unarchive", "gh repo unarchive [<repository>] [flags]", unarchive},
		},
		"aws kms schedule-key-deletion": {
			{"it can be undone", "Before the waiting period ends, you can use CancelKeyDeletion to cancel the deletion of the KMS key.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"the period", "you can specify a waiting period of 7-30 days.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"the period", "If you do not include a value, it defaults to 30.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"the key has to be enabled again", "When this operation succeeds, the key state of the KMS key is Disabled.", awsKMS + "API_CancelKeyDeletion.html"},
			{"the key has to be enabled again", "To enable the KMS key, use EnableKey.", awsKMS + "API_CancelKeyDeletion.html"},
			{"the period may start later", "If the KMS key is a multi-Region primary key with replica keys, the waiting period begins when the last of its replica keys is deleted.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"the period may start later", "its key state is PendingReplicaDeletion and the length of its waiting period is displayed in the PendingDeletionWindowInDays field.", awsCLI + "kms/describe-key.html"},
			{"what is lost when the time is over", "After the waiting period ends, AWS KMS deletes the KMS key.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"what is lost when the time is over", "When a KMS key is deleted, all data that was encrypted under the KMS key is unrecoverable.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"what is lost when the time is over", "The only exception is a multi-Region replica key, or an asymmetric or HMAC KMS key with imported key material.", awsKMS + "API_ScheduleKeyDeletion.html"},
			{"the deletion can come later", "the actual waiting period might be up to 24 hours longer than the one you scheduled.", awsDocs + "kms/latest/developerguide/deleting-keys.html"},
			{"aws kms describe-key", "describe-key --key-id <value>", awsCLI + "kms/describe-key.html"},
			{"the output of aws kms describe-key", "The date and time after which KMS deletes this KMS key.", awsCLI + "kms/describe-key.html"},
			{"aws kms cancel-key-deletion", "cancel-key-deletion --key-id <value>", awsCLI + "kms/cancel-key-deletion.html"},
			{"aws kms enable-key", "enable-key --key-id <value>", awsCLI + "kms/enable-key.html"},
		},
		"aws s3 rm": {
			{"it can be undone if versioning was on", "When versioning is enabled, a simple DELETE cannot permanently delete an object.", awsS3 + "userguide/DeletingObjectVersions.html"},
			{"the undo", "To undelete the object, you must delete this delete marker.", awsS3 + "userguide/ManagingDelMarkers.html"},
			{"a bucket with MFA delete", "Required to permanently delete a versioned object if versioning is configured with MFA delete enabled.", awsCLI + "s3api/delete-object.html"},
			{"a bucket with MFA delete", "Specifies whether MFA delete is enabled in the bucket versioning configuration.", awsCLI + "s3api/get-bucket-versioning.html"},
			{"lost if versioning was off", "If your bucket is unversioned, you can specify the object's key in the Delete API operations and Amazon S3 will permanently delete the object.", awsS3 + "userguide/DeletingObjects.html"},
			{"lost if versioning was suspended", "you'll lose the content for the null version when a delete marker replaces it.", awsS3 + "userguide/DeletingObjectsfromVersioningSuspendedBuckets.html"},
			{"a lifecycle rule can end it early", "Use this action to direct Amazon S3 to permanently delete noncurrent versions of objects.", awsS3 + "userguide/intro-lifecycle-rules.html"},
			{"a lifecycle rule can end it early", "The lifecycle configuration does not exist.", awsS3 + "API/API_GetBucketLifecycleConfiguration.html"},
			{"aws s3api get-bucket-versioning", "get-bucket-versioning --bucket <value>", awsCLI + "s3api/get-bucket-versioning.html"},
			{"the output of aws s3api get-bucket-versioning", "Returns the versioning state of a bucket.", awsCLI + "s3api/get-bucket-versioning.html"},
			{"aws s3api list-object-versions", "list-object-versions --bucket <value>", awsCLI + "s3api/list-object-versions.html"},
			{"the output of aws s3api list-object-versions", "Returns metadata about all versions of the objects in a bucket.", awsCLI + "s3api/list-object-versions.html"},
			{"aws s3api get-bucket-lifecycle-configuration", "get-bucket-lifecycle-configuration --bucket <value>", awsCLI + "s3api/get-bucket-lifecycle-configuration.html"},
			{"the output of aws s3api get-bucket-lifecycle-configuration", "Returns the lifecycle configuration information set on the bucket.", awsCLI + "s3api/get-bucket-lifecycle-configuration.html"},
			{"aws s3api delete-object", "delete-object --bucket <value> --key <value>", awsCLI + "s3api/delete-object.html"},
		},
		"aws sqs purge-queue": {
			{"it cannot be undone", "When you use the PurgeQueue action, you can't retrieve any messages deleted from a queue.", "https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html"},
			{"messages sent after it", purgeTakes, "https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html"},
			{"messages sent after it", purgeAfter, "https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html"},
		},
		"docker volume rm": {
			{"what the command does", "Remove one or more volumes", volumeRm},
		},
	}
	maps.Copy(want, localQuotes)
	maps.Copy(want, clusterQuotes)
	maps.Copy(want, awsQuotes)
	maps.Copy(want, cloudQuotes)
	maps.Copy(want, moreGoogleQuotes)
	maps.Copy(want, azureRailwayQuotes)
	got := Shipped().Quotes()
	for command, quotes := range want {
		for _, quote := range quotes {
			if !slices.ContainsFunc(got, func(use QuoteUse) bool {
				return use.CommandName == command && strings.HasPrefix(use.Supports, quote[0]) &&
					use.Evidence == Evidence{Quote: quote[1], Page: quote[2], CheckedOn: foundDate}
			}) {
				t.Errorf("%s: the quote %q on %s is missing for %q", command, quote[1], quote[2], quote[0])
			}
		}
	}
	for _, use := range got {
		if !slices.ContainsFunc(want[use.CommandName], func(quote [3]string) bool { return quote[1] == use.Quote }) {
			t.Errorf("%s: the quote %q is not one that was looked up", use.CommandName, use.Quote)
		}
	}
}

func TestShippedPagesRead(t *testing.T) {
	compose := []PageUse{
		{PageRead{Page: composeRm, ReadOn: checkDate}, "docker compose down"},
		{PageRead{Page: "https://docs.docker.com/engine/storage/volumes/", ReadOn: checkDate}, "docker compose down"},
		{PageRead{Page: "https://docs.docker.com/reference/compose-file/volumes/", ReadOn: checkDate}, "docker compose down"},
		{PageRead{Page: volumeRm, ReadOn: checkDate}, "docker compose down"},
	}
	logs := []PageUse{
		{PageRead{Page: awsCLI + "logs/delete-log-group.html", ReadOn: checkDate}, "aws logs delete-log-group"},
		{PageRead{Page: logsAPI + "API_DeleteLogGroup.html", ReadOn: checkDate}, "aws logs delete-log-group"},
		{PageRead{Page: logsGuide + "Working-with-log-groups-and-streams.html", ReadOn: checkDate}, "aws logs delete-log-group"},
		{PageRead{Page: logsGuide + "protecting-log-groups-from-deletion.html", ReadOn: checkDate}, "aws logs delete-log-group"},
	}
	want := slices.Concat(logs, compose, compose, compose, []PageUse{ // three outcomes of docker compose down have them
		{PageRead{Page: volumeRm, ReadOn: checkDate}, "docker volume rm"},
		{PageRead{Page: "https://docs.docker.com/engine/storage/volumes/", ReadOn: checkDate}, "docker volume rm"},
		{PageRead{Page: gitDocs + "git-clean", ReadOn: checkDate}, "git clean"},
		{PageRead{Page: gitBook + "Git-Tools-Stashing-and-Cleaning", ReadOn: checkDate}, "git clean"},
	})
	for _, name := range []string{"kubectl delete namespace", "kubectl delete namespaces", "kubectl delete ns"} {
		want = append(
			want,
			PageUse{PageRead{Page: namespaceTask, ReadOn: checkDate}, name},
			PageUse{PageRead{Page: kubernetesDocs + "concepts/overview/working-with-objects/namespaces/", ReadOn: checkDate}, name},
			PageUse{PageRead{Page: kubernetesDocs + "reference/kubectl/generated/kubectl_delete/", ReadOn: checkDate}, name},
		)
	}
	if got := Shipped().PagesRead(); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSourcesDocumentHasTheNewQuotes(t *testing.T) {
	document, err := os.ReadFile("../../docs/sources.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range []struct{ heading, page, quote string }{
		{"### gh repo archive", archiving, "You can also unarchive repositories that have been archived."},
		{"### gh repo archive", archiving, "To make changes in an archived repository, you must unarchive the repository first."},
		{"### gh repo unarchive (the undo)", unarchive, "With no argument, unarchives the current repository."},
		{"### gh repo unarchive (the undo)", unarchive, "gh repo unarchive [<repository>] [flags]"},
	} {
		_, entry, found := strings.Cut(string(document), "\n"+block.heading+"\n")
		if !found {
			t.Errorf("there is no entry %q", block.heading)
			continue
		}
		entry, _, _ = strings.Cut(entry, "\n### ")
		if !strings.Contains(entry, "<"+block.page+">") || !strings.Contains(entry, block.quote) {
			t.Errorf("the entry %q misses the page %s or the quote %q", block.heading, block.page, block.quote)
		}
	}
}
