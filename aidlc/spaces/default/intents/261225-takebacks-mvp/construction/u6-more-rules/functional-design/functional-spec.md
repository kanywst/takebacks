# Functional Specification: `u6-more-rules`

What this unit adds: a rule for each of the 11 collected commands that U4 left out, and `takebacks --list`. For that the form of a rule gets two small additions (BR26.2, BR26.3).

Built on `unit-of-work.md`, `unit-of-work-story-map.md`, `stories.md`, `requirements.md`, `components.md` and `contract-summary.md`, and on the functional design of `u1-first-answers`, `u3-exact-answers` and `u4-release-rules`. The data is defined in `entities.md` and the answers in `rules.md`. This file is the source for the order of the work and for the content of each rule. The quotes stand in `facts-more-rules.md` next to it, together with what was proposed from them. Where a proposal there differs from this file or from `rules.md`, this file and `rules.md` hold.

## Stories

From `stories.md`, this unit implements US2.9 and US5.4.

## Workflows

The numbers go on after W13 of U4. Each rule is added as W11 says. No undo of this unit is tried on a real account. The undo of `git push --force` runs here for free, so W12 applies to it, with a local bare repository as the remote.

### W14. Bringing the Unit In

One pull request for each row, and each one leaves the program complete.

| Order | Group | Rules |
| --- | --- | --- |
| 1 | The list of the commands | BR26.4 |
| 2 | The two additions to the form, shown with test rules first, and `git push` | BR26.2, BR26.3, BR30.1 |
| 3 | AWS | BR27.1 to BR27.3 |
| 4 | Google Cloud | BR28.1 to BR28.5 |
| 5 | Azure and Railway | BR29.1, BR31.1 |

Each one also puts its commands into the table of the README, and its quotes into `docs/sources.md`.

### W15. Listing the Commands

1. The arguments are looked at. IF `--list` is the only one THEN go on. IF it stands with others THEN it is wrong usage, exit code 2.
2. Take every rule of the shipped catalogue, in the order of the catalogue, which is A to Z.
3. Write each command name on a line of its own to standard output.
4. End with exit code 0. IF writing fails THEN the program ends as for every other failed output, exit code 1.

The start of the output, and the text in `--help`:

```text
aws cognito-idp delete-user-pool
aws dynamodb delete-table
aws ec2 delete-snapshot
```

```text
  --list       print the commands that it has a rule for. A rule can cover
               only some options of its command
```

A script can read the list line by line. An empty line, a heading and a count are left out for that reason. `--json` is not offered, because one name on each line needs none.

### W16. Reading a First Word That Says Where

1. Options are read as before.
2. IF the rule has `firstWord` and no word was read as a place yet THEN the word is the place. It is checked for what a shell can make of it, as a thing is, and kept apart from the things.
3. Every other word is a thing and goes through W3 of U1 as before, after the check for signs that are not covered (BR26.2).
4. When a command is shown, the place is copied under the same conditions as a thing (BR13.5). Otherwise its placeholder stays.

## States

Nothing new has a state.

## How to Read the Rule Sheets

As in U4: "harmless", "place", `worse` (the field `worseOption`), "by the person", "before" and "after" mean the same here. No rule here supports `--`. Only `git push` has joined letters. All tools act online, `git push` included, so `sudo` in front of them gives `DON'T KNOW` (BR4.1).

## Rule Sheets: AWS

All have the options of every `aws` command (U3). `--dry-run`, `--cli-input-json`, `--cli-input-yaml` and `--generate-cli-skeleton` are left out (BR19.4).

| Command | Named by | Pattern | Other options | `worse` |
| --- | --- | --- | --- | --- |
| `aws ec2 delete-volume` | `--volume-id` | `<volume-id>` | None | `none` |
| `aws ec2 delete-snapshot` | `--snapshot-id` | `<snapshot-id>` | None | `none` |
| `aws ec2 deregister-image` | `--image-id` | `<image-id>` | `--delete-associated-snapshots` chooses. `--no-delete-associated-snapshots` is harmless | `exists` |

