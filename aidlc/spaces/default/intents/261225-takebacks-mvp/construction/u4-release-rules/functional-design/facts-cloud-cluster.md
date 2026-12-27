# Facts for the cloud and cluster rules (U4)

Read on 2026-12-27. `Q` lines are word for word; `C` after the label marks a command quote. Each bulleted quote was looked for with an unchanged copy of the project's own `internal/quotecheck/text` code, in the page as fetched with `curl`, and again after a second fetch with a plain, non-browser User-Agent: 258 quotes on 88 pages, all found both times. Changed quotes put in as a test were rejected. Short quotes inside running text and tables, and names of REST fields, were only searched for by hand: copy a quote for a rule from the bullets. All pages used have their text in the plain HTML.

Nothing was run against a cloud or a cluster. Only the undo of `terraform state rm` was tried.

## Shared: gcloud options

Synopsis and flags:

- C [found] `Flag and positional arguments can be intermixed but for consistency are usually displayed positionals first in order, followed by flags in any order.` <https://docs.cloud.google.com/sdk/gcloud/reference/topic/command-conventions>
- Q [found] `Following UNIX convention, if a flag is repeated on the command line, then only the rightmost occurrence takes effect, no diagnostic is emitted.` <https://docs.cloud.google.com/sdk/gcloud/reference/topic/command-conventions>
- Q [found] `All Boolean flags have a --no- prefix variant.` <https://docs.cloud.google.com/sdk/gcloud/reference/topic/command-conventions>
- Q [found] `The = form must be used if value starts with -.` <https://docs.cloud.google.com/sdk/gcloud/reference/topic/command-conventions>
- Q [found] `Each --flags-file arg is replaced by its contents, so normal flag precedence applies.` <https://docs.cloud.google.com/sdk/gcloud/reference/topic/flags-file>

| Option | Effect |
| --- | --- |
| `--account=X`, `--impersonate-service-account=X` | who acts; changes nothing about the answer; carry over |
| `--access-token-file=X` | who acts; carry over (a path, not a secret) |
| `--configuration=X` | place: a named configuration can hold project and account; carry over |
| `--project=X` | place for service accounts by numeric ID, KMS, secrets, SQL; for `projects delete` it only sets the quota project; carry over |
| `--billing-project=X` | quota only; changes nothing |
| `--quiet`, `-q`; `--verbosity=X`; `--format=X`; `--flatten=X`; `--log-http`; `--trace-token=X`; `--user-output-enabled`, `--no-user-output-enabled` | change nothing |
| `--flags-file=X` | can add ANY other flag of the command: leave it out of the list, so it gives `DON'T KNOW` |
| `--help`, `-h`, `--version`, `-v` | nothing is deleted: leave out |

- Before the subcommand: the reference shows `gcloud GROUP | COMMAND [--account=ACCOUNT] ...`, that is, flags after the command. No sentence was found that allows flags directly after `gcloud`. From experience gcloud accepts it, but that is not documented: use `AfterCommand`.
- `--`: not documented for these commands: `SupportsDoubleDash: No`.
- `gcloud alpha ...` and `gcloud beta ...` are other command names: no rule.

## Shared: az options

| Option | Effect |
| --- | --- |
| `--subscription X` | place; carry over. NOT listed for `az ad app delete` |
| `--debug`, `--verbose`, `--only-show-errors`, `--output/-o X`, `--query X` | change nothing |
| `--acquire-policy-token`, `--change-reference X` | "Global Policy Arguments"; change nothing about whether it can be undone. The undo commands accept them too |
| `--help`, `-h` | nothing is deleted: leave out |

- Every example has the options after the command. Nothing documents one directly after `az`: `AfterCommand`.
- `--` is not documented: `SupportsDoubleDash: No`. Long names may be shortened by the parser of az; that is not on these pages, so a shortened name stays `DON'T KNOW`.

## 1. gcloud projects delete (AC2.6.7)

**Proposed:** `IF you can do without some of its data, until 30 days after you run it`. `OnlyIf`, a loss that always applies, period fixed at 30 days. When over: `NO`. Confidence high.

Reason: the project can be restored for 30 days and no setting for that length is documented, but some services may delete sooner, and the restore does not bring back what they deleted.

Way back and period:

- Q [found] `Project owners can restore a deleted project within the 30-day recovery period that begins when the project is shut down.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `During this period, project owners can restore the project.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `After 30 days, the project and all its resources are permanently deleted and can't be recovered.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `This action immediately moves the project into a 30-day recovery period, after which the project and all associated data are permanently deleted.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>

Losses and early end:

- Q [found] `While most resources are recoverable within the 30-day window, some services—such as Cloud Storage and Pub/Sub—might delete resources much sooner.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `These might not be fully recoverable even if the project is restored.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `Some services such as Cloud Storage or Pub/Sub might delete data sooner than 30 days.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `Buckets that don't have soft delete enabled might be deleted immediately when a project is deleted, and might not be restorable.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `If your project is deleted, any bucket that has soft delete enabled is retained for the soft delete retention duration or the Google Cloud project recovery window, whichever time period is shorter.` <https://docs.cloud.google.com/storage/docs/soft-delete>

After the undo (notes):

- Q [found] `You must manually link the project to a Cloud Billing account.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `It can take up to 36 hours for all services within a restored project to become fully functional.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `Some services might need to be restarted manually.` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>

Undo: `gcloud projects undelete <project>`; note that only reads: `gcloud projects describe <project>`.

- C [found] `gcloud projects undelete PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/projects/undelete>
- C [found] `To restore a project, use the gcloud projects undelete command:` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- C [found] `gcloud projects describe PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/projects/describe>
- Q [found] `After you initiate a shutdown, you can use the gcloud projects describe command to track the progress of the 30-day deletion period:` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>
- Q [found] `The output displays the lifecycleState and other project details, as shown in the following example:` <https://docs.cloud.google.com/resource-manager/docs/delete-restore-projects>

Everything needed is in the original command. The person needs `resourcemanager.projects.undelete`.

Options: only the gcloud-wide ones. None makes it worse: `None`.

- C [found] `gcloud projects delete PROJECT_ID_OR_NUMBER [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/projects/delete>

Name: exactly one; an ID or a number.

- Q [found] `It must be 6 to 30 lowercase letters, digits, or hyphens.` <https://docs.cloud.google.com/resource-manager/reference/rest/v1/projects>
- Q [found] `It must be 6 to 30 lowercase ASCII letters, digits, or hyphens.` <https://docs.cloud.google.com/resource-manager/reference/rest/v3/projects>

Doubts: "project owners can restore" could be read as someone else; the person who ran it usually has the right, so a note is enough. Old projects have IDs with a domain (`example.com:my-project`); not on these pages, so leave that form out.

## 2. gcloud iam service-accounts delete

**Proposed:** `IF no new service account has taken its name, until 30 days after you run it`. `OnlyIf` with an `EarlyEndCondition`, period fixed at 30 days. When over: `NO`. Confidence medium-high.

Reason: not `UNTIL`, because the page says "in some cases" and "usually", and names a second condition besides the time.

- Q [found] `If you want to restore a deleted service account, you can undelete it, if it's been 30 days or less since you deleted the service account.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `You can usually undelete a deleted service account if it meets these criteria:` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `The service account was deleted less than 30 days ago.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `There is no existing service account with the same name as the deleted service account.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `However, you cannot undelete the original service account, because the new service account has the same name.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `To address this issue, delete the new service account, then try to undelete the original service account.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `After 30 days, IAM permanently removes the service account.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `Google Cloud cannot recover the service account after it is permanently removed, even if you file a support request.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>

What comes back:

