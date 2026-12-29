package present

import (
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/kanywst/takebacks/internal/engine"
	"github.com/kanywst/takebacks/internal/present/presenttest"
	"github.com/kanywst/takebacks/internal/rules"
)

var (
	zone = time.FixedZone("", 9*60*60)
	now  = time.Date(2026, time.December, 26, 5, 10, 0, 0, zone)
)

// ask gives the whole output for a command and a shipped rule.
func ask(t *testing.T, command string, ran time.Duration) string {
	t.Helper()
	q := engine.Question{CommandText: command, Now: now, Zone: zone}
	if ran >= 0 {
		moment := now.Add(-ran)
		q.RanAt = &moment
	}
	return outputFor(t, command, engine.Ask(q, rules.Shipped()))
}

const notRan = -1

func output(t *testing.T, answer engine.Answer) string {
	t.Helper()
	return outputFor(t, "an answer made by hand", answer)
}

// outputFor writes an answer and checks what holds for every output.
func outputFor(t *testing.T, command string, answer engine.Answer) string {
	t.Helper()
	text := Answer(answer, false)
	checkOutput(t, text)
	presenttest.CheckOutput(t, presenttest.Output{Command: command, Text: text, JSON: JSON(answer)})
	return text
}

func checkOutput(t *testing.T, text string) {
	t.Helper()
	if !utf8.ValidString(text) {
		t.Errorf("not valid UTF-8: %q", text)
	}
	for _, r := range text {
		if r != '\n' && (unicode.Is(unicode.C, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) ||
			unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r)) {
			t.Errorf("%U must not be printed: %q", r, text)
		}
	}
	if !strings.HasSuffix(text, "\n") || strings.HasSuffix(text, "\n\n") || strings.HasPrefix(text, "\n") {
		t.Errorf("it has to start with a word and end with one line break: %q", text)
	}
	for line := range strings.Lines(text) {
		line = strings.TrimSuffix(line, "\n")
		if strings.TrimRight(line, " ") != line {
			t.Errorf("space at the end of %q", line)
		}
		if columns(line) > 80 && !isCommandOrLink(line) {
			t.Errorf("%d columns: %q", columns(line), line)
		}
	}
}

// columns counts by itself and not with the code that breaks the lines.
func columns(line string) int {
	width := 0
	for _, r := range line {
		width++
		if r > 0x7e {
			width++
		}
	}
	return width
}

func isCommandOrLink(line string) bool {
	if len(line) < 11 {
		return false
	}
	for _, start := range []string{"aws ", "gh ", "docker ", "demo ", "https://"} {
		if strings.HasPrefix(line[10:], start) {
			return true
		}
	}
	return false
}