| Command | Undo | Check, before | Check, after |
| --- | --- | --- | --- |
| `delete-volume` | `aws ec2 restore-volume-from-recycle-bin --volume-id <volume-id>` | `aws rbin list-rules --resource-type EBS_VOLUME`: is there a rule that covers this volume? | `aws ec2 list-volumes-in-recycle-bin`: is the volume in the list? |
| `delete-snapshot` | `aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>` | The same with `EBS_SNAPSHOT` and "snapshot" | `aws ec2 list-snapshots-in-recycle-bin`: is the snapshot in the list? |
| `deregister-image` | `aws ec2 restore-image-from-recycle-bin --image-id <image-id>`. With `--delete-associated-snapshots`, before it: `aws ec2 restore-snapshot-from-recycle-bin --snapshot-id <snapshot-id>`, the ID by the person | The same with `EC2_IMAGE` and "image". With `--delete-associated-snapshots` also the one with `EBS_SNAPSHOT` | `aws ec2 list-images-in-recycle-bin`: is the image in the list? With `--delete-associated-snapshots` also the list of the snapshots |

| Command | Notes |
| --- | --- |
| All three | A rule can hold for some tags only, and it has to be "available" to work: `aws rbin get-rule --identifier <rule-id>`, the ID by the person. The list of the Recycle Bin shows the exact end |
| `delete-volume` | A volume of a managed instance is never protected. Restoring needs a right that users do not have by default |
| `delete-snapshot` | Fast snapshot restore stays off after the undo. A snapshot of another AWS service is no longer managed by it. An archived snapshot has to be restored from the archive tier as well |
| `deregister-image` | Only images with EBS volumes can come back. When a snapshot of the image is gone, the image cannot be restored. That can happen early, when the rule for snapshots keeps them for a shorter time than the rule for images. With `--delete-associated-snapshots`: restore every snapshot of the image first |

Lost, when no rule covered it and when the time is over: the volume and its data, the snapshot, or the image.

## Rule Sheets: Google Cloud

The four `gcloud` rules have the options of both `gcloud` rules of U4. In `gcloud kms`, `--keyring` and `--location` are place options too, because every command that is shown takes them.

| Command | Things | Pattern | Other options | `worse` |
| --- | --- | --- | --- | --- |
| `gcloud iam service-accounts delete` | One account | `<account>` | None | `none` |
| `gcloud storage rm` | One or more objects | `gs://<bucket>/<object...>`. Not covered: `*`, `?`, `[`, `]`, `#` | `--continue-on-error` (`-c`) is harmless. Left out: `--recursive` (`-r`, `-R`), `--all-versions` (`-a`), `--read-paths-from-stdin` (`-I`), `--exclude-managed-folders`, the two `--if-` options and `--additional-headers` | `exists` |
| `gcloud kms keys versions destroy` | One version | `<version>` | `--key` chooses, and its value is used in the commands. The rule also tests that `--keyring` and `--location` are there | `none` |
| `gcloud sql instances delete` | One instance | `<instance>` | `--enable-final-backup` chooses. `--final-backup-retention-days` sets the period. `--final-backup-description` and `--async` are harmless. `--no-enable-final-backup` and `--final-backup-expiry-time` are left out | `exists` |

| Command | Undo | Checks | Lost |
| --- | --- | --- | --- |
| `iam service-accounts delete` | `gcloud iam service-accounts undelete <unique-id>`, the number by the person | Nothing can show whether Google allows it | If Google does not allow it, and when it is over: the account and its roles |
| `storage rm` | `gcloud storage restore <object>`, the whole name | Before: `gcloud storage buckets describe gs://<bucket>`: is the time in "soft_delete_policy" above 0? After: `gcloud storage ls --soft-deleted <object>`: is the object in the list? | Without soft delete, and when it is over: the object |
| `kms keys versions destroy` | `gcloud kms keys versions restore <version> --key <key>`, then `gcloud kms keys versions enable <version> --key <key>` | Before: `gcloud kms keys describe <key>`: is "importOnly" missing or false? After: `gcloud kms keys versions describe <version> --key <key>`: is "state" "DESTROY_SCHEDULED"? | Always: data of services that use the key, when they go without it for too long. When it is over: the version, and everything encrypted with it |
| `sql instances delete` | `gcloud sql backups restore <backup-name> --restore-instance <new-instance>`, both by the person | Before, only without the option: `gcloud sql instances describe <instance>`: is "finalBackupConfig" enabled? After: `gcloud sql backups list`: is there a final backup of the instance that succeeded? | Always: its IP address, its backup settings, and its earlier backups unless it was set to keep them. Without a final backup: the instance and its data |