- Q [found] `In contrast, when you delete a service account, then undelete it, the service account's identity does not change, and the service account retains its roles.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>

Undo: `gcloud iam service-accounts undelete <numeric-id>`. It is no longer only in beta: `docs/sources.md` lists the beta form, which still exists.

- C [found] `gcloud iam service-accounts undelete ACCOUNT_ID [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/undelete>
- Q [found] `The deleted service account's unique ID must be provided when using the undelete command.` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/undelete>
- Q [found] `When you undelete a service account, you must provide its numeric ID.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>

Not in the original command: the 21-digit numeric ID, unless the account was named by it. Before the run, `gcloud iam service-accounts describe <account>` gives metadata. After the run, a policy that names the account shows it:

- Q [found] `If you know that a binding in an allow policy includes the deleted service account, you can get the allow policy, then find the numeric ID in the allow policy.` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- Q [found] `Alternatively, you can search your audit logs for the DeleteServiceAccount operation that deleted the service account:` <https://docs.cloud.google.com/iam/docs/service-accounts-delete-undelete>
- C [found] `gcloud projects get-iam-policy PROJECT_ID_OR_NUMBER [--filter=EXPRESSION] [--limit=LIMIT] [--page-size=PAGE_SIZE] [--sort-by=[FIELD,…]] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/projects/get-iam-policy>
- Q [found] `Gets the IAM policy for a project, given a project ID.` <https://docs.cloud.google.com/sdk/gcloud/reference/projects/get-iam-policy>

Check of the condition (AfterRun), and the note with a command that an early end needs: does `gcloud iam service-accounts describe <account>` fail? Then no new one has the name.

- C [found] `gcloud iam service-accounts describe SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe>
- Q [found] `This command shows metadata for a service account.` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe>
- Q [found] `The specified service account does not exist. In this case, you receive a PERMISSION_DENIED error.` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/describe>

Options: only the gcloud-wide ones. `None` makes it worse.

- C [found] `gcloud iam service-accounts delete SERVICE_ACCOUNT [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/delete>
- Q [found] `The account should be formatted either as a numeric service account ID or as an email, like this: 123456789876543212345 or my-iam-account@somedomain.com.` <https://docs.cloud.google.com/sdk/gcloud/reference/iam/service-accounts/delete>

Name: exactly one. Pattern `<name>@<project>.iam.gserviceaccount.com` is certain; default accounts have other domains. For the policy command, `<project>` can be taken from the email.

Doubts: "30 days or less" and "less than 30 days" differ by a moment at the very end. PERMISSION_DENIED also appears when the person lacks the right, so the check is not sharp. No page read says whether the account's KEYS work again: do not claim it either way.

## 3. gcloud storage rm (one object)

**Proposed:** `IF soft delete was on for the bucket, until at least 3 days after you run it`. `OnlyIf`, setup condition, period shortest 3 days, longest 90 days. When over: `NO`. Confidence high for one object `gs://<bucket>/<object>`.

Reason: soft delete can be switched off (0), which is the condition. When it is on, 3 days is the shortest value, the object cannot be removed sooner, and a later change of the policy does not touch it. The 7 days are only the default, so they are no limit.

- Q [found] `You can restore soft-deleted resources during their retention duration.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `During this time, the object or bucket can't be permanently deleted and can be restored.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `The default retention duration is 7 days and you can customize the retention duration between 3 days and 90 days.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `To disable soft delete, you set the retention duration to 0.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `Soft delete is enabled by default for all buckets that support it, with a default retention duration of 7 days.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `Resources that were deleted before the new policy took effect are retained for the retention period that was active at their time of deletion.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `Object Lifecycle Management rules don't affect soft-deleted objects.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `When soft delete is enabled on a bucket, deleting the bucket or the objects within the bucket causes the resources to enter a soft-deleted state instead of being permanently deleted.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `Zonal buckets that use Rapid Bucket don't support soft delete.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `Objects in a soft-deleted state cannot be permanently deleted, and are restorable until their hardDeleteTime.` <https://docs.cloud.google.com/storage/docs/json_api/v1/buckets>

It can last longer, never shorter, when hard deletions are paused:

- Q [found] `If you pause hard deletions for a bucket, the bucket's soft-deleted objects are retained indefinitely, regardless of the retention duration.` <https://docs.cloud.google.com/storage/docs/soft-delete>

Undo: `gcloud storage restore gs://<bucket>/<object>`.

- C [found] `Restore latest soft-deleted version of object in a bucket. gcloud storage restore gs://bucket/file1.txt` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/restore>
- C [found] `To restore a soft-deleted version of an object, use the gcloud storage restore command:` <https://docs.cloud.google.com/storage/docs/use-soft-deleted-objects>
- Q [found] `If you don't specify the generation number, the latest version is restored.` <https://docs.cloud.google.com/storage/docs/use-soft-deleted-objects>

It overwrites a live object of the same name, so say it in a note (`--allow-overwrite` is listed under "BULK RESTORE OPTIONS"; whether one object needs it is not clear):

- Q [found] `If a live object with the same name as a soft-deleted object already exists when you restore the soft-deleted object, the restored object will overwrite the existing live version.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- Q [found] `The overwritten object that was formerly live is then automatically soft-deleted.` <https://docs.cloud.google.com/storage/docs/soft-delete>

**With Object Versioning on, the undo is another one.** The object then becomes noncurrent, not soft-deleted, so `restore` does not find it. A copy of the noncurrent version brings it back. Put this in a note, or offer both steps:

- Q [found] `Cloud Storage retains a noncurrent object version each time you replace or delete a live object version, as long as you don't specify the generation number of the live version.` <https://docs.cloud.google.com/storage/docs/object-versioning>
- Q [found] `Even with Object Versioning disabled, you can make a copy of one of the existing noncurrent versions, which effectively restores the version.` <https://docs.cloud.google.com/storage/docs/object-versioning>
- Q [found] `When you delete a noncurrent object, it becomes soft-deleted.` <https://docs.cloud.google.com/storage/docs/soft-delete>
- C [found] `gcloud storage ls --all-versions gs://BUCKET_NAME` <https://docs.cloud.google.com/storage/docs/using-versioned-objects>

The answer still holds then: a lifecycle rule may delete the noncurrent version, but that only starts its soft-delete time (`MayStartLater: true`).

Check before the run: `gcloud storage buckets describe gs://<bucket> --format="default(soft_delete_policy)"`. The policy that counts is the one at the time of the deletion, so after the run it `ShowsOnlyToday`. Check after the run: `gcloud storage ls gs://<bucket>/<object> --soft-deleted`.

- C [found] `To check the soft delete policy status of a bucket, use the gcloud storage buckets describe command:` <https://docs.cloud.google.com/storage/docs/use-soft-delete>
- C [found] `gcloud storage buckets describe URL [--additional-headers=HEADER=VALUE] [--raw] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/buckets/describe>
- C [found] `To display a list of all the soft-deleted versions of an object in a bucket, use the gcloud storage ls command:` <https://docs.cloud.google.com/storage/docs/use-soft-deleted-objects>
- Q [found] `Displays soft-deleted resources only.` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/ls>

Loss if the condition fails: the object. No sentence says exactly "without soft delete a deleted object is gone"; the nearest are the "instead of being permanently deleted" sentence above and:

- Q [found] `soft delete provides bucket-level protection by retaining all recently deleted live or noncurrent objects.` <https://docs.cloud.google.com/storage/docs/object-versioning>

- C [found] `gcloud storage rm [URLS …] [--additional-headers=HEADER=VALUE] [--all-versions, -a] [--continue-on-error, -c] [--exclude-managed-folders] [--read-paths-from-stdin, -I] [--recursive, -R, -r] [--if-generation-match=GENERATION --if-metageneration-match=METAGENERATION] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm>

| Option | Effect |
| --- | --- |
| `--all-versions`, `-a` | worse: deletes the noncurrent versions too. Each is soft-deleted, but the undo differs. Leave out |
| `--recursive`, `-r`, `-R` | worse: also deletes the bucket and implies `--all-versions`. Leave out |
| `--read-paths-from-stdin`, `-I` | names other things. Leave out |
| `--continue-on-error`, `-c`; `--exclude-managed-folders` | change nothing for one object |
| `--if-generation-match=N`, `--if-metageneration-match=N` | delete only if it matches; change nothing |
| `--additional-headers=X` | arbitrary headers: effect not known. Leave out |

- Q [found] `Recursively delete the contents of buckets or directories that match the path expression.` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm>
- Q [found] `If the path is set to a bucket, like gs://bucket, the bucket is also deleted.` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm>
- Q [found] `This option implies the --all-versions option.` <https://docs.cloud.google.com/sdk/gcloud/reference/storage/rm>

`WorseOption: Exists`.

Name: `gs://<bucket>/<object...>`, one or more. Leave out names with `*`, `?`, `[`, `]` (wildcards) and `#` (a generation number: then a live version is not kept as noncurrent).

- Q [found] `Google Cloud CLI commands interpret object names ending with #NUMERIC_STRING as version identifiers, so including # in object names can make it difficult or impossible to perform operations on such versioned objects using the gcloud CLI.` <https://docs.cloud.google.com/storage/docs/objects>
- Q [found] `Google Cloud CLI commands interpret these characters as wildcards, so including them in object names can make it difficult or impossible to perform wildcard operations.` <https://docs.cloud.google.com/storage/docs/objects>

Doubts: deleting the whole project or the bucket later can change the end (the bucket keeps its own soft-delete time; with a deleted project, the shorter of the two counts). A name that ends in `/` is a folder: leave out.

## 4. gcloud kms keys versions destroy

**Proposed:** `IF the key is not import-only, until at least 24 hours after you run it`. `OnlyIf`, setup condition, period shortest 24 hours, longest 120 days. When over: `NO`. Confidence high on the 24 hours, medium on how to word the condition.

Reason: the default is 30 days, but a key can be created with as little as 24 hours, and an import-only key with 0. The command does not show it. **Conflict:** the reference page of the command itself still says a flat 24 hours. Our "at least 24 hours" is true under both.

- Q [found] `Schedules the given version for destruction in 24 hours.` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/destroy>
- Q [found] `The default scheduled for destruction duration is 30 days.` <https://docs.cloud.google.com/kms/docs/destroy-restore>
- Q [found] `The minimum duration is 24 hours for all keys, except for import-only keys which have a minimum duration of 0.` <https://docs.cloud.google.com/kms/docs/key-states>
- Q [found] `The maximum duration is 120 days.` <https://docs.cloud.google.com/kms/docs/key-states>
- Q [found] `Once specified, the duration for the key cannot be changed.` <https://docs.cloud.google.com/kms/docs/key-states>
- Q [found] `During the scheduled for destruction duration, you can restore a key version to cancel its destruction.` <https://docs.cloud.google.com/kms/docs/destroy-restore>
- Q [found] `There is no way to override this safety fallback.` <https://docs.cloud.google.com/kms/docs/destroy-restore>
- Q [found] `However, after the configured scheduled for destruction duration, destruction isn't reversible.` <https://docs.cloud.google.com/kms/docs/destroy-restore>

Loss when over (or if the condition fails):

- Q [found] `After a key is destroyed, data that was encrypted with the key version can't be decrypted.` <https://docs.cloud.google.com/kms/docs/destroy-restore>
- Q [found] `In some cases, destroying a key can cause encrypted resources to be permanently deleted.` <https://docs.cloud.google.com/kms/docs/destroy-restore>

Exception, for a note only: an imported key can be imported again by someone who still has the material.

- Q [found] `The only exception is key re-import, which lets you restore a previously imported key by providing the same original key material.` <https://docs.cloud.google.com/kms/docs/destroy-restore>

Undo, two steps: `gcloud kms keys versions restore <version> --key --keyring --location`, then `gcloud kms keys versions enable <version> ...`.

- C [found] `gcloud kms keys versions restore VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/restore>
- Q [found] `This moves the version from Scheduled for destruction to Disabled.` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/restore>
- Q [found] `After the restoration request completes, the state of the key version becomes disabled. You must enable the key before it can be used.` <https://docs.cloud.google.com/kms/docs/destroy-restore>
- C [found] `gcloud kms keys versions enable VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/enable>

Check, before or after (both fields are immutable, so it is not only today's state): `gcloud kms keys describe <key> --keyring=<keyring> --location=<location>`: is `importOnly` missing or false? It also shows `destroyScheduledDuration`. Note after the run: `gcloud kms keys versions describe <version> ...` shows `destroyTime`, the exact end.

- C [found] `gcloud kms keys describe (KEY : --keyring=KEYRING --location=LOCATION) [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/describe>
- Q [found] `Returns metadata for the given key.` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/describe>
- Q [found] `Immutable. Whether this key may contain imported versions only.` <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys>
- Q [found] `Immutable. The period of time that versions of this key spend in the DESTROY_SCHEDULED state before transitioning to DESTROYED.` <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys>
- C [found] `gcloud kms keys versions describe VERSION [--attestation-file=ATTESTATION_FILE] [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/describe>
- Q [found] `The time this CryptoKeyVersion's key material is scheduled for destruction.` <https://docs.cloud.google.com/kms/docs/reference/rest/v1/projects.locations.keyRings.cryptoKeys.cryptoKeyVersions>

- C [found] `gcloud kms keys versions destroy VERSION [--key=KEY] [--keyring=KEYRING] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/kms/keys/versions/destroy>

Options: `--key`, `--keyring`, `--location` name the thing (all three carry over). The rest is gcloud-wide. No option sets the period: `None` makes it worse.

Name: exactly one VERSION, a number in every example. Full resource names (`projects/.../cryptoKeyVersions/9`) are not described on this page: leave out.

Doubts: from the REST page, not from the page of the command, it follows that `describe` prints `importOnly`. A version that was already disabled before must not be enabled by the undo: word the second step "if it was enabled before". Requests to use the key fail during the wait.

## 5. gcloud secrets delete

**Proposed:** `NO the documentation says it cannot be undone`. `Documented`. Confidence high.

- Q [found] `This action is irreversible.` <https://docs.cloud.google.com/sdk/gcloud/reference/secrets/delete>
- Q [found] `Delete a secret and destroy all secret versions.` <https://docs.cloud.google.com/sdk/gcloud/reference/secrets/delete>
- Q [found] `Deleting a secret is an irreversible operation.` <https://docs.cloud.google.com/secret-manager/docs/delete-secrets>
- Q [found] `Deleting a secret is permanent: Secret Manager removes the secret, all of its versions, and its metadata, and you can't undo the deletion.` <https://docs.cloud.google.com/secret-manager/docs/secret-backup-and-restore-overview>

New since the first collection: Secret Manager backups. A backup made BEFORE the deletion can be restored to a new secret. This does not undo the deletion, so `NO` stays; offer it as a note.

- Q [found] `With a backup, you can restore the secret, including the payloads of all versions that were enabled or disabled when you created the backup.` <https://docs.cloud.google.com/secret-manager/docs/secret-backup-and-restore-overview>
- Q [found] `A restored secret doesn't keep the Identity and Access Management (IAM) policy, rotation schedule, expiration settings, or Pub/Sub notification topics of the source secret.` <https://docs.cloud.google.com/secret-manager/docs/secret-backup-and-restore-overview>

The restore is documented for the console and REST only; no gcloud command was found on that page, so a note without a command.

- C [found] `gcloud secrets delete SECRET [--etag=ETAG] [--location=LOCATION] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/secrets/delete>

| Option | Effect |
| --- | --- |
| `--etag=X` | deletes only if it matches; changes nothing |
| `--location=X` | place: a regional secret |
| gcloud-wide | see above |

`None` makes it worse. Name: exactly one, an ID or a full identifier:

- Q [found] `ID of the secret or fully qualified identifier for the secret.` <https://docs.cloud.google.com/sdk/gcloud/reference/secrets/delete>

Doubt: the page on delayed destruction speaks about versions, not about deleting the whole secret; the quotes above are newer and clear.

## 6. gcloud sql instances delete

Two cases. The pages for MySQL, PostgreSQL and SQL Server say the same.

### 6a. With `--enable-final-backup`

**Proposed:** `IF you can do without its other backups, until 30 days after you run it` (30 days, or the value of `--final-backup-retention-days`). `OnlyIf`, a loss that always applies. Confidence medium.

- Q [found] `If you take a final backup as part of deleting an instance, then you can use this backup to recover the instance, either by creating an instance from the final backup or by restoring the final backup to an existing instance.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>
- Q [found] `Enables the final backup to be taken at the time of instance deletion.` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete>
- Q [found] `Specifies number of days to retain final backup. The valid range is between 1 and 365. For instances managed by BackupDR, the valid range is between 1 day and 10 years (3653 days). Default value is 30 days.` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete>
- Q [found] `By default, Cloud SQL retains the final backup for 30 days.` <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups>

Losses:

- Q [found] `When you delete an instance, Cloud SQL deletes all resources for the instance, including on-demand backups and automated backups.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>
- Q [found] `If you use a final backup to recover your instance, then your instance might have a different IP address from the original, deleted instance.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>

Ends it early, or no backup at all:

- Q [found] `If you used Cloud Key Management Service to encrypt your instance, but the KMS keys aren't accessible, then after you delete the instance, the status of the final backup is FAILED.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>
- C [found] `You can update the retention settings and the description of a final backup taken before an instance is deleted.` <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/manage-backups-deleted-instance>
- Q [found] `To shorten the retention period of a final backup (set an expiration time that's earlier than the current one), you need the cloudsql.backupRuns.delete permission in addition to cloudsql.backupRuns.update.` <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/manage-backups-deleted-instance>

Undo: `gcloud sql backups restore <backup-name> --restore-instance=<new-instance>`. The backup name is not in the original command; find it with `gcloud sql backups list --filter=instance:<instance>`. Restoring over an EXISTING instance overwrites its data, so the step must name a new one.

- C [found] `The ID of the backup run to restore from or the backup NAME for restore to existing/new instance. To find the NAME, run the following command: $ gcloud sql backups list --filter=instance:{instance}` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore>
- Q [found] `When backup Name is used to restore it lets you restore to an existing instance or a new instance.` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/restore>
- Q [found] `The restore process overwrites all of the current data on the instance, including previous point-in-time recovery (PITR) logs.` <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/restoring>
- C [found] `gcloud sql backups list [--instance=INSTANCE, -i INSTANCE] [--filter=EXPRESSION] [--limit=LIMIT] [--page-size=PAGE_SIZE] [--sort-by=[FIELD,…]] [--uri] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/backups/list>
- Q [found] `This page lists all retained automed and on-demand backups, and the final backup, if available, for your deleted instance.` <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/manage-backups-deleted-instance>

### 6b. Without it

**Proposed:** `NO`, form "only a chance" (`OnlyAChance`). Confidence medium: the pages contradict each other, so this is the answer that promises less.

- Q [found] `All data on an instance, including backups, is permanently lost when that instance is deleted.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>
- Q [found] `If you delete an instance without taking a final backup of the data, then no data recovery is possible.` <https://docs.cloud.google.com/sql/docs/mysql/backup-recovery/backups>

against:

- Q [found] `If you delete an instance accidentally without taking a final backup, then you can request to recover the instance by contacting Cloud Customer Care within 4 days from the time that the instance is deleted.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>
- Q [found] `If the instance can be recovered, then the instance configuration, including IP addresses used before the deletion, are restored.` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>

A setting of the instance can also take a final backup, or keep the old backups, without any flag. So a note should say to look with `gcloud sql backups list --filter=instance:<instance>`; the setting is shown by `gcloud sql instances describe <instance>` before the run.

- Q [found] `If the instance-level final backup setting is enabled, then Cloud SQL takes a final backup by using the instance setting; to delete the instance without taking a final backup, you must first disable the instance-level setting (for example, gcloud sql instances patch INSTANCE_NAME --no-final-backup).` <https://docs.cloud.google.com/sql/docs/mysql/delete-instance>
- Q [found] `When this parameter is set to true, Cloud SQL retains backups of the instance even after the instance is deleted.` <https://docs.cloud.google.com/sql/docs/mysql/admin-api/rest/v1/instances>
- C [found] `gcloud sql instances describe INSTANCE [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/describe>
- Q [found] `Displays configuration and metadata about a Cloud SQL instance.` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/describe>

### Options and name

- C [found] `gcloud sql instances delete INSTANCE [--async] [--enable-final-backup] [--final-backup-description=FINAL_BACKUP_DESCRIPTION] [--final-backup-expiry-time=FINAL_BACKUP_EXPIRY_TIME | --final-backup-retention-days=FINAL_BACKUP_RETENTION_DAYS] [GCLOUD_WIDE_FLAG …]` <https://docs.cloud.google.com/sdk/gcloud/reference/sql/instances/delete>

| Option | Effect |
| --- | --- |
| `--enable-final-backup` | chooses the case |
| `--no-enable-final-backup` | exists by the convention "All Boolean flags have a --no- prefix variant"; makes it worse. Leave out |
| `--final-backup-retention-days=N` | sets the period, 1 to 365 (3653 with BackupDR). Allow 1 to 365. Without `--enable-final-backup` its effect is not described: `DON'T KNOW` |
| `--final-backup-expiry-time=T` | a date; the rule form cannot turn it into a period. Leave out |
| `--final-backup-description=X`, `--async` | change nothing |

`WorseOption: Exists`. Name: exactly one instance ID; the project is not part of it.

Doubts for 6a: (1) what applies when the instance setting and the flags differ is unclear ("the selection you make when you delete your instance must match"); (2) anyone with the right can delete or shorten the final backup, so strictly there is also an early end; (3) replicas have no final backup. If a simple rule is wanted, ship 6b for commands without the flag and let the flag give `DON'T KNOW`.

## 7. az keyvault delete

**Proposed:** `IF nobody purges the vault first, until at least 7 days after you run it`. `OnlyIf`; early end (purge), setup condition (soft-delete on), and a loss that always applies; period shortest 7 days, longest 90 days. When over: `NO`. Confidence high.

Reason: 7 to 90 days, default 90, not visible in the command. Soft-delete cannot be switched off once it is on, but purge protection is off by default, so a privileged person can end it at any time.

- Q [found] `Once a secret, key, certificate, or key vault is deleted, it remains recoverable for a configurable period of 7 to 90 calendar days.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `If no configuration is specified, the default recovery period is set to 90 days to provide users with sufficient time to notice an accidental secret deletion and respond.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `The retention policy interval can only be configured during key vault creation and can't be changed afterwards.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `When creating a new key vault, soft-delete is on by default. Once soft-delete is enabled on a key vault, it can't be disabled.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>

Early end:

- Q [found] `Purge protection is an optional Key Vault behavior and is not enabled by default.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `When purge protection is on, a vault or an object in the deleted state can't be purged until the retention period passes.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `The POST operation triggers the immediate and irrecoverable deletion of that vault.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `This level guarantees the recoverability of the deleted entity during the retention interval, unless a Purge operation is requested, or the subscription is cancelled.` <https://learn.microsoft.com/en-us/rest/api/keyvault/secrets/get-deleted-secret/get-deleted-secret?view=rest-keyvault-secrets-7.4>

Setup condition (old vaults):

- Q [found] `If a key vault does not have soft-delete protection enabled, deleting a key deletes it permanently.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>

Loss that always applies:

- Q [found] `When a Key Vault is soft-deleted, services that are integrated with the Key Vault are deleted.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `Recovering a soft-deleted Key Vault does not restore these services.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `For example: Azure RBAC roles assignments and Event Grid subscriptions.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>

When over:

- Q [found] `Unless a key vault or key vault object is recovered, at the end of the retention interval the service performs a purge of the soft-deleted key vault or key vault object and its content.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>

Undo: `az keyvault recover --name <vault>` plus `--subscription` if it was given. Resource group and location are optional.

- C [found] `az keyvault recover [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name] [--no-wait] [--resource-group]` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>
- Q [found] `Recover a previously deleted Vault or HSM for which soft delete was enabled.` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>
- C [found] `az keyvault recover --subscription <subscription-id> -n <vault-name>` <https://learn.microsoft.com/en-us/azure/key-vault/general/key-vault-recovery>

Check before: `az keyvault show --name <vault>`: is `enableSoftDelete` true? `enablePurgeProtection` true means nobody can purge it early, and `softDeleteRetentionInDays` gives the length. Check after, and the note for the early end: `az keyvault show-deleted --name <vault>` (`scheduledPurgeDate`).

- C [found] `az keyvault show [--hsm-name] [--name] [--resource-group]` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>
- Q [found] `Show details of a Vault or HSM.` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>
- Q [found] `Property to specify whether the 'soft delete' functionality is enabled for this key vault.` <https://learn.microsoft.com/en-us/rest/api/keyvault/keyvault/vaults/get?view=rest-keyvault-keyvault-2024-11-01>
- Q [found] `Property specifying whether protection against purge is enabled for this vault.` <https://learn.microsoft.com/en-us/rest/api/keyvault/keyvault/vaults/get?view=rest-keyvault-keyvault-2024-11-01>
- C [found] `az keyvault show-deleted [--acquire-policy-token] [--change-reference] [--hsm-name] [--location] [--name]` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>
- Q [found] `Show details of a deleted Vault or HSM.` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>
- Q [found] `The scheduled purged date.` <https://learn.microsoft.com/en-us/rest/api/keyvault/keyvault/vaults/get-deleted?view=rest-keyvault-keyvault-2022-07-01>

- C [found] `az keyvault delete [--acquire-policy-token] [--change-reference] [--hsm-name] [--name] [--no-wait] [--resource-group]` <https://learn.microsoft.com/en-us/cli/azure/keyvault?view=azure-cli-latest>

| Option | Effect |
| --- | --- |
| `--name`, `-n` | names the thing |
| `--hsm-name` | names another kind of thing, a managed HSM. Leave out |
| `--resource-group`, `-g` | finds the vault; the undo accepts it too |
| `--no-wait` | changes nothing |

`None` makes it worse. One vault per command, in an option.

- Q [found] `Alphanumerics and hyphens` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules>

(3 to 24 characters, one vault; the table row is not one quote.)

Doubts: the undo needs special rights ("Only a specifically privileged user can restore"). One line of the overview says "a set period of time, 90 days", against "7 to 90" elsewhere; 7 promises less.

## 8. az keyvault secret delete

**Proposed:** `IF nobody purges the secret first, until at least 7 days after you run it`. `OnlyIf`; early end, setup condition; period shortest 7 days, longest 90 days. When over: `NO`. Confidence high.

The quotes on the period, the purge and the setup are those of section 7; the first and the last name secrets. Two more:

- Q [found] `Second, a user must purge the object in the soft-deleted state.` <https://learn.microsoft.com/en-us/azure/key-vault/general/soft-delete-overview>
- Q [found] `When soft-delete is enabled on your key vault (which is now the default), this command moves the secret to a soft-deleted state rather than permanently deleting it.` <https://learn.microsoft.com/en-us/azure/key-vault/general/key-vault-recovery>
- Q [found] `Delete all versions of a secret.` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>

The command is marked deprecated, but it is still documented and works the same:

- Q [found] `The az keyvault secret delete command is deprecated.` <https://learn.microsoft.com/en-us/azure/key-vault/general/key-vault-recovery>

Undo: `az keyvault secret recover --vault-name <vault> --name <secret>`.

- C [found] `az keyvault secret recover [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>
- Q [found] `Recovers the deleted secret in the specified vault.` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>
- Q [found] `This operation can only be performed on a soft-delete enabled vault.` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>

Check before: `az keyvault show --name <vault>` (section 7). Check after and note: `az keyvault secret show-deleted --vault-name <vault> --name <secret>` shows `scheduledPurgeDate` and `recoveryLevel`.

- C [found] `az keyvault secret show-deleted [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>
- Q [found] `The Get Deleted Secret operation returns the specified deleted secret along with its attributes.` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>
- Q [found] `If it contains 'Purgeable', the secret can be permanently deleted by a privileged user; otherwise, only the system can purge the secret, at the end of the retention interval.` <https://learn.microsoft.com/en-us/rest/api/keyvault/secrets/get-deleted-secret/get-deleted-secret?view=rest-keyvault-secrets-7.4>
- Q [found] `The time when the secret is scheduled to be purged, in UTC` <https://learn.microsoft.com/en-us/rest/api/keyvault/secrets/get-deleted-secret/get-deleted-secret?view=rest-keyvault-secrets-7.4>

- C [found] `az keyvault secret delete [--acquire-policy-token] [--change-reference] [--id] [--name] [--vault-name]` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>

| Option | Effect |
| --- | --- |
| `--name`, `-n` | names the thing |
| `--vault-name` | names the vault (place); carry over |
| `--id` | names the thing by its URL. The undo wants another one, the "recovery id" (`/deletedsecrets/`). Leave out |

- Q [found] `The recovery id of the secret. If specified all other 'Id' arguments should be omitted.` <https://learn.microsoft.com/en-us/cli/azure/keyvault/secret?view=azure-cli-latest>

`None` makes it worse. One secret, 1 to 127 letters, digits and hyphens.

Doubts: "Recovers the deleted secret to the latest version." does not say clearly whether older versions come back. Do not claim that they do. If the whole VAULT is deleted afterwards, the vault has to be recovered first.

## 9. az group delete

**Proposed:** `NO the documentation says it cannot be undone`. `Documented`. Confidence high.

- Q [found] `Resource group deletion is irreversible.` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>
- Q [found] `No, you can't recover a deleted resource group.` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>

Note: single resources may be restorable on their own, and support may help. Both are only a chance.

- Q [found] `However, you might be able to restore some recently deleted resources.` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>
- Q [found] `Recovery of deleted resources isn't possible under all circumstances.` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>

What is lost:

- Q [found] `When you delete a resource group, Resource Manager determines the order to delete resources.` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/delete-resource-group>

- C [found] `az group delete --name --resource-group [--acquire-policy-token] [--change-reference] [--force-deletion-types {Microsoft.Compute/virtualMachineScaleSets, Microsoft.Compute/virtualMachines, Microsoft.Databricks/workspaces}] [--no-wait] [--yes]` <https://learn.microsoft.com/en-us/cli/azure/group?view=azure-cli-latest>

| Option | Effect |
| --- | --- |
| `--name`, `-n`, `--resource-group`, `-g` | four spellings of one option; name the thing |
| `--yes`, `-y`; `--no-wait` | change nothing |
| `--force-deletion-types`, `-f` | force delete; the answer is `NO` already. Allowed words: the three in the usage line |

`None` makes `NO` worse. One group; the name can also come from `az configure --defaults group=<name>`, then none is in the command: `DON'T KNOW`. Name rule, 1 to 90 characters:

- Q [found] `Underscores, hyphens, periods, parentheses, and letters or digits as defined by the Char.IsLetterOrDigit function` <https://learn.microsoft.com/en-us/azure/azure-resource-manager/management/resource-name-rules>

Doubt: none on the answer.

## 10. az ad app delete

**Proposed:** `IF nobody deletes it for good first, until 30 days after you run it`. `OnlyIf`; early end, setup condition (not an app of a personal Microsoft account); period fixed at 30 days. When over: `NO`. Confidence medium-high.

- Q [found] `After you delete an app registration, the app remains in a suspended state for 30 days.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>
- Q [found] `During that 30-day window, the app registration can be restored, along with all its properties.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>
- Q [found] `When deleted, apps are moved to a temporary container and can be restored within 30 days.` <https://learn.microsoft.com/en-us/graph/api/application-delete?view=graph-rest-1.0>
- Q [found] `Neither you nor Microsoft customer support can restore a permanently deleted application or an application deleted more than 30 days ago.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>

Early end:

- Q [found] `You can manually permanently delete an application from your organization.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>
- Q [found] `A permanently deleted application can't be restored by you, another administrator, or by Microsoft customer support.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>

Setup condition:

- Q [found] `This functionality only applies to applications associated to a directory.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>
- Q [found] `It isn't available for applications from a personal Microsoft account, which can't be restored.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>

The service principal goes too, and the pages contradict each other on whether it comes back. So name it as something that may need its own restore:

- Q [found] `Deleting an application will also delete its service principal object in the application's home directory.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-remove-app>
- Q [found] `Additionally, restoring an application doesn't automatically restore the associated service principal automatically.` <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0>
- Q [found] `However, if there were any organization-specific settings such as permission consents and user and group assignments for a certain organization stored in Enterprise applications for the application's home tenant, they're restored alongside the app registration.` <https://learn.microsoft.com/en-us/entra/identity-platform/howto-restore-app>

Undo: there is no `az ad app restore` in the reference. Two ways:

1. By hand (recommended): Microsoft Entra admin center, App registrations, Deleted applications, Restore app registration.
2. `az rest --method post --url https://graph.microsoft.com/v1.0/directory/deletedItems/<object-id>/restore`

- Q [found] `To restore an application from the Microsoft Entra admin center, browse to Entra ID > App registrations > Deleted applications.` <https://learn.microsoft.com/en-us/entra/architecture/recover-from-deletions>
- Q [found] `Select the application registration to restore, and then select Restore app registration.` <https://learn.microsoft.com/en-us/entra/architecture/recover-from-deletions>
- C [found] `POST /directory/deletedItems/{id}/restore` <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-restore?view=graph-rest-1.0>
- C [found] `az rest --uri --url [--acquire-policy-token] [--body] [--change-reference] [--headers] [--method {delete, get, head, options, patch, post, put}] [--output-file] [--resource] [--skip-authorization-header] [--uri-parameters --url-parameters]` <https://learn.microsoft.com/en-us/cli/azure/reference-index?view=azure-cli-latest>

`<object-id>` is not always in the original command: `--id` may be an identifier URI, the application ID or the object ID.

Check after, and the note for the early end: `az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application`: is the app in the list? It also gives the object ID.

- C [found] `GET /directory/deletedItems/microsoft.graph.application` <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-list?view=graph-rest-1.0>
- Q [found] `Retrieve a list of recently deleted directory objects from deleted items.` <https://learn.microsoft.com/en-us/graph/api/directory-deleteditems-list?view=graph-rest-1.0>

Check before: `az ad app show --id <id>`: `signInAudience`. "Associated to a directory" is not the same as this field, so this check settles the setup condition only in part.

- C [found] `az ad app show --id` <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest>

- C [found] `az ad app delete --id [--acquire-policy-token] [--change-reference]` <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest>
- Q [found] `Identifier uri, application id, or object id.` <https://learn.microsoft.com/en-us/cli/azure/ad/app?view=azure-cli-latest>

Options: `--id` names the thing (exactly one). The page does not list `--subscription`: leave it out. The rest is az-wide. `None` makes it worse.

Doubts: (1) multitenant and personal-account apps are kept longer than 30 days ("Application objects are not hard deleted automatically even after 30 days when"), so 30 days is safe. (2) The Graph address differs in national clouds. (3) The `az rest` form is put together from two pages, neither of which shows it whole; the step by hand is fully quoted. (4) The way back needs a role such as Application Administrator or owner.

## Shared: kubectl options

- C [found] `kubectl delete ([-f FILENAME] | [-k DIRECTORY] | TYPE [(NAME | -l label | --all)])` <https://kubernetes.io/docs/reference/kubectl/generated/kubectl_delete/>

| Option | Effect on `delete TYPE NAME...` |
| --- | --- |
| `--context X`, `--cluster X`, `--user X`, `--kubeconfig X`, `-s/--server X` | place; carry over |
| `-n/--namespace X` | place for a PVC (carry over); means nothing for a namespace or a PV |
| `--as X`, `--as-group X`, `--as-uid X`, `--as-user-extra X`, `--certificate-authority X`, `--client-certificate X`, `--client-key X`, `--tls-server-name X`, `--insecure-skip-tls-verify`, `--proxy-url X` | who acts and how to connect; needed again by the undo; change nothing |
| `--token X`, `--username X`, `--password X` | the same, but secrets: never repeat the value |
| `--cascade X` | about dependents; changes nothing for these two kinds |
| `--ignore-not-found`, `--wait`, `--timeout X`, `-o/--output X`, `-i/--interactive`, `--grace-period N`, `--now`, `--request-timeout X`, `--cache-dir X`, `--disable-compression`, `--match-server-version`, `--warnings-as-errors`, `--profile X`, `--profile-output X`, `--storage-driver-*` | change nothing |
| `--force` | warns of data loss. Leave out |
| `--all`, `-A/--all-namespaces`, `-l/--selector`, `--field-selector`, `-f/--filename`, `-k/--kustomize`, `-R/--recursive`, `--raw` | name other or more things: worse. Leave out |
| `--dry-run X` | `client` and `server` delete nothing. Leave out |
| `--kuberc X` | a file of preferences; its effect on options is not known. Leave out |
| `-h/--help`, `--version` | nothing is deleted: leave out |

Before the subcommand: documented only by an example, for `-n`:

- C [found] `kubectl -n my-ns delete pod,svc --all` <https://kubernetes.io/docs/reference/kubectl/quick-reference/>

The parent options are "inherited", so the same place is likely for all of them, but no sentence was found. `Anywhere` for `-n` and `AfterCommand` for the rest is what the quotes carry. `--` is not documented for `delete`.

- Q [found] `If true, immediately remove resources from API and bypass graceful deletion. Note that immediate deletion of some resources may result in inconsistency or data loss and requires confirmation.` <https://kubernetes.io/docs/reference/kubectl/generated/kubectl_delete/>

Other names of a kind of resource, read on 2026-12-27 for this unit. The sentence and both rows were found with the quote check:

- Q [found] `Resource types are case-insensitive and you can specify the singular, plural, or abbreviated forms.` <https://kubernetes.io/docs/reference/kubectl/>
- The table "Resource types" on the same page has the rows `namespaces ns v1 false Namespace` and `persistentvolumeclaims pvc v1 true PersistentVolumeClaim`: name, short name, version, whether it stands in a namespace, kind.

## 11. kubectl delete namespace

**Proposed:** `NO way back is mentioned in the documentation`. `NotMentioned`. Confidence high.

- Q [found] `This deletes everything under the namespace!` <https://kubernetes.io/docs/tasks/administer-cluster/namespaces/>
- C [found] `kubectl delete namespaces <insert-some-namespace-name>` <https://kubernetes.io/docs/tasks/administer-cluster/namespaces/>
- Q [found] `This delete is asynchronous, so for a time you will see the namespace in the Terminating state.` <https://kubernetes.io/docs/tasks/administer-cluster/namespaces/>

Pages read, none mentions a way back:

- <https://kubernetes.io/docs/tasks/administer-cluster/namespaces/>
- <https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/>
- <https://kubernetes.io/docs/reference/kubectl/generated/kubectl_delete/>

Loss: everything in the namespace. Volumes with the reclaim policy Retain stay (section 12), a note at most.

Options: see above; `None` makes `NO` worse. Name: one or more; an example in the reference deletes two kinds with two names. Label form:

- Q [found] `As a result, all namespace names must be valid RFC 1123 DNS labels.` <https://kubernetes.io/docs/concepts/overview/working-with-objects/namespaces/>

Spellings `namespace` and `namespaces` are on the pages read; the short form `ns` and `namespace/NAME` are not on the page of `delete`, so treat them as further command names only with their own quote.

## 12. kubectl delete pvc

**Proposed:** `IF the reclaim policy of its volume was Retain`. `OnlyIf`, setup condition, no period. Confidence high.

Reason: with Retain the data stays, but only a manual recovery is described. With Delete, the default for dynamic volumes, the volume goes too.

- Q [found] `With the "Retain" policy, if a user deletes a PersistentVolumeClaim, the corresponding PersistentVolume will not be deleted.` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>
- Q [found] `Instead, it is moved to the Released phase, where all of its data can be manually recovered.` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>
- Q [found] `For dynamically provisioned PersistentVolumes, the default reclaim policy is "Delete".` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>

Loss if the condition fails:

- Q [found] `This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>
- Q [found] `For volume plugins that support the Delete reclaim policy, deletion removes both the PersistentVolume object from Kubernetes, as well as the associated storage asset in the external infrastructure.` <https://kubernetes.io/docs/concepts/storage/persistent-volumes/>

Undo, by hand; no single command is documented. The administrator creates a new volume on the same storage and a new claim:

- Q [found] `If you want to reuse the same storage asset, create a new PersistentVolume with the same storage asset definition.` <https://kubernetes.io/docs/concepts/storage/persistent-volumes/>
- Q [found] `But it is not yet available for another claim because the previous claimant's data remains on the volume.` <https://kubernetes.io/docs/concepts/storage/persistent-volumes/>

Check, before and after: `kubectl get pv`: the reclaim policy of the volume whose CLAIM is `<namespace>/<claim>`. After the run a kept volume is `Released`; if it is missing, it is gone. Not carried over: `-n`, because volumes have no namespace.

- C [found] `List the PersistentVolumes in your cluster: kubectl get pv` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>
- C [found] `Display one or many resources.` <https://kubernetes.io/docs/reference/kubectl/generated/kubectl_get/>
- Q [found] `In the preceding output, you can see that the volume bound to claim default/claim3 has reclaim policy Retain.` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>
- Q [found] `This list also includes the name of the claims that are bound to each volume for easier identification of dynamically provisioned volumes.` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>

Useful BEFORE the run (it writes, so a note in words only):

- C [found] `kubectl patch pv <your-pv-name> -p '{"spec":{"persistentVolumeReclaimPolicy":"Retain"}}'` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>

Note: while a Pod still uses the claim, the removal waits. No page says the deletion can be called off then.

- Q [found] `If a user deletes a PVC in active use by a Pod, the PVC is not removed immediately.` <https://kubernetes.io/docs/concepts/storage/persistent-volumes/>

Options: see above. `WorseOption: Exists` (`--all`, `-l`, `-A`). Name: one or more; DNS subdomain name.

- Q [found] `The name of a PersistentVolumeClaim object must be a valid DNS subdomain name.` <https://kubernetes.io/docs/concepts/storage/persistent-volumes/>

Doubts: spellings `pvc`, `persistentvolumeclaim(s)`: the page of `delete` does not list short names. The policy `Recycle` scrubs the volume, so only `Retain` counts. An administrator can remove a kept volume at any time; the pages give no end, so no period.

## 13. helm uninstall (AC2.7.2)

The pages are for Helm 4 (4.3 on this computer); the Helm 3 pages differ only in `--wait`, `--cascade` wording and the colour and cache options.

### 13a. Without `--keep-history`

**Proposed:** `NO the documentation says it cannot be undone`. `Documented`. Confidence high. This is a stronger form than "not mentioned", and there is a sentence for it:

- Q [found] `Note that because releases are now deleted by default, it is no longer possible to rollback an uninstalled resource.` <https://helm.sh/docs/intro/using_helm/>
- Q [found] `It removes all of the resources associated with the last release of the chart as well as the release history, freeing it up for future use.` <https://helm.sh/docs/helm/helm_uninstall/>
- Q [found] `In Helm 3, deletion removes the release record as well.` <https://helm.sh/docs/intro/using_helm/>

### 13b. With `--keep-history`

**Proposed:** `IF you can do without the data in the volumes it removed`. `OnlyIf`, a loss that always applies, no period. Never `NO`. Confidence medium-high.

Reason: the release can be brought back with `helm rollback`, which creates the resources again. All resources are removed first, so what was stored in them is not covered by any sentence that promises it back.

- Q [found] `remove all associated resources and mark the release as deleted, but retain the release history` <https://helm.sh/docs/helm/helm_uninstall/>
- Q [found] `Because Helm tracks your releases even after you've uninstalled them, you can audit a cluster's history, and even undelete a release (with helm rollback).` <https://helm.sh/docs/intro/quickstart/>
- Q [found] `If the flag --keep-history is provided, release history will be kept.` <https://helm.sh/docs/intro/quickstart/>

Loss (from the Kubernetes page, for a claim that belongs to the chart):

- Q [found] `This means that a dynamically provisioned volume is automatically deleted when a user deletes the corresponding PersistentVolumeClaim.` <https://kubernetes.io/docs/tasks/administer-cluster/change-pv-reclaim-policy/>
- Q [found] `This will uninstall my-podinfo from Kubernetes, which will remove all resources associated with the release as well as the release history.` <https://helm.sh/docs/intro/quickstart/>

Undo: `helm rollback <release> <revision>`. **The revision must be given**: without one, Helm goes to the release BEFORE the uninstalled one, and with only one revision it has none to go to (read in the Helm source, not run). The revision to use is the last one in the history. It is not in the original command.

- C [found] `helm rollback <RELEASE> [REVISION] [flags]` <https://helm.sh/docs/helm/helm_rollback/>
- Q [found] `If this argument is omitted or set to 0, it will roll back to the previous release.` <https://helm.sh/docs/helm/helm_rollback/>
- Q [found] `To see revision numbers, run 'helm history RELEASE'.` <https://helm.sh/docs/helm/helm_rollback/>

Note with a command: `helm history <release>`. Also `helm list --uninstalled` shows whether the history is still there.

- C [found] `helm history RELEASE_NAME [flags]` <https://helm.sh/docs/helm/helm_history/>
- Q [found] `History prints historical revisions for a given release.` <https://helm.sh/docs/helm/helm_history/>
- C [found] `Using helm list --uninstalled will only show releases that were uninstalled with the --keep-history flag.` <https://helm.sh/docs/intro/using_helm/>

### Options and name

- C [found] `helm uninstall RELEASE_NAME [...] [flags]` <https://helm.sh/docs/helm/helm_uninstall/>

| Option | Effect |
| --- | --- |
| `--keep-history` | chooses the case |
| `--cascade X` | what happens to dependents. `background` and `foreground` change nothing. `orphan` leaves things running, which a rollback may collide with: allow only without `--keep-history` |
| `--description X`, `--ignore-not-found`, `--timeout X`, `--wait[=X]`, `--no-hooks`, `--debug` | change nothing |
| `--dry-run` | nothing is removed. Leave out |
| `-n/--namespace X`, `--kube-context X`, `--kubeconfig X`, `--kube-apiserver X` | place; carry over |
| `--kube-as-user X`, `--kube-as-group X`, `--kube-ca-file X`, `--kube-tls-server-name X`, `--kube-insecure-skip-tls-verify` | who acts and how to connect; the undo accepts them too |
| `--kube-token X` | a secret: never repeat the value |
| `--burst-limit N`, `--qps N`, `--color X`, `--colour X`, `--content-cache X`, `--registry-config X`, `--repository-cache X`, `--repository-config X` | change nothing |
| `-h/--help` | leave out |

`WorseOption: Exists` for 13b, because the usual form `--keep-history=false` would switch it off again (not on the page, but typical for these switches). No sentence was found that allows flags directly after `helm`: `AfterCommand`. `--` is not documented.

Name: one or more releases (`RELEASE_NAME [...]`). The source of Helm allows small letters, digits, `-` and `.`, at most 53 characters:

- Q [found] `invalid release name, must match regex %s and the length must not be longer than 53` <https://raw.githubusercontent.com/helm/helm/main/pkg/chart/v2/util/validate_name.go>

(That last quote is Go source, not documentation. Do not ship it.)

Doubts: (1) not tried, as no cluster was to be used. That a rollback works on an uninstalled release is documented by one sentence, and the source of `helm rollback` has no check that forbids it. (2) A volume with Retain, or made by a StatefulSet template, may survive, so the condition is on the careful side. (3) Hooks can have deleted more. (4) `HELM_DRIVER=memory` keeps nothing; too rare to show. (5) A later uninstall without the flag removes the history, which is strictly an early end; if it is added, the note command above covers it.

## Shared: terraform options

- C [found] `Usage: terraform [global options] <subcommand> [args]` <https://developer.hashicorp.com/terraform/cli/commands>
- Q [found] `To allow that, Terraform supports a global option -chdir=... which you can include before the name of the subcommand you intend to run:` <https://developer.hashicorp.com/terraform/cli/commands>
- Q [found] `This means that any files that Terraform would normally read or write in the current working directory will be read or written in the given directory instead.` <https://developer.hashicorp.com/terraform/cli/commands>

`-chdir=DIR` is place, stands ONLY directly after `terraform` (tried: `terraform state -chdir=. list` fails), and is written with `=`. The other two global options, `-help` and `-version`, do nothing to the state: leave out. Options have one dash; two dashes worked in the trial but are not documented.

## 14. terraform state rm (AC2.7.3)

**Proposed:** `IF you have the backup file and nothing has changed the state since`. `OnlyIf`, setup condition, no period. Confidence high; tried for real.

Reason: a backup is always written and brings the state back exactly. But the push needs `-force`, always, and `-force` throws away every later change of the state. So never `YES` or `UNTIL`.

- Q [found] `All terraform state subcommands that modify the state write backup files.` <https://developer.hashicorp.com/terraform/cli/commands/state>
- Q [found] `Note that backups for state modification can not be disabled.` <https://developer.hashicorp.com/terraform/cli/commands/state>
- Q [found] `Otherwise, backups are still written to disk and the CLI usage is the same as if it were local state.` <https://developer.hashicorp.com/terraform/cli/commands/state>
- Q [found] `The remote object continues to exist but is no longer managed by Terraform.` <https://developer.hashicorp.com/terraform/cli/commands/state/rm>
- Q [found] `Write state data: Run the terraform state push command to write state files to the configured backend.` <https://developer.hashicorp.com/terraform/cli/state/recover>

What `-force` can discard:

- Q [found] `If you disable the safety checks and are pushing state, the destination state will be overwritten.` <https://developer.hashicorp.com/terraform/cli/commands/state/push>
- Q [found] `A higher serial suggests that data is in the destination state that isn't accounted for in the local state being pushed.` <https://developer.hashicorp.com/terraform/cli/commands/state/push>
- Q [found] `Both of these safety checks can be disabled with the -force flag. This is not recommended.` <https://developer.hashicorp.com/terraform/cli/commands/state/push>

Until it is undone, do not run apply:

- Q [found] `This means that although the objects will still continue to exist in the remote system, a subsequent terraform plan will include an action to create a new object for each of the "forgotten" instances.` <https://developer.hashicorp.com/terraform/cli/commands/state/rm>

Undo: `terraform state push -force <backup-file>`. The file name is not in the original command: `terraform.tfstate.<unix time>.backup`, in the folder of the state (see the trial).

- C [found] `Usage: terraform state push [options] PATH` <https://developer.hashicorp.com/terraform/cli/commands/state/push>
- Q [found] `-force - Disable the safety checks for differing lineage and higher remote serial.` <https://developer.hashicorp.com/terraform/cli/commands/state/push>

Check after the run: `terraform state pull`: is its `serial` exactly one higher than in the backup file? Then nothing has changed since (seen in every trial; the "one higher" is not documented).

- C [found] `Usage: terraform state pull [options]` <https://developer.hashicorp.com/terraform/cli/commands/state/pull>
- Q [found] `The terraform state pull downloads and outputs state information from a remote state or local state.` <https://developer.hashicorp.com/terraform/cli/commands/state/pull>

Other way back, without `-force`, when the state HAS changed since: `terraform import <address> <id>`, one object at a time. It needs the ID of the real object and the resource in the configuration.

- C [found] `Usage: terraform import [options] ADDRESS ID` <https://developer.hashicorp.com/terraform/cli/commands/import>
- Q [found] `Import will find the existing resource from ID and import it into your Terraform state at the given ADDRESS.` <https://developer.hashicorp.com/terraform/cli/commands/import>

- C [found] `Usage: terraform state rm [options] ADDRESS...` <https://developer.hashicorp.com/terraform/cli/commands/state/rm>

| Option | Effect |
| --- | --- |
| `-chdir=DIR` (before `state`) | place; carry over |
| `-var X`, `-var-file=X` | may be needed again by the undo, which accepts them; change nothing |
| `-lock=false`, `-lock-timeout=X` | change nothing |
| `-ignore-remote-version` | remote backends only; changes nothing; the undo accepts it |
| `-backup=X` | says where the backup goes. Leave out: one page says `-backup=-` switches it off, another that it cannot be switched off |
| `-state=X`, `-state-out=X` | another state file; `state push` has no such option, so the undo does not fit. Leave out |
| `-dry-run` | nothing is removed. Leave out |

- Q [found] `You can use -backup=- (that is, set the filename to just the ASCII dash character) to disable the creation of backup files altogether.` <https://developer.hashicorp.com/terraform/language/backend/local>

`WorseOption: Exists` (`-backup=-`, by the quote; in the trial it still wrote a backup).

Name: one or more resource addresses, e.g. `aws_instance.web`, `aws_instance.web[3]`, `module.foo`, `module.foo[0].aws_instance.web["key"]`.

- Q [found] `A resource address is a string that identifies zero or more resource instances in your overall configuration.` <https://developer.hashicorp.com/terraform/cli/state/resource-addressing>

### The trial (2026-12-27)

Terraform v1.17.3 and OpenTofu v1.13.13, both already installed, darwin_arm64; local state, two `terraform_data` resources, a new folder under `$TMPDIR`, removed afterwards. Nothing installed, no container, no account. The same result in both:

```text
terraform init; terraform apply -auto-approve
terraform state rm terraform_data.a
  -> terraform.tfstate has serial 2 and only b; terraform.tfstate.1798380253.backup has serial 1 and a, b
terraform state push terraform.tfstate.1798380253.backup
  -> exit 1: Failed to write state: cannot import state with serial 1 over newer state with serial 2
terraform state push -force terraform.tfstate.1798380253.backup
  -> exit 0; a is back with the same id; terraform plan: no changes
```

- `-force` is needed every time, even directly afterwards, because `state rm` itself raises the serial.
- A later change is lost: after `state rm`, an `apply` that changed b and created c, then `push -force`, the state had a and the OLD b; c was gone from the state while the object would still exist. The push keeps the replaced state in `terraform.tfstate.backup` (local state).
- Without the undo, the next `apply` created a second object for a, with a new id.
- Several addresses in one command: one backup, and one push brings all back. Two commands in a row: two backups; the OLDER one brings both back.
- `-chdir=sub`: the backup is in `sub/`, and `terraform -chdir=sub state push -force <file>` takes the path from there.
- Another workspace: the backup is in `terraform.tfstate.d/<workspace>/`; the push has to be done in the same workspace.
- `terraform import` worked without `-force`; the following plan wanted to update a in place (this built-in resource does not import its input).
- `-backup=-` and `-backup=my.bak`: the first still wrote the usual timestamped file, the second wrote `my.bak`.

Not tried: a remote backend. For `tried`: `terraform 1.17.3`, 2026-12-27.

## 15. terraform destroy

**Proposed:** `NO way back is mentioned in the documentation`. `NotMentioned`. Confidence high.

- Q [found] `The terraform destroy command deprovisions all objects managed by a Terraform configuration.` <https://developer.hashicorp.com/terraform/cli/commands/destroy>
- C [found] `Usage: terraform destroy [options]` <https://developer.hashicorp.com/terraform/cli/commands/destroy>
- Q [found] `Destroy mode: creates a plan whose goal is to destroy all remote objects that currently exist, leaving an empty Terraform state.` <https://developer.hashicorp.com/terraform/cli/commands/plan>

Pages read, none mentions a way back:

- <https://developer.hashicorp.com/terraform/cli/commands/destroy>
- <https://developer.hashicorp.com/terraform/cli/commands/apply>
- <https://developer.hashicorp.com/terraform/cli/commands/plan>
- <https://developer.hashicorp.com/terraform/cli/state/recover> (it is about the state only, not the objects)

Nearest sentence, about a failed run:

- Q [found] `Terraform does not automatically roll back a partially-completed apply.` <https://developer.hashicorp.com/terraform/cli/commands/apply>

Notes: a new `terraform apply` creates new, empty objects. The state backup does not bring objects back. Some vendors keep a deleted object for a while (see the other rules), which only that vendor's rule can say.

- Q [found] `For that reason, this command accepts most of the options that terraform apply accepts, although it does not accept a plan file argument and forces the selection of the "destroy" planning mode.` <https://developer.hashicorp.com/terraform/cli/commands/destroy>

| Option | Effect |
| --- | --- |
| `-chdir=DIR` (before `destroy`) | place |
| `-target=ADDRESS` | fewer objects; the answer stays the same |
| `-auto-approve`, `-input=false`, `-compact-warnings`, `-no-color`, `-json`, `-lock=false`, `-lock-timeout=X`, `-parallelism=N`, `-refresh=false`, `-minimal-refresh`, `-var X`, `-var-file=X` | change nothing |
| `-state=X`, `-state-out=X`, `-backup=X` | legacy, local only: which state and backup file; the answer stays the same |
| `-refresh-only`, `-replace=X`, `-invoke=X`, `-destroy` | do not fit this command, or not described for it. Leave out |

"Most of the options" is not a list, so an option on the `apply` page may still not work here; that is harmless, as the command then fails.

`None` makes `NO` worse. Things: `Nowhere` (no name; an extra word is not accepted).

Doubt: none on the answer.

## Changes for docs/sources.md

- `gcloud iam service-accounts undelete` exists without `beta`.
- `gcloud storage rm`: the soft-delete quote gives a shortest length of 3 days; versioning needs another undo.
- `gcloud kms keys versions destroy`: 30 days is only the default; the shortest is 24 hours, and 0 for import-only keys.
- `gcloud sql instances delete`: the one quote there is not the whole truth; see 6b.
- `helm uninstall`: there is a sentence that says a rollback is not possible, and one (quick start) that says it is with the history.
- `terraform state rm`: the undo needs `-force`.
