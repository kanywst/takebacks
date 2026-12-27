# Facts: The Commands Without a Rule

This file holds what was found on 2026-12-28 and what was proposed from it. `functional-spec.md` and `rules.md` decide. 216 quotes were found word for word, and section 6 has 25 more. "Checked: yes" means: the page was fetched with `curl -sL`, its tags were taken off with a copy of the project's own page reader, and the quote was found in that text. `<` is written `&lt;` and `|` is written `\|` inside the tables only.

Every page used gives its text to a plain program; none refused, none needs JavaScript. No vendor command was run and no undo at a vendor was tried. "Not said" means the pages read do not say it. IF, YES, UNTIL and NO are the answers of the tool.

## 1. AWS: Recycle Bin (`delete-volume`, `delete-snapshot`, `deregister-image`)

### 1.0 Shared by the three

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| To enable and use Recycle Bin, you must create retention rules in the AWS Regions in which you want to protect your resources. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-concepts.html> | yes | condition: off until somebody makes a rule |
| Deleted resources are moved to the Recycle Bin only if they match an existing retention rule. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | condition |
| If you delete a resource that does not match a retention rule, or if you do not have any retention rules at that time, that resource is permanently deleted; it is not moved to the Recycle Bin. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | no rule, no way back |
| When you create your first retention rule for a resource type in a Region, that rule might not become active and start retaining resources immediately. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | condition: a new rule may not work yet |
| Only retention rules that are in the available state retain resources. | <https://docs.aws.amazon.com/cli/latest/reference/rbin/get-rule.html> | yes | condition: rule state |
| EBS volumes: 1 - 7 days | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-concepts.html> | yes | period |
| EBS snapshots and EBS-backed AMIs: 1 - 365 days | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-concepts.html> | yes | period |
| You can restore a resource from the Recycle Bin at any time before its retention period expires. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin.html> | yes | undo inside the period |
| If the retention period expires and the resource is not restored, the resource is permanently deleted from the Recycle Bin and it is no longer available for recovery. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin.html> | yes | lost after the period |
| You can't manually delete a resource from the Recycle Bin. The resource will be automatically deleted when its retention period expires. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | nobody can end it early by hand |
| Resources that were sent to the Recycle Bin before the retention rule was deleted continue to be retained in the Recycle Bin according to the retention period defined in the retention rule. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-delete-rule.html> | yes | deleting the rule does not end it early |
| the changes only apply to new resources that it retains. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-update-rule.html> | yes | changing the rule does not end it early |
| list-rules --resource-type &lt;value> | <https://docs.aws.amazon.com/cli/latest/reference/rbin/list-rules.html> | yes | check before, usage |
| Lists the Recycle Bin retention rules in the Region. | <https://docs.aws.amazon.com/cli/latest/reference/rbin/list-rules.html> | yes | check before, what it shows |
| --region (string) The region to use. Overrides config/env settings. | <https://docs.aws.amazon.com/cli/latest/reference/> | yes | place option |
| --profile (string) Use a specific profile from your credential file. | <https://docs.aws.amazon.com/cli/latest/reference/> | yes | account option |

Check before: `aws rbin list-rules --resource-type EBS_VOLUME` (or `EBS_SNAPSHOT`, `EC2_IMAGE`) with the same `--region` / `--profile`. A listed rule is not proof: a tag-level rule covers only resources with its tags, and a Region-level rule can exclude tags. The state (`available`) and the tags are in `aws rbin get-rule --identifier <id>`.

Contradiction: the `rbin` CLI pages repeat "1 - 7 days" and "1 - 365 days" but also print "Constraints: min: 1 max: 3650" for the number. Use 7 / 365.

Options of all three commands (AWS CLI 2.44.8 pages):

- names the thing: `--volume-id` / `--snapshot-id` / `--image-id`, one string, so one thing per command. No short forms, no wildcards, no recursion.
- place, carry over: `--region`, `--profile`. Place, not carried in the present `awsRule`: `--endpoint-url`.
- nothing is deleted: `--dry-run`, `--generate-cli-skeleton`, `--version`, `help`. `--no-dry-run` is the default behaviour.
- can name another thing that cannot be seen: `--cli-input-json`, `--cli-input-yaml` (treat as unknown).
- harmless for the undo, not yet in `awsRule`: `--no-cli-auto-prompt`, `--no-verify-ssl`, `--no-paginate`, `--query`, `--ca-bundle`, `--cli-read-timeout`, `--cli-connect-timeout`, `--cli-binary-format`, `--cli-error-format`. `--no-sign-request` and `--cli-auto-prompt` (can change the parameters): leave unknown.

### 1.1 `aws ec2 delete-volume`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| delete-volume --volume-id &lt;value> [--dry-run \| --no-dry-run] | <https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-volume.html> | yes | usage |
| The volume must be in the available state (not attached to an instance). | <https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-volume.html> | yes | volume is detached already, so no attachment is lost by this command |
| After deletion, its data is gone and the volume can't be attached to any instance. | <https://docs.aws.amazon.com/ebs/latest/userguide/ebs-deleting-volume.html> | yes | no rule: lost |
| If you delete a volume that matches a Recycle Bin retention rule, the volume is retained in the Recycle Bin instead of being immediately deleted. | <https://docs.aws.amazon.com/ebs/latest/userguide/ebs-deleting-volume.html> | yes | condition |
| Volumes of managed instances are not protected by Recycle Bin on deletion. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | exception to the condition |
| When you restore a volume from the Recycle Bin, the volume is immediately available for use, and it is removed from the Recycle Bin. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-working-with-volumes.html> | yes | undo result |
| By default, users don't have permission to work with volumes that are in the Recycle Bin. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-working-with-volumes.html> | yes | who may do it |
| restore-volume-from-recycle-bin --volume-id &lt;value> | <https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-volume-from-recycle-bin.html> | yes | undo, usage |
| list-volumes-in-recycle-bin [--volume-ids &lt;value>] | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html> | yes | check after, usage |
| Lists one or more volumes that are currently in the Recycle Bin. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html> | yes | check after, what it shows |
| The date and time when the volume is to be permanently deleted from the Recycle Bin. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-volumes-in-recycle-bin.html> | yes | check after, the end date |