| Command | Notes |
| --- | --- |
| `iam service-accounts delete` | Google says that it does not always work, so do it soon. Before the run, "uniqueId" in `gcloud iam service-accounts describe <account>` is the number that the undo needs. After the run, when the same command still finds an account, a new one has the name, and the undo is no longer possible. These are two notes. Roles that somebody took from the deleted account in the meantime do not come back |
| `storage rm` | The restored object gets a new generation number and the Standard storage class. The undo overwrites an object that has the name by then. If Object Versioning is on, the object became an older version instead, and the undo step finds nothing. `gcloud storage ls --all-versions <object>` shows the older versions, each with its number after a # sign. Copy the one you want, with its number, over the object with `gcloud storage cp`. If the project is deleted, the time can be shorter |
| `kms keys versions destroy` | Until the undo is complete, nothing can be encrypted or decrypted with the version, so do it soon. The time is set when a key is made, and is usually 30 days. "destroyTime" in the check shows the end. If the version was disabled before, leave out the second step |
| `sql instances delete` | The undo needs the name of the backup and not its ID, and `gcloud sql backups list` shows it. The restore overwrites everything in an instance that has the name you give. So take a new name, or the old one only when `gcloud sql instances describe <instance>` finds nothing. A backup can be deleted by hand at any time, and `gcloud sql backups list` shows those that are left. Without a backup: ask Google Cloud Customer Care within 4 days, which is a chance and no promise. An instance can also be set to keep its other backups, and the same list shows them |

`gcloud iam service-accounts undelete` stands in the guide with `beta` and in the reference without it. The rule follows the reference.

### bq rm

| Field | Content |
| --- | --- |
| Things | One table or dataset: `<project>:<name...>`, `<name...>`. Not covered: `$` |
| Chooses | `--table` (`-t`), `--dataset` (`-d`), `--recursive` (`-r`) |
| Harmless | `--force` (`-f`) |
| Place, before the subcommand | `--project_id`, `--location`, carried over |
| Left out | `--model`, `--routine`, `--job` and all other kinds, `--dataset_id`, `--api`, `--bigqueryrc`, and every `=true` or `=false` |
| `worse` | `exists` |
| Undo, table | `bq cp <table>@<time-before> <new-table>`, the time and the new name by the person |
| Undo, dataset | By hand: run the SQL statement `UNDROP SCHEMA` with the name of the dataset, in the location where the dataset was |
| Check, table | Before: `bq show --format=prettyjson <table>`: is "type" "TABLE"? "VIEW", "MATERIALIZED_VIEW" and "EXTERNAL" cannot be restored. After: nothing can show it |
| Check, dataset | After: `bq show --format=prettyjson <dataset>`: does this say that there is none? |
| Lost, table | Always: its permissions, tags and partitioning. If it was a view, a materialized view or an external table: the whole of it |
| Lost, dataset | Always: its tags. If a new dataset has its name: the dataset and everything in it |
| Notes, table | The time is in milliseconds since 1970 and has to lie before the deletion. The new table can have the old name. A table that has or had row-level access policies can be restored only by somebody with a special right |
| Notes, dataset | Views, datasets and routines that were authorized have to be authorized again, and materialized views refreshed. As long as `bq show --format=prettyjson <dataset>` finds nothing, the name is free. A restored dataset cannot be deleted again for 7 days |
| Notes, both | The window is usually 7 days. When it is over, Google's support may still help for 7 more days |