func compare(t *testing.T, got, want string) {
	t.Helper()
	want = strings.TrimPrefix(want, "\n")
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

const kmsWeek = "aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7"

// The outputs below are those of the mockups, with the changes that the
// functional specification names.

const kmsUndo = `
  undo    aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
  note    until both steps are done, anything that uses the key fails
          AWS can take up to 24 hours longer to delete the key. "DeletionDate"
          in this is the real time:
          aws kms describe-key --key-id 1234
  tried   no, not on a real account
  source  it can be undone:
          "Before the waiting period ends, you can use CancelKeyDeletion to
          cancel the deletion of the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29

          the period:
          "you can specify a waiting period of 7-30 days."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29
          "If you do not include a value, it defaults to 30."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29

          the deletion can come later:
          "the actual waiting period might be up to 24 hours longer than the
          one you scheduled."
          https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html
          checked 2026-12-29

          the key has to be enabled again:
          "When this operation succeeds, the key state of the KMS key is
          Disabled."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html
          checked 2026-12-29
          "To enable the KMS key, use EnableKey."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_CancelKeyDeletion.html
          checked 2026-12-29
`

func TestMockup1aAfterItRan(t *testing.T) {
	compare(t, ask(t, kmsWeek, 2*time.Hour), `
UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)
`+kmsUndo+`
Information from vendor documentation, not a guarantee.
`)
}

func TestMockup1bBeforeItRuns(t *testing.T) {
	compare(t, ask(t, kmsWeek, notRan), `
UNTIL 7 days after you run it
`+kmsUndo+`
Already ran it? Add --ran 2h to see the time left.

Information from vendor documentation, not a guarantee.
`)
}

func TestMockup2(t *testing.T) {
	const want = `
YES no fixed end

  undo    gh repo unarchive octo/demo
  note    until then, the repository is read-only for everyone
          archiving also closes the open security alerts of the repository. The
          documentation does not say whether they open again
  tried   no, not on a real account
  source  it can be undone:
          "You can also unarchive repositories that have been archived."
          https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
          checked 2026-12-29
          "To make changes in an archived repository, you must unarchive the
          repository first."
          https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
          checked 2026-12-29

          its security alerts:
          "if you archive a repository today, any open alerts in that
          repository are automatically closed."
          https://docs.github.com/en/code-security/concepts/security-at-scale/security-overview
          checked 2026-12-29

Information from vendor documentation, not a guarantee.
`
	compare(t, ask(t, "gh repo archive octo/demo", notRan), want)
	compare(t, ask(t, "gh repo archive octo/demo", 8*24*time.Hour), want)
}

const s3Rest = `  undo    aws s3api delete-object --bucket my-bucket --key report.csv --version-id <delete-marker-version>
  lost    the file, if versioning was off
          the latest content, if versioning was suspended and that content had
          the version ID "null"
  note    a lifecycle rule can delete old versions for good. This shows the
          rules. The error "NoSuchLifecycleConfiguration" means there are none:
          aws s3api get-bucket-lifecycle-configuration --bucket my-bucket
          if MFA delete is on for the bucket, the undo also needs "--mfa".
          "MFADelete" in the check before the run shows it
  tried   no, not on a real account
  source  it can be undone if versioning was on:
          "When versioning is enabled, a simple DELETE cannot permanently
          delete an object."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectVersions.html
          checked 2026-12-29

          the undo:
          "To undelete the object, you must delete this delete marker."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/ManagingDelMarkers.html
          checked 2026-12-29

          a bucket with MFA delete:
          "Required to permanently delete a versioned object if versioning is
          configured with MFA delete enabled."
          https://docs.aws.amazon.com/cli/latest/reference/s3api/delete-object.html
          checked 2026-12-29
          "Specifies whether MFA delete is enabled in the bucket versioning
          configuration."
          https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
          checked 2026-12-29

          lost if versioning was off:
          "If your bucket is unversioned, you can specify the object's key in
          the Delete API operations and Amazon S3 will permanently delete the
          object."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjects.html
          checked 2026-12-29

          lost if versioning was suspended:
          "you'll lose the content for the null version when a delete marker
          replaces it."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/DeletingObjectsfromVersioningSuspendedBuckets.html
          checked 2026-12-29

          a lifecycle rule can end it early:
          "Use this action to direct Amazon S3 to permanently delete noncurrent
          versions of objects."
          https://docs.aws.amazon.com/AmazonS3/latest/userguide/intro-lifecycle-rules.html
          checked 2026-12-29
          "The lifecycle configuration does not exist."
          https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetBucketLifecycleConfiguration.html
          checked 2026-12-29

Information from vendor documentation, not a guarantee.
`

func TestMockup3aAnd3b(t *testing.T) {
	const command = "aws s3 rm s3://my-bucket/report.csv"
	compare(t, ask(t, command, notRan), `
IF versioning was on for the bucket

  check   before you run it: is the status "Enabled"?
          aws s3api get-bucket-versioning --bucket my-bucket
          already ran it: is the version you want under "Versions"?
          a delete marker alone is not enough
          aws s3api list-object-versions --bucket my-bucket --prefix report.csv
`+s3Rest)
	compare(t, ask(t, command, 2*time.Hour), `
IF versioning was on for the bucket

  check   is the version you want under "Versions"?
          a delete marker alone is not enough
          aws s3api list-object-versions --bucket my-bucket --prefix report.csv
`+s3Rest)
}

func TestMockup4a(t *testing.T) {
	compare(t, ask(t, "aws sqs purge-queue --queue-url https://sqs.example/orders", notRan), `
NO the documentation says it cannot be undone

  lost    every message in the queue
  note    messages that are sent in the 60 seconds after the run can be deleted
          too
  source  it cannot be undone:
          "When you use the PurgeQueue action, you can't retrieve any messages
          deleted from a queue."
          https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html
          checked 2026-12-29

          messages sent after it:
          "The message deletion process takes up to 60 seconds."
          https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html
          checked 2026-12-29
          "Messages sent to the queue after you call PurgeQueue might be
          deleted while the queue is being purged."
          https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_PurgeQueue.html
          checked 2026-12-29

Information from vendor documentation, not a guarantee.
`)
}

func TestMockup4b(t *testing.T) {
	compare(t, ask(t, "docker volume rm pgdata", notRan), `
NO way back is mentioned in the documentation

  lost    everything in the volume pgdata
  source  what the command does:
          "Remove one or more volumes"
          https://docs.docker.com/reference/cli/docker/volume/rm/
          checked 2026-12-29

          pages read, none mentions a way back without a backup:
          https://docs.docker.com/reference/cli/docker/volume/rm/
          read 2026-12-27
          https://docs.docker.com/engine/storage/volumes/
          read 2026-12-27

Information from vendor documentation, not a guarantee.
`)
}

func TestMockup4d(t *testing.T) {
	const rest = `
  lost    the key, and any data that only this key can decrypt
  note    an asymmetric or HMAC key is an exception if you imported its key
          material and still have it: its data may still be usable
  source  it can be undone:
          "Before the waiting period ends, you can use CancelKeyDeletion to
          cancel the deletion of the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29

          the period:
          "you can specify a waiting period of 7-30 days."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29
          "If you do not include a value, it defaults to 30."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29

          the deletion can come later:
          "the actual waiting period might be up to 24 hours longer than the
          one you scheduled."
          https://docs.aws.amazon.com/kms/latest/developerguide/deleting-keys.html
          checked 2026-12-29

          what is lost when the time is over:
          "After the waiting period ends, AWS KMS deletes the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29
          "When a KMS key is deleted, all data that was encrypted under the KMS
          key is unrecoverable."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29
          "The only exception is a multi-Region replica key, or an asymmetric
          or HMAC KMS key with imported key material."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
          checked 2026-12-29

Information from vendor documentation, not a guarantee.
`
	compare(t, ask(t, kmsWeek, 9*24*time.Hour), "NO the time to undo it ended 2026-12-25 05:10 +09:00 (1 day ago)\n"+rest)
	compare(t, ask(t, kmsWeek, 8*24*time.Hour), "NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)\n"+rest)
}

func TestMockup5(t *testing.T) {
	compare(t, ask(t, "foo destroy everything", notRan), `
DON'T KNOW no rule for "foo destroy"

  This does not mean it is safe. Check the documentation first.
  Report a missing rule: https://github.com/kanywst/takebacks/issues
`)
	compare(t, ask(t, "aws s3 rm s3://my-bucket/report.csv --fast", notRan), `
DON'T KNOW the option --fast is not in the rule for "aws s3 rm"

  This does not mean it is safe. Check the documentation first.
  Report a wrong rule: https://github.com/kanywst/takebacks/issues
`)
	compare(t, ask(t, "aws s3 rm 's3://b/a", notRan), `
DON'T KNOW a quote is not closed

  This does not mean it is safe. Check the documentation first.
`)
}