**Proposed: IF** a Recycle Bin rule for volumes covered it. Shortest 1 day, longest 7 days.
Undo: `aws ec2 restore-volume-from-recycle-bin --volume-id <id>`. The ID stays, because the undo takes and gives back the same volume.
Losses after the undo: none said.
Contradiction: "its data is gone" and "is retained in the Recycle Bin" stand on the same page (the second is the exception). The guide writes `--volume-id` for the list command, the reference `--volume-ids`: use the reference.
Open: whether tags come back is not said for volumes.

### 1.2 `aws ec2 delete-snapshot`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| delete-snapshot --snapshot-id &lt;value> [--dry-run \| --no-dry-run] | <https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-snapshot.html> | yes | usage |
| When you delete a snapshot, only the data not needed for any other snapshot is removed. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/delete-snapshot.html> | yes | what goes |
| If you restore the snapshot, after fast snapshot restore has been disabled, it remains disabled. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | loss: fast snapshot restore |
| If a snapshot is shared when it is deleted, it is automatically unshared when it is sent to the Recycle Bin. If you restore the snapshot, all of the previous sharing permissions are automatically restored. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | sharing: gone while in the bin, back after the undo |
| it is no longer managed by the AWS service that created it | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | loss: managed by another AWS service |
| To use an archived snapshot that is in the Recycle Bin, you must first recover the snapshot from the Recycle Bin and then restore it from the archive tier to the standard tier. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | archived snapshot: second step |
| restore-snapshot-from-recycle-bin --snapshot-id &lt;value> | <https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-snapshot-from-recycle-bin.html> | yes | undo, usage |
| list-snapshots-in-recycle-bin | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-snapshots-in-recycle-bin.html> | yes | check after, usage |
| Lists one or more snapshots that are currently in the Recycle Bin. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-snapshots-in-recycle-bin.html> | yes | check after, what it shows |
| The date and time when the snapshot is to be permanently deleted from the Recycle Bin. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-snapshots-in-recycle-bin.html> | yes | check after, the end date |

**Proposed: IF** a Recycle Bin rule for snapshots covered it. Shortest 1 day, longest 365 days.
Undo: `aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <id>`.
Losses: fast snapshot restore stays off; a snapshot made by another AWS service is no longer managed by it.
Open: an archived snapshot needs a second step (restore from the archive tier) after the recovery.

### 1.3 `aws ec2 deregister-image`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| deregister-image --image-id &lt;value> [--delete-associated-snapshots \| --no-delete-associated-snapshots] [--dry-run \| --no-dry-run] | <https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html> | yes | usage |
| If the deregistered AMI doesn't match a retention rule, it is permanently deleted immediately. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html> | yes | no rule: lost |
| It can be restored before its retention period expires, after which it is permanently deleted. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html> | yes | undo inside the period |
| Default: The snapshots are not deleted. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/deregister-image.html> | yes | snapshots stay by default |
| When you deregister an AMI, Amazon EC2 permanently deletes it. | <https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/deregister-ami.html> | yes | contradiction: sounds final |
| If you accidentally deregister an EBS-backed AMI, you can use the Recycle Bin to restore it only if you restore it within the allowed time period before it is permanently deleted. | <https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/deregister-ami.html> | yes | contradiction: not final |
| Only Amazon EBS-backed AMIs are supported. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | condition: kind of AMI |
| Before you can restore an AMI from the Recycle Bin, you must first restore all of its associated snapshots from the Recycle Bin and make sure that they are in the available state. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | order of the undo |
| If the snapshots that are associated with the AMI are deleted from the Recycle Bin, the AMI is no longer recoverable. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | yes | early end: snapshots gone |
| restore-image-from-recycle-bin --image-id &lt;value> | <https://docs.aws.amazon.com/cli/latest/reference/ec2/restore-image-from-recycle-bin.html> | yes | undo, usage |
| list-images-in-recycle-bin | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-images-in-recycle-bin.html> | yes | check after, usage |
| Lists one or more AMIs that are currently in the Recycle Bin. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-images-in-recycle-bin.html> | yes | check after, what it shows |
| The date and time when the AMI is to be permanently deleted from the Recycle Bin. | <https://docs.aws.amazon.com/cli/latest/reference/ec2/list-images-in-recycle-bin.html> | yes | check after, the end date |

**Proposed: IF** a Recycle Bin rule for AMIs covered it, it is EBS-backed, and nobody deletes its snapshots first. Shortest 1 day, longest 365 days.
Undo: `aws ec2 restore-image-from-recycle-bin --image-id <id>`.
`--delete-associated-snapshots` changes the answer: the snapshots need their own rule, their own period and their own restore first. Give it its own outcome, or "not certain". `--no-delete-associated-snapshots` is the default behaviour. If both are given, the effect is not said.
Losses: sharing comes back; a managed AMI is no longer managed by its service. Fast launch and similar settings: not said.

## 2. Google Cloud

All `gcloud` commands: `--project`, `--account`, `--configuration`, `--impersonate-service-account` select the account or project and are carried over; `--flags-file` can add any option, so unknown; `--access-token-file` and `--trace-token` unknown; `--billing-project`, `--verbosity`, `--format`, `--flatten`, `--quiet`/`-q`, `--log-http`, `--[no-]user-output-enabled` harmless; `--help`/`-h` deletes nothing. This is what `gcloudRule` does already.