`<table>` and `<dataset>` are the whole name as it was typed. A name of a single part, such as `mytable`, takes the dataset from a setting. The commands that are shown read the same setting, so they still mean the same table.

## Rule Sheet: Azure

### az ad app delete

| Field | Content |
| --- | --- |
| Named by | `--id`, pattern `<id...>`: a client ID, an object ID or a URI |
| Harmless | `--output` (`-o`), `--query`, `--debug`, `--verbose`, `--only-show-errors`, `--change-reference`, `--acquire-policy-token` |
| Left out | `--subscription`, because the page does not list it |
| `worse` | `none` |
| Undo | By hand: in the Microsoft Entra admin center, open "App registrations", then "Deleted applications", select the app and choose "Restore app registration" |
| Check, before | None, because no page that was read says how to see the kind of account. A note says that an app of a personal account cannot be restored |
| Check, after | `az rest --method get --url https://graph.microsoft.com/v1.0/directory/deletedItems/microsoft.graph.application`: is the app in the list? |
| Lost | Always: the Conditional Access policies of its service principal. If the condition fails, and when it is over: the app |
| Notes | The pages differ on whether the service principal comes back with the app, so look for it after the undo. The undo needs an administrator role or the owner of the app |

## Rule Sheet: git

### git push

The options before the subcommand are those of every `git` rule.

| Field | Content |
| --- | --- |
| First word | `<remote>`, may be missing |
| Things | 0 or 1 branch, `<branch...>`. Not covered: `:`, `+`, `*`, `^`, `~` |
| Chooses | `--force` (`-f`), `--force-with-lease` without a value |
| Harmless | `--force-if-includes`, `--verbose` (`-v`), `--quiet` (`-q`), `--progress`, `--porcelain`, `--set-upstream` (`-u`), `--thin`, `--no-thin`, `--atomic`, `--ipv4` (`-4`), `--ipv6` (`-6`), `--no-verify` |
| Left out | `--mirror`, `--all`, `--branches`, `--tags`, `--follow-tags`, `--prune`, `--delete` (`-d`), `--dry-run` (`-n`), `--repo`, `--receive-pack`, `--exec`, `--push-option` (`-o`), `--signed`, `--recurse-submodules`, `--no-force`, `--no-force-with-lease` |
| Joined letters | Yes, tried |
| `worse` | `exists`: `--mirror` and `--delete` |
| Undo | `git push <remote> <old-commit>:refs/heads/rescue`, the commit by the person |
| Check, before | `git ls-remote <remote>`: is the commit that this shows for your branch also in this folder? |
| Check, after | `git show --no-patch <old-commit>`: is the old commit still in this folder? |
| Lost | If no clone has them: the commits that it replaced |
| Notes | The push printed the old commit before the "...". With `--quiet` it does not, and the reflog of the remote's branch, such as "origin/main", may show it. The branch "rescue" has the old commits, and the branch that was overwritten stays as it is. When this folder does not have them, somebody else who fetched them can do the same. Without a branch in the command, settings decide which branches it overwrites, so read what it printed for each |
| Note, only with `--force` | Before the run: fetch first, so that this folder has what is about to be overwritten |
| Note, only with `--force-with-lease` and without `--force` | It protects the work of others only as long as nothing has fetched since you last looked. After a fetch, look at what came in before you push |
| Tried | With the version of git at hand, in a throwaway folder (W12) |

The undo makes a new branch and forces nothing. So it cannot take away what others pushed in the meantime. `facts-more-rules.md` proposed to force the branch back, which can lose new commits.

The two forms are two outcomes with the same first line and the same undo. Only the note about the fetch differs, because a fetch before `--force-with-lease` takes its protection away: git then compares with the new commits of the others and overwrites them. With both options `--force` counts, so its outcome stands first.

The note about the reflog has no command, because the form does not put a remote and a branch into one word when one of them may be missing.

## Rule Sheet: Railway

### railway volume delete

| Field | Content |
| --- | --- |
| Second names | `railway volume remove`, `railway volume rm`, and all three with `railway volumes` |
| Named by | `--volume` (`-v`), pattern `<volume...>` |
| Harmless | `--yes` (`-y`), `--json` |
| Place, carried over | `--project` (`-p`), `--environment` (`-e`), `--service` (`-s`) |
| Left out | `--2fa-code`, because it takes a secret (BR19.4) |
| `worse` | `none` |
| Period | 48 hours. The page says "You can restore the volume during this period" and "After 48 hours, deletion becomes permanent", so the 48 hours are the window. It also says "within 48 hours", which can mean sooner. That is why the answer keeps a condition and the first note |
| Undo | By hand: open the restoration link in the email from Railway |
| Checks | Nothing can show it |
| Lost | Without the email, and when it is over: the volume and its data |
| Notes | Do it at once, because the page says "within 48 hours". Another page of Railway calls the deletion permanent. A backup is no certain way back |

## Names With Signs That Are Not Covered

BR26.2 allows the field only where the answer is also true for a name that hides such a sign behind a variable.

| Rule | What the sign does | Why the answer still holds |
| --- | --- | --- |
| `gcloud storage rm` | `*`, `?` and `[ ]` choose several objects, `#` an older version | Soft delete keeps every deleted object, and a page says it for older versions too |
| `bq rm` | `$` chooses one partition | A page says that a deleted partition is kept as the time travel window says |
| `git push` | `:` and `+` name source and target, or delete a branch | In each case the old commits are where the condition says |

In all three the undo steps show a placeholder in place of the variable, so nobody pastes a step that does not fit.

## Examples

| Command | First line | Exit code |
| --- | --- | --- |
| `aws ec2 delete-volume --volume-id vol-1` | `IF a Recycle Bin rule covered the volume, until at least 1 day after you run it` | 3 |
| `aws ec2 delete-volume --volume-id vol-1 --dry-run` | `DON'T KNOW the option --dry-run is not in the rule for "aws ec2 delete-volume"` | 5 |
| `aws ec2 deregister-image --image-id ami-1 --delete-associated-snapshots` | `IF Recycle Bin rules covered the image and its snapshots, until at least 1 day after you run it` | 3 |
| `gcloud iam service-accounts delete ci@demo.iam.gserviceaccount.com` | `IF Google Cloud still lets you undelete it, until 30 days after you run it` | 3 |
| `gcloud storage rm gs://photos/a.jpg` | `IF soft delete was on for the bucket, until at least 3 days after you run it` | 3 |
| `gcloud storage rm "gs://photos/*"` | `DON'T KNOW the rule does not cover "gs://photos/*"` | 5 |
| `gcloud storage rm -r gs://photos` | `DON'T KNOW the option -r is not in the rule for "gcloud storage rm"` | 5 |
| `gcloud kms keys versions destroy 1 --key k --keyring r --location global` | `IF the key is not for imported versions only, until at least 1 day after you run it` | 3 |
| `gcloud kms keys versions destroy 1` | `DON'T KNOW the rule does not cover "1"` | 5 |
| `gcloud sql instances delete orders --enable-final-backup` | `IF the final backup worked, until 30 days after you run it` | 3 |
| `gcloud sql instances delete orders` | `IF the instance was set to make a final backup, until at least 1 day after you run it` | 3 |
| `bq rm -f -t shop.orders` | `IF it was a standard table, not a view or an external table, until at least 2 days after you run it` | 3 |
| `bq rm -r -f shop` | `IF no new dataset has its name yet, until at least 2 days after you run it` | 3 |
| `bq rm shop.orders` | `DON'T KNOW the rule does not cover "shop.orders"` | 5 |
| `az ad app delete --id 11111111-2222-3333-4444-555555555555` | `IF it is the app of an organization and nobody has deleted it permanently, until 30 days after you run it` | 3 |
| `git push --force origin main`, `git push -f` | `IF some clone still has the commits it replaced` | 3 |
| `git push origin main` | `DON'T KNOW the rule does not cover "main"` | 5 |
| `git push -f origin :main` | `DON'T KNOW the rule does not cover ":main"` | 5 |
| `git push --force origin main topic` | `DON'T KNOW "topic" is not expected after "git push --force origin main"` | 5 |
| `sudo git push -f origin main` | `DON'T KNOW sudo may make git act on another account` | 5 |
| `railway volume delete --volume data` | `IF you have the email with the restoration link, until 2 days after you run it` | 3 |
| `railway volume delete` | `DON'T KNOW the command needs --volume` | 5 |
| `takebacks --list` | The names of the commands | 0 |
| `takebacks --list --json` | On standard error: `takebacks: --list works only by itself` | 2 |