### 2.1 `gcloud iam service-accounts delete`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| gcloud iam service-accounts delete SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/delete> | yes | usage |
| If you want to restore a deleted service account, you can undelete it, if it's been 30 days or less since you deleted the service account. | <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete> | yes | period |
| The service account was deleted less than 30 days ago. | <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete> | yes | period, stricter wording |
| After 30 days, IAM permanently removes the service account. Google Cloud cannot recover the service account after it is permanently removed, even if you file a support request. | <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete> | yes | lost after the period |
| There is no existing service account with the same name as the deleted service account. | <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete> | yes | condition: name not used again |
| You can usually undelete a deleted service account if it meets these criteria: | <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete> | yes | not certain |
| It is not always possible to restore a deleted service account. Use this method only as a last resort. | <https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts/undelete> | yes | not certain |
| After you delete a service account, you might not be able to undelete it. | <https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts/delete> | yes | not certain |
| the service account's identity does not change, and the service account retains its roles. | <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete> | yes | roles come back |
| If you remove a deleted principal from a role binding, then undelete the principal, the principal is not added back to the role binding. | <https://docs.cloud.google.com/iam/docs/allow-policies> | yes | loss: a binding removed meanwhile |
| gcloud iam service-accounts undelete ACCOUNT_ID [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/undelete> | yes | undo, usage |
| The deleted service account's unique ID must be provided when using the undelete command. | <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/undelete> | yes | undo needs the number, not the email |
| gcloud iam service-accounts describe SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe> | yes | note before deleting, usage |
| This command shows metadata for a service account. | <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe> | yes | note before deleting, what it shows |
| The unique, stable numeric ID for the service account. | <https://docs.cloud.google.com/iam/docs/reference/rest/v1/projects.serviceAccounts> | yes | note before deleting, the field `uniqueId` |

Options: none of its own. One account, given as email or numeric ID.
**Proposed: IF** no new account got the same name; 30 days, fixed. The vendor hedges on three pages ("usually", "not always possible", "might not be able to"), so the text must say that Google does not promise it. If the model cannot carry that beside a condition, use "only a chance".
Undo: `gcloud iam service-accounts undelete <unique id>`. Note the ID before deleting with `gcloud iam service-accounts describe <email>`; later it is only in the audit logs.
Contradictions: "30 days or less" and "less than 30 days" on one page: use less than 30. The guide writes `gcloud beta iam service-accounts undelete`, the reference has it without `beta`.
Open: what happens to its keys and to the resources that ran as it: not said. No documented read-only command lists deleted accounts.

### 2.2 `gcloud storage rm`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| gcloud storage rm [URLS …] | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm> | yes | usage |
| If the path is set to a bucket, like gs://bucket, the bucket is also deleted. This option implies the --all-versions option. | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm> | yes | `-r` takes the bucket too |
| By default, this will delete managed folders as well. | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm> | yes | `-r` takes managed folders |
| Delete all versions of an object. | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm> | yes | `-a` |
| Soft delete is enabled by default for all buckets that support it, with a default retention duration of 7 days. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | condition: on by default |
| The default retention duration is 7 days and you can customize the retention duration between 3 days and 90 days. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | period |
| To disable soft delete, you set the retention duration to 0. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | condition can be off |
| During this time, the object or bucket can't be permanently deleted and can be restored. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | nobody can end it early by hand |
| Resources that were deleted before the new policy took effect are retained for the retention period that was active at their time of deletion. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | changing the policy does not end it early |
| Zonal buckets that use Rapid Bucket don't support soft delete. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | exception to the condition |
| If you disable soft delete on a bucket, you can't recover deleted objects from that bucket. | <https://docs.cloud.google.com/storage/docs/deleting-objects> | yes | no soft delete: lost |
| When you restore an object, Cloud Storage generates a new version of the object. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | loss: new generation |
| all restored objects are written to the Standard storage class | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | loss: storage class |
| Soft delete cannot restore the IAM policies on managed folders. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | loss: managed folder permissions |
| You can't recover managed folders. | <https://docs.cloud.google.com/storage/docs/deleting-buckets> | yes | bucket: managed folders lost |
| a soft-deleted bucket can't be restored if its name is reused | <https://docs.cloud.google.com/storage/docs/deleting-buckets> | yes | bucket: name used again |
| the restored object will overwrite the existing live version. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | undo overwrites |
| Preserving ACLs is the default behavior | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore> | yes | ACLs come back by default |
| whichever time period is shorter. | <https://docs.cloud.google.com/storage/docs/soft-delete> | yes | early end: project deleted |
| To restore a soft-deleted bucket, you must have the bucket's generation number. | <https://docs.cloud.google.com/storage/docs/use-soft-deleted-buckets> | yes | bucket: needs a number |
| When you restore a soft-deleted bucket by using the gcloud CLI or JSON API, the objects in the bucket aren't restored. | <https://docs.cloud.google.com/storage/docs/use-soft-deleted-buckets> | yes | bucket: objects are a second step |
| Cloud Storage retains a noncurrent object version each time you replace or delete a live object version, as long as you don't specify the generation number of the live version. | <https://docs.cloud.google.com/storage/docs/object-versioning> | yes | second way back: versioning |
| The value must be greater than or equal to 3 days and less than 90 days. | <https://docs.cloud.google.com/storage/docs/json_api/v1/buckets> | yes | contradiction: 90 days or less than 90 |
| gcloud storage restore [URLS …] | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore> | yes | undo, usage |
| restore one or more soft-deleted objects | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore> | yes | undo |
| gcloud storage buckets describe URL | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/describe> | yes | check before, usage |
| gcloud storage buckets describe gs://BUCKET_NAME --format="default(soft_delete_policy)" | <https://docs.cloud.google.com/storage/docs/use-soft-delete> | yes | check before, the field |
| Displays soft-deleted resources only. | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/ls> | yes | check after |

Options:

- change the answer: `--recursive`/`-r`/`-R` (bucket, managed folders, all versions), `--all-versions`/`-a`, a URL with `#GENERATION`, wildcards `*` `**` `?` `[...]`, several URLs, `gs://<bucket>` alone.
- names things that cannot be seen: `--read-paths-from-stdin`/`-I`.
- fewer things: `--exclude-managed-folders`, `--if-generation-match`, `--if-metageneration-match`.
- harmless: `--continue-on-error`/`-c`. `--additional-headers`: effect depends on the header, unknown.

**Proposed: IF** soft delete was on for the bucket (it is by default), for plain `gs://<bucket>/<object>` arguments without wildcard, `#`, `-r`, `-a`, `-I`. Shortest 3 days, longest 90, usual 7.
Undo: `gcloud storage restore gs://<bucket>/<object>`. It writes the latest soft-deleted version, and overwrites a live object that has the name by then.
Losses: new generation number, Standard storage class. ACLs are kept by default (`--no-preserve-acl` drops them; OWNER access is needed).
Recursive or bucket: a separate outcome (managed folders and their IAM policies lost, bucket generation needed, name must be free) or "not certain".
Contradiction: guide "between 3 days and 90 days", JSON API "less than 90 days".
Early end: deleting the project can shorten the time (`storage-soft`: "whichever time period is shorter").

### 2.3 `gcloud kms keys versions destroy`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| gcloud kms keys versions destroy VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/destroy> | yes | usage |
| Schedules the given version for destruction in 24 hours. After that time period passes it is automatically destroyed. | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/destroy> | yes | contradiction: 24 hours |
| The default scheduled for destruction duration is 30 days. | <https://docs.cloud.google.com/kms/docs/destroy-restore> | yes | contradiction: 30 days |
| The minimum duration is 24 hours for all keys, except for import-only keys which have a minimum duration of 0. The maximum duration is 120 days. | <https://docs.cloud.google.com/kms/docs/key-states> | yes | period: shortest and longest |
| The duration is only configurable during key creation. | <https://docs.cloud.google.com/kms/docs/key-states> | yes | period cannot be changed later |
| While a key version is in this state, it can't be used for cryptographic operations, and requests to use the key fail. | <https://docs.cloud.google.com/kms/docs/key-states> | yes | key does not work while waiting |
| The key version can be restored into the disabled state within the scheduled destruction period. | <https://docs.cloud.google.com/kms/docs/key-states> | yes | undo inside the period |
| However, after the configured scheduled for destruction duration, destruction isn't reversible. Any data encrypted with this key version can't be decrypted. | <https://docs.cloud.google.com/kms/docs/destroy-restore> | yes | lost after the period |
| In some cases, destroying a key can cause encrypted resources to be permanently deleted. | <https://docs.cloud.google.com/kms/docs/destroy-restore> | yes | loss: things that used the key |
| Some services can experience permanent data loss when the CMEK remains disabled or inaccessible for too long. | <https://docs.cloud.google.com/kms/docs/cmek> | yes | loss: things that used the key |
| gcloud kms keys versions restore VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/restore> | yes | undo step 1, usage |
| This moves the version from Scheduled for destruction to Disabled. | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/restore> | yes | undo step 1 |
| gcloud kms keys versions enable VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/enable> | yes | undo step 2, usage |
| Only a version which is Disabled can be Enabled. | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/enable> | yes | undo step 2 |
| gcloud kms keys describe (KEY : --keyring=KEYRING --location=LOCATION) [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/describe> | yes | check before, usage |
| Returns metadata for the given key. | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/describe> | yes | check before |
| If not specified at creation time, the default duration is 30 days. | <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys> | yes | check before, `destroyScheduledDuration` |
| Whether this key may contain imported versions only. | <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys> | yes | check before, `importOnly` |
| gcloud kms keys versions describe VERSION [--attestation-file=ATTESTATION_FILE] [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/describe> | yes | check after, usage |
| Returns metadata for the given version. | <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/describe> | yes | check after |
| The time this CryptoKeyVersion's key material is scheduled for destruction. Only present if state is DESTROY_SCHEDULED. | <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys.cryptoKeyVersions> | yes | check after, `destroyTime` |

Options: `--key`, `--keyring`, `--location` choose the place and must be carried over to restore, enable and describe. One version per command.
**Proposed: IF** the key is not import-only (its waiting time can be 0). Shortest 24 hours, longest 120 days, usual 30 days.
Undo: `gcloud kms keys versions restore <version> --key ... --keyring ... --location ...`, then `gcloud kms keys versions enable <version> ...` (skip it if the version was disabled before).
Losses: the key does not work until the undo is complete; services that use it may lose data meanwhile.
Contradiction: the command's own page says 24 hours, the guide 30 days by default. The pessimistic reading is the shortest, 24 hours.
Open: whether an import-only key with waiting time 0 can be told from the command line: no, only from the check.

### 2.4 `gcloud sql instances delete`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| gcloud sql instances delete INSTANCE [--async] [--enable-final-backup] [--final-backup-description=FINAL_BACKUP_DESCRIPTION] [--final-backup-expiry-time=FINAL_BACKUP_EXPIRY_TIME \| --final-backup-retention-days=FINAL_BACKUP_RETENTION_DAYS] [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete> | yes | usage |
| Enables the final backup to be taken at the time of instance deletion. | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete> | yes | option that changes the answer |
| The valid range is between 1 and 365. For instances managed by BackupDR, the valid range is between 1 day and 10 years (3653 days). Default value is 30 days. | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete> | yes | period option |
| Warning: All data on an instance, including backups, is permanently lost when that instance is deleted. | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | no final backup: lost |
| When you delete an instance, Cloud SQL deletes all resources for the instance, including on-demand backups and automated backups. | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | what goes |
| If you delete an instance without taking a final backup of the data, then no data recovery is possible. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups> | yes | no final backup: lost |
| If the instance-level final backup setting is enabled, then Cloud SQL takes a final backup by using the instance setting | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | condition: instance setting |
| If you delete an instance accidentally without taking a final backup, then you can request to recover the instance by contacting Cloud Customer Care within 4 days from the time that the instance is deleted. | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | contradiction: a chance through support |
| If the instance can be recovered, | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | support: not certain |
| Retained backups are backups that are retained by Cloud SQL after an instance is deleted. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups> | yes | second condition: retained backups |
| When this parameter is set to true, Cloud SQL retains backups of the instance even after the instance is deleted. | <https://docs.cloud.google.com/sql/docs/mysql/admin-api/rest/v1/instances> | yes | check before, `retainBackupsOnDelete` |
| The final backup configuration for the instance. | <https://docs.cloud.google.com/sql/docs/mysql/admin-api/rest/v1/instances> | yes | check before, `finalBackupConfig` |
| By default, Cloud SQL retains the final backup for 30 days. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups> | yes | period |
| This can range from 1 day to 365 days for standard backups, or 1 day to 10 years for enhanced backups. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups> | yes | period |
| Retained backups can be deleted manually at any time. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups> | yes | early end by a person |
| the status of the final backup is FAILED | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | backup may fail |
| Restoring from a backup doesn't retain the IP address of the deleted instance. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups> | yes | loss: address |
| If you use a final backup to recover your instance, then your instance might have a different IP address from the original, deleted instance. | <https://docs.cloud.google.com/sql/docs/mysql/delete-instance> | yes | loss: address, weaker wording |
| the target instance's backup configurations are set to default values | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/restore> | yes | loss: backup settings |
| gcloud sql backups restore ID --restore-instance=RESTORE_INSTANCE | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore> | yes | undo, usage |
| When backup Name is used to restore it lets you restore to an existing instance or a new instance. | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore> | yes | undo makes a new instance |
| gcloud sql instances describe INSTANCE [GCLOUD_WIDE_FLAG …] | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/describe> | yes | check before, usage |
| Displays configuration and metadata about a Cloud SQL instance. | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/describe> | yes | check before |
| gcloud sql backups list [--instance=INSTANCE, -i INSTANCE] | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/list> | yes | check after, usage |
| Lists all backups associated with the project or a given Cloud SQL instance | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/list> | yes | check after |
| To get a list of all backups that are associated with a Google Cloud project, use the gcloud sql backups list command: | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/manage-backups-deleted-instance> | yes | check after, for a deleted instance |

Options:

- change the answer: `--enable-final-backup`; `--final-backup-retention-days` sets the period (1 to 365, default 30); `--final-backup-expiry-time` sets an end date, which the tool cannot turn into a length ("not certain").
- harmless: `--final-backup-description`; `--async` (returns before the end, so a failed final backup is not noticed).
- `--no-enable-final-backup`: not printed on the reference page; a mismatch with the instance setting makes the deletion fail, says the troubleshooting on the backups page.

**Proposed:**

- with `--enable-final-backup`: **IF** the final backup succeeded and nobody deletes it; the period is the value of `--final-backup-retention-days`, else 30 days.
- without it: **IF** the instance had a final backup or retained backups set. Shortest 1 day, longest 365 days (10 years for enhanced backups). If neither was set: only a request to support within 4 days, a chance and no promise.

Undo: find the NAME with `gcloud sql backups list --filter=instance:<instance>`, then `gcloud sql backups restore <NAME> --restore-instance=<instance>`.
Losses: IP address, backup settings, the other backups unless retained, writes after the backup (none for a final backup). Private Service Connect attachment is removed.
Contradictions: "no data recovery is possible" against "within 4 days" by support, and against retained backups. "might have a different IP address" against "doesn't retain the IP address": use the stronger.
Open: defaults of the two instance settings when an instance is made with `gcloud`: not said.

### 2.5 `bq rm`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| bq rm [FLAGS] RESOURCE | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | yes | usage |
| To delete a dataset and any tables, table data, or models in it, set to true. | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | yes | `-r` |
| To delete a table or view, set to true. | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | yes | `-t` is a table or a view |
| To delete a resource without prompting, set to true. | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | yes | `-f` asks nothing |
| You can restore a deleted table within the time travel window specified for the dataset | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | table: undo inside the period |
| The time travel window can have a duration between two and seven days. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | period |
| which covers the past seven days by default | <https://docs.cloud.google.com/bigquery/docs/time-travel> | yes | period: usual |
| A deleted table or dataset uses the time travel window duration that was in effect at the time of deletion. | <https://docs.cloud.google.com/bigquery/docs/time-travel> | yes | later change does not end it early |
| BigQuery provides a fail-safe period where the deleted data is automatically retained for an additional seven days. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | fail-safe after the window |
| Once the fail-safe period has passed, it isn't possible to restore a table using any method, including opening a support ticket. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | lost after window and fail-safe |
| Deleting a view cannot be undone. | <https://docs.cloud.google.com/bigquery/docs/managing-views> | yes | view: no way back |
| When you restore a table from historical data, tags from the source table aren't copied to the destination table. Table partitioning information also isn't copied to the destination table. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | loss: tags, partitioning |
| Deleting a table also deletes any permissions associated with this table. | <https://docs.cloud.google.com/bigquery/docs/managing-tables> | yes | loss: permissions |
| If you delete a table and then create a new table with the same name, you can restore data from the original deleted table | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | same name used again: still possible |
| If the original table has a partition expiration, that setting is copied to the restored table. | <https://docs.cloud.google.com/bigquery/docs/time-travel> | yes | contradiction: partition expiration |
| bq cp [FLAGS] SOURCE_TABLE DESTINATION_TABLE | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | yes | undo, usage |
| bq cp mydataset.mytable@1418864998000 mydataset.newtable | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | yes | undo, example |
| bq show [FLAGS] [RESOURCE] | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | yes | check before, usage |
| bq show --format=prettyjson mydataset | <https://docs.cloud.google.com/bigquery/docs/listing-datasets> | yes | check before, example |
| The value can be from 48 to 168 hours (2 to 7 days). The default value is 168 hours if this is not set. | <https://docs.cloud.google.com/bigquery/docs/reference/rest/v2/datasets> | yes | check before, `maxTimeTravelHours` |
| You can recover a table snapshot that was deleted or that expired in the past seven days in the same way that you recover a standard table. | <https://docs.cloud.google.com/bigquery/docs/table-snapshots-delete> | yes | table snapshots |
| You can only restore datasets that are within your time travel window. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> | yes | dataset: undo inside the period |
| If you delete a dataset and then create a new dataset with the same ID, you lose the ability to undelete the original dataset. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> | yes | dataset: name used again |
| Once a dataset is undeleted it cannot be deleted within the next seven days. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> | yes | dataset: afterwards |
| UNDROP SCHEMA [IF NOT EXISTS] [project_name.]dataset_name | <https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/data-definition-language> | yes | dataset: undo, usage |
| Undeletes a dataset within your time travel window. | <https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/data-definition-language> | yes | dataset: undo |
| Business tags aren't restored when you perform this action. You must manually refresh materialized views and reauthorize authorized views, authorized datasets, and authorized routines. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> | yes | dataset: losses |

Options:

- choose the kind of thing: `--table`/`-t`, `--dataset`/`-d`, `--recursive`/`-r`, `--model`/`-m`, `--routine`, `--job`/`-j`, `--reservation`, `--reservation_assignment`, `--capacity_commitment`, `--transfer_config`. Each also takes `=true`/`=false` and the `--no<flag>` form.
- harmless: `--force`/`-f`.
- place, before `rm`: `--project_id`, `--location`; `--dataset_id` changes what a bare name means; `--api`, `--bigqueryrc` unknown. A `.bigqueryrc` file can add flags that the tool cannot see.
- one resource per command; without `-t`, `-d` or `-r` the kind of the resource is not visible.

**Proposed for `bq rm -t <dataset>.<table>`: IF** it is a standard table, not a view or an external table. Shortest 2 days, longest 7, usual 7.
Undo: `bq cp <dataset>.<table>@<time in ms before the deletion> <dataset>.<table>`.
Losses: permissions on the table, tags, partitioning information.
After the window: 7 more days of fail-safe, through support only.
**`bq rm -r <dataset>` / `-d`: IF** no dataset with the same ID was made since; same period; undo by the SQL statement `UNDROP SCHEMA <dataset>` (marked Preview on the DDL page), not by a `bq` subcommand of its own. Views in it may need to be authorized again; business tags and linked datasets do not come back.
**Everything else** (models, routines, jobs, reservations, commitments, transfer configurations, no kind given): "not certain", a way back is not said.
Contradiction: "partitioning information also isn't copied" against "partition expiration ... is copied".

## 3. `az ad app delete`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| az ad app delete --id | <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest> | yes | usage |
| Identifier uri, application id, or object id. | <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest> | yes | the thing |
| After you delete an app registration, the app remains in a suspended state for 30 days. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | period |
| During that 30-day window, the app registration can be restored, along with all its properties. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | undo inside the period |
| After that 30-day window passes, app registrations can't be restored, and the permanent deletion process may be automatically started. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | lost after the period |
| A recently deleted item remains available for up to 30 days. After 30 days, the item is permanently deleted. | <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0> | yes | period: "up to" |
| It isn't available for applications from a personal Microsoft account, which can't be restored. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | condition: kind of account |
| You can manually permanently delete an application from your organization. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | early end by a person |
| Neither you nor Microsoft customer support can restore a permanently deleted application or an application deleted more than 30 days ago. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | support cannot help |
| Deleting an application will also delete its service principal object in the application's home directory. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-remove-app> | yes | the service principal goes too |
| You must call this API to explicitly restore the deleted service principal. | <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0> | yes | contradiction: service principal does not come back by itself |
| If the application registration and its corresponding service principal got deleted, the service principal is also restored. | <https://learn.microsoft.com/en-us/entra/identity/enterprise-apps/delete-recover-faq> | yes | contradiction: it does |
| its previous policies such as Conditional Access policies, which aren't restored | <https://learn.microsoft.com/en-us/entra/identity/enterprise-apps/restore-application> | yes | loss: Conditional Access |
| POST /directory/deletedItems/{id}/restore | <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0> | yes | undo, HTTP |
| Hybrid Identity Administrator, Cloud Application Administrator, Application Administrator | <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0> | yes | who may do it |
| az rest --uri --url | <https://learn.microsoft.com/en-us/cli/azure/reference-index?view=azure-cli-latest> | yes | undo and check after, usage |
| Select Restore app registration. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | yes | undo by hand |
| GET /directory/deletedItems/microsoft.graph.application | <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-list?view=graph-rest-1.0> | yes | check after, HTTP |
| az ad app show --id | <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest> | yes | note before deleting, usage |
| Get the details of an application. | <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest> | yes | note before deleting |

Options: `--id` names the one app, and may be an identifier URI, an app ID or an object ID. `--acquire-policy-token`, `--change-reference`: about Azure Policy, no effect on the undo said. Globals `--debug`, `--help`/`-h`, `--only-show-errors`, `--output`/`-o`, `--query`, `--verbose` harmless. The page lists no `--subscription` and no `--yes`, so the shared `azRule` (naming option `--name`/`-n`, `--subscription` carried over) does not fit.
**Proposed: IF** nobody deletes it permanently first and it is not an app of a personal Microsoft account. 30 days.
Undo: `az rest --method post --url https://graph.microsoft.com/v1.0/directory/deletedItems/<object id>/restore`, or by hand: Entra ID, App registrations, Deleted applications, "Restore app registration". The `az ad app` group has no restore command. The API needs the **object ID**, which is not what most people pass to `--id`; note it before with `az ad app show --id <id>`, or find it with the GET call after.
Losses: Conditional Access policies on the service principal; the service principal may need a second restore call.
Contradiction: on the service principal, Graph API page against two Entra pages. Pessimistic: it needs its own restore.
Who: the app registration page names only "Application Owner"; the Graph page names administrator roles.
Open: a multi-tenant app is said not to be hard-deleted automatically after 30 days (`az-recoverdel`), yet the app registration pages stop at 30 days: use 30.

## 4. `git push --force`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| [-f \| --force] | <https://git-scm.com/docs/git-push> | yes | usage |
| [--force-with-lease[=&lt;refname>[:&lt;expect>]] [--force-if-includes]] | <https://git-scm.com/docs/git-push> | yes | usage, lease |
| The + is optional and does the same thing as --force. | <https://git-scm.com/docs/git-push> | yes | `+ref` is the same |
| It can cause the remote repository to lose commits; use it with care. | <https://git-scm.com/docs/git-push> | yes | what it does |
| blindly pushing with --force will lose their work. | <https://git-scm.com/docs/git-push> | yes | other people's work |
| Note that --force applies to all the refs that are pushed | <https://git-scm.com/docs/git-push> | yes | may touch other branches |
| This can leave unreferenced commits dangling in the origin repository. | <https://git-scm.com/docs/git-push> | yes | old commits stay for a time |
| As such, these commits would be removed by a git gc command on the origin repository. | <https://git-scm.com/docs/git-push> | yes | early end: gc on the remote |
| By default, git-receive-pack will run "git maintenance run --auto" after receiving data from git-push and updating refs. | <https://git-scm.com/docs/git-config> | yes | early end: gc starts by itself after a push |
| Prune loose objects older than date (default is 2 weeks ago, overridable by the config variable gc.pruneExpire). | <https://git-scm.com/docs/git-gc> | yes | early end: the usual grace, the owner of the remote can change it |
| This value is true by default in a repository that has a working directory associated with it, and false by default in a bare repository. | <https://git-scm.com/docs/git-config> | yes | the remote has no reflog |
| record when the tips of branches and other references were updated in the local repository. | <https://git-scm.com/docs/git-reflog> | yes | a reflog is local |
| the summary shows the old and new values of the ref in a form suitable for using as an argument to git log | <https://git-scm.com/docs/git-push> | yes | the old ID is printed |
| Suppress all output, including the listing of updated refs, unless an error occurs. | <https://git-scm.com/docs/git-push> | yes | `-q` hides it |
| interacts very badly with anything that implicitly runs git fetch on the remote to be pushed to in the background | <https://git-scm.com/docs/git-push> | yes | lease can be fooled |
| Do everything except actually send the updates. | <https://git-scm.com/docs/git-push> | yes | `-n` changes nothing |
| git reflog [show] [&lt;log-options>] [&lt;ref>] | <https://git-scm.com/docs/git-reflog> | yes | check, usage |
| git show [&lt;options>] [&lt;object>…] | <https://git-scm.com/docs/git-show> | yes | check that a commit is still there, usage |
| Displays references available in a remote repository along with the associated object IDs. | <https://git-scm.com/docs/git-ls-remote> | yes | check of the remote |
| If a force push overwrote branch history, you may be able to recover it on GitHub, including in a private repository. | <https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits> | yes | GitHub: a chance |
| This workflow only works if the previous commit still opens on GitHub. | <https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits> | yes | GitHub: not certain |
| ask a collaborator who still has the commit in a local clone to push it to a new branch. | <https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits> | yes | other clones |

What the three reflogs hold:

- remote: a bare repository keeps none by default.
- the clone that pushes: its remote-tracking ref has one only for what this clone saw. If another person's commits were on the remote and never fetched, neither the commits nor their ID are here.
- other clones: may hold the commits; the tool cannot know.
- the docs do not say that a push writes the reflog of the remote-tracking ref; the trial shows it ("update by push").

Trial in throwaway folders, git 2.98.0, local bare remote:

- the push prints `<old>...<new>`; with `--quiet` it prints nothing.
- undo from a clone that has the old commit, with `git push --force-with-lease=main:<new> origin <old>:refs/heads/main`: worked.
- undo from the pushing clone without the old commit: refused. After `git fetch origin <old id>` it worked; a hosted server may refuse a fetch by ID.
- after `git gc --prune=now` on the remote the old commit was gone there.
- bare `--force-with-lease` was refused as "stale info", and went through after a background `git fetch`.
- `push.default=matching` with `--force` overwrote a second branch.

Options:

- force: `--force`/`-f` (also joined, `-fq`), `+<src>:<dst>`, `--force-with-lease[=...]`, `--mirror`. `--no-force`, `--no-force-with-lease` take it back.
- lease: safe for others' work only with `=<ref>:<expected id>`; `--force-if-includes` adds a check. With `--force` beside it the check is off.
- several refs changed or deleted: `--all`/`--branches`, `--mirror`, `--prune`, `--tags`, `--follow-tags`, `--delete`/`-d`, `:<dst>`, patterns with `*`, `:`/`+:`, several refspecs, no refspec, `--recurse-submodules`.
- nothing sent: `--dry-run`/`-n`.
- place: `<repository>`, `--repo`, `--receive-pack`/`--exec`, and git's own `-C`, `--git-dir`.
- hides the old ID: `--quiet`/`-q`.
- harmless: `-v`, `--progress`, `--porcelain`, `-u`, `--thin`, `-4`, `-6`, `--atomic`, `-o`, `--signed`, `--no-verify`.

**Proposed: IF** some clone, or the remote, still has the old commits; no time can be promised. Only for one named remote and one named branch. Everything else (`--mirror`, `--prune`, delete, tags, matching, no refspec) and a push without force: "not certain".
Check: `git reflog show <remote>/<branch>` for the old ID, `git show --no-patch <old id>` for the commit.
Undo: `git push --force-with-lease=<branch>:<new id> <remote> <old id>:refs/heads/<branch>`.
Losses: commits that others pushed and nobody kept; what others pushed after the forced push, unless the lease is used.
Advice before: `git fetch <remote>` first, so that this clone has everything that is about to be overwritten.
Open: how long a hosting service keeps unreachable commits: not said by GitHub. A branch protection can refuse both the push and the undo.

## 5. `railway volume delete`

| Quote | Page | Checked | Supports |
| --- | --- | --- | --- |
| railway volume &lt;COMMAND> [OPTIONS] | <https://docs.railway.com/cli/volume> | yes | usage |
| railway volume delete --volume my-volume | <https://docs.railway.com/cli/volume> | yes | example |
| When a volume is deleted, it is queued for deletion and will be permanently deleted within 48 hours. You can restore the volume during this period using the restoration link sent via email. | <https://docs.railway.com/volumes/reference> | yes | period and undo |
| After 48 hours, deletion becomes permanent and the volume cannot be restored. | <https://docs.railway.com/volumes/reference> | yes | lost after the period |
| This will permanently delete the volume and all its data. | <https://docs.railway.com/integrations/api/manage-volumes> | yes | contradiction: final |
| Backups can only be restored into the same project + environment | <https://docs.railway.com/volumes/backups> | yes | backups are no certain help |
| Wiping a volume deletes all backups. | <https://docs.railway.com/volumes/backups> | yes | backups go when a volume is wiped |

Options: `--volume`/`-v` (ID or name) names the one volume; without it the choice is not visible. `--yes`/`-y`, `--2fa-code`, `--json` harmless. `--project`/`-p`, `--environment`/`-e`, `--service`/`-s` choose the place. Aliases: `delete` = `remove`, `rm`; `volume` = `volumes`.
**Proposed: IF** the email with the restoration link is at hand. "Within 48 hours" is a longest time, not a promise: no shortest time is said. If the model needs a period, it must say "up to 48 hours", not "at least".
Undo by hand: open the restoration link in the email. No command and no dashboard step is documented.
Check: none documented. `railway volume list` is documented only as "List volumes". The source of the CLI (not documentation, `railwayapp/cli`, `src/commands/volume.rs`) prints "Deletes on:" for a volume that waits for deletion, so the list may show it; do not quote that as a promise.
Contradiction: the API page says the deletion is permanent, the reference page gives up to 48 hours.
Open: who gets the email; whether the volume is attached to its service again; what happens to the backups of a deleted volume. All not said.

## 6. Quotes That Were Found Later

Read on 2026-12-28 as plain text, without the page reader of the project. The quote check has to find them before the rules ship.

| Quote | Page | Supports |
| --- | --- | --- |
| delete remove , rm Delete a volume | <https://docs.railway.com/cli/volume> | `remove` and `rm` are other names of `railway volume delete` |
| Aliases railway volumes | <https://docs.railway.com/cli/volume> | `railway volumes` is another name of `railway volume` |
| VIEW : A virtual table defined by a SQL query. | <https://docs.cloud.google.com/bigquery/docs/reference/rest/v2/tables> | the field `type` shows a view |
| When you specify a value for a flag, the equals sign ( = ) is optional. | <https://docs.cloud.google.com/bigquery/docs/reference/bq-cli-reference> | `--project_id` can be carried over with a space |
| DESTROY_SCHEDULED This version is scheduled for destruction, and will be destroyed soon. | <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys.cryptoKeyVersions> | check after `gcloud kms keys versions destroy` |
| Browse to Entra ID > App registrations , and then select the Deleted applications tab. | <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app> | where the undo by hand starts |
| When you delete a noncurrent object, it becomes soft-deleted. | <https://docs.cloud.google.com/storage/docs/soft-delete> | `gcloud storage rm` of an older version: the answer is the same |
| If you also have Object Versioning enabled on your bucket, deleted live objects become noncurrent | <https://docs.cloud.google.com/storage/docs/soft-delete> | with versioning the object is an older version, and the undo is another one |
| After a partition is deleted, the partition data is retained in accordance with time travel and fail-safe policies | <https://docs.cloud.google.com/bigquery/docs/managing-partitioned-tables> | `bq rm` of a partition: the period is the same |
| You can't restore a deleted external table directly. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | `bq rm -t`: an external table does not come back |
| If you delete a materialized view, you must recreate it . | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-tables> | `bq rm -t`: a materialized view does not come back |
| If a table has, or has had, row-level access policies , only a principal that is granted the bigquery.rowAccessPolicies.overrideTimeTravelRestrictions permission can access historical data for the table. | <https://docs.cloud.google.com/bigquery/docs/time-travel> | note of `bq rm -t`: who can restore such a table |
| ALREADY_EXISTS : a dataset with the same name already exists in the region in which you tried to restore. | <https://docs.cloud.google.com/bigquery/docs/restore-deleted-datasets> | `bq rm -d`: a new dataset with the name stops the undo |
| The output displays the dataset's information such as access control, labels, and location. | <https://docs.cloud.google.com/bigquery/docs/listing-datasets> | check after `bq rm -d`: `bq show` shows a dataset that exists |
| The restore operation overwrites all data on the target instance. | <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/restore> | note of `gcloud sql instances delete`: take a new name |
| The ID of the backup run to restore from or the backup NAME for restore to existing/new instance. | <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore> | the undo needs the name of the backup |
| get-rule --identifier &lt;value> | <https://docs.aws.amazon.com/cli/latest/reference/rbin/get-rule.html> | the command in the note of the three `aws ec2` rules |
| Gets information about a Recycle Bin retention rule. | <https://docs.aws.amazon.com/cli/latest/reference/rbin/get-rule.html> | what that command shows |
| make the retention period for the snapshots the same or longer than the retention period for the AMIs. | <https://docs.aws.amazon.com/ebs/latest/userguide/recycle-bin-factors.html> | note of `aws ec2 deregister-image`: the snapshots can go early |
| gcloud storage ls [PATH …] [--additional-headers=HEADER=VALUE] [--all-versions, -a] | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/ls> | the command in the check and in a note of `gcloud storage rm` |
| Include noncurrent object versions in the listing. | <https://docs.cloud.google.com/sdk/gcloud/reference/storage/ls> | what `--all-versions` shows |
| gcloud storage cp gs:// BUCKET_NAME / OBJECT_NAME # GENERATION_NUMBER gs:// BUCKET_NAME | <https://docs.cloud.google.com/storage/docs/using-versioned-objects> | how an older version comes back |
| git ls-remote [--branches] [--tags] [--refs] [--upload-pack=&lt;exec>] | <https://git-scm.com/docs/git-ls-remote> | the check before `git push --force` |
| The simplest way to push is git push &lt;remote> &lt;branch>. | <https://git-scm.com/docs/git-push> | the first word of `git push` is the remote |
| The format for a refspec is [+]&lt;src>[:&lt;dst>], for example main, main:other, or HEAD^:refs/heads/main. | <https://git-scm.com/docs/git-push> | the undo of `git push --force` names a commit and a branch |