## Open for the Code

Each has a way that needs no decision, so none of them stops the work.

| Point | What to do |
| --- | --- |
| The quotes of section 6 in `facts-more-rules.md` were read without the page reader of the project | The quote check has to find each. IF it does not THEN take the text that the reader shows, or another sentence that carries the same |
| "soft_delete_policy" and "finalBackupConfig" have quotes from two pages | The output quote of a check is the one that names the field, as in U4 |

## Commands Without a Rule After This Unit

None of those in `docs/sources.md`, if every quote is found. These forms stay without an answer:

| Form | Why |
| --- | --- |
| `gcloud storage rm --recursive`, or a whole bucket | The bucket has to be restored with its generation number, then its objects, and managed folders are lost for good. It is a rule of its own, and nobody has collected quotes for each step |
| `git push` with `--mirror`, `--delete` or several branches | It can also delete, and the undo would need a step for each branch |
| `bq rm` of models, routines, jobs and reservations | No page that was read speaks of a way back or says that there is none |

## Entities at a Glance

Derived from `entities.md`, which is the source.

```mermaid
erDiagram
    COMMAND_LIST ||--|{ MORE_RULE : names
    MORE_RULE ||--|| THING_SOURCE : has
    THING_SOURCE ||--o{ PLACEHOLDER : "first word fills"
```

In words: the list names every rule, each rule says where its things stand, and the first word of a command can fill a placeholder.

## Rules at a Glance

Derived from `rules.md`, which is the source.

| Step | Rules | What must never happen |
| --- | --- | --- |
| W11, W14 | BR26.1, BR27.1 to BR31.1 | A promise that no quote carries |
| W15 | BR26.4 | A name on the list that gets "no rule" |
| W16 | BR26.2, BR26.3 | An undo step for one object after a command that took many, or a remote shown as a thing that was lost |

## Corners Looked At

- **Things that others can change:** a new account, dataset or object with the old name, a permanent deletion, and a deleted backup. Each is a condition or a note.
- **An undo that does harm:** `gcloud storage restore` overwrites, which a note says. The restore of an SQL backup overwrites too, so its step asks for a new name. The undo of `git push` overwrites nothing.
- **A setting that the command does not show:** a default key ring gives `DON'T KNOW`, and the settings of a push without a branch are in a note. A `.bigqueryrc` can add flags to `bq rm`, which nothing in the command shows. The answer keeps its condition then.
- **Two versions of a promise:** where two pages differ, the shorter time or the stronger loss is taken (BR19.3): 24 hours for keys, and the IP address of an SQL instance as always lost.
- **A command that does nothing:** `--dry-run` and `--help` stay without an answer (BR19.4).

## What This Changes in Approved Documents

The approved files stay as they are. Where they differ from this one, this one holds.

| Document | Change | Why |
| --- | --- | --- |
| `unit-of-work.md`, U3: "U4 and U6 add data and no logic" | Two fields of the form and one source for a placeholder | `entities.md` of U4 names both as what is missing for `gcloud storage rm` and `git push` |
| `contract-summary.md`, C1 | The option is called `--list` | The contract left the name to this design |
| `contract-summary.md`, C3 | `ThingSource` and `Placeholder` grow. Every rule that exists stays valid, because both fields may be empty | The same |
