# Functional Specification: `u4-release-rules`

What this unit adds: the rules for the cloud, cluster, local and hosting commands of the first release. It adds data in the form that exists, and corrects the program in two small places (BR19.8, BR19.9).

Built on `unit-of-work.md`, `unit-of-work-story-map.md`, `stories.md`, `requirements.md`, `components.md` and `contract-summary.md`, and on the functional design of `u1-first-answers` and `u3-exact-answers`. The data is defined in `entities.md` and the answers in `rules.md`. This file is the source for the order of the work and for the content of each rule. The quotes stand in three files next to this one: `facts-aws.md`, `facts-cloud-cluster.md` and `facts-local.md`. They hold what was found and what was proposed. Where a proposal there differs from this file or from `rules.md`, this file and `rules.md` hold.

## Stories

From `stories.md`, this unit implements US2.6, US2.7 and US2.8. The stories of the answers themselves are built, and each new rule gets their tests without writing them again.

## Workflows

The numbers go on after W10 of U3.

### W11. Adding a Rule

1. Take the case and its answer from `rules.md`, and its quotes from the file with the facts.
2. Write the expected first line and exit code for each case, for an unknown option, for each value replaced by a variable and for an added variable without quotes. The test fails, because there is no rule.
3. Write the rule: one file for one command, with its second names (BR19.2).
4. Run the tests that go over the whole catalogue: the form is complete (BR11.1), no unknown word makes an answer better (BR14.6), and commands with placeholders are safe to paste (BR13.5).
5. For a limit, test just before, at and just after its end.
6. When the undo runs here for free, try it (W12).
7. Add the quotes to `docs/sources.md` (BR19.7), and run the quote check for the pages of this rule.

### W12. Trying an Undo

1. Make a new temporary folder, and in it only throwaway data.
2. Keep a copy or a hash of what should come back.
3. Run the command as the rule's example has it, and after it the undo steps as the rule shows them, with the values a person has to fill in taken from the checks and notes of the same rule.
4. Compare. Write down the program, its version, the date and the result.
5. Remove the folder.

IF a step fails or something that the answer promises is missing, THEN the rule is changed until it says what really happened, or it does not ship.

### W13. Bringing the Rules In

The unit goes in as several pull requests, each for one group below, and each one leaves the program complete. The order puts first what can be tried here.

| Order | Group | Rules |
| --- | --- | --- |
| 0 | The two corrections, one pull request each, with a test rule first | BR19.8, BR19.9 |
| 1 | Local and hosting | BR24.1 to BR25.4 |
| 2 | Cluster and infrastructure | BR23.1 to BR23.5 |
| 3 | AWS | BR20.1 to BR20.8 |
| 4 | Google Cloud and Azure | BR21.1 to BR22.3 |

## States

Nothing new has a state. A result changes with time as `functional-spec.md` of U3 says.

## How to Read the Rule Sheets

- "Harmless" options change nothing. "Place" options are carried over to every command that is shown.
- `<...>` is a placeholder. "By the person" means that the command does not hold the value, so the placeholder stays.
- A name pattern is tried from left to right. `<x...>` takes the rest.
- `worse` is the field `worseOption` (BR12.2). No rule here supports `--` unless its sheet says so.
- A command to run stands only in a command row, where it gets the place options and has its quote. A text around it never tells a person to run another one.
- "Before" and "after" say whether a check is for before or after the run.

## Rule Sheets: Local and Hosting

`git`, `docker` and `rm` act on this machine, so `sudo` in front of them is allowed. All other tools act online (BR4.1).

### git

Place options before the subcommand: `-C` with the placeholder `<folder>`, carried over. `--git-dir` and `--work-tree` are known and not carried over, because the page shows them with `=` only. `--no-pager`, `-P`, `--paginate`, `-p`, `--no-advice` and `--no-optional-locks` are harmless there. `-c` and everything else is left out: `-c` can switch off what the undo needs.

| | `git reset` | `git branch` | `git stash drop` | `git stash clear` | `git clean` |
| --- | --- | --- | --- | --- | --- |
| Things | 0 or 1 commit, `<commit...>` | One or more branches, `<branch...>` | 0 or 1 entry, `<entry...>` | None are named | 0 or more paths, `<path...>` |
| Chooses | `--hard` | `-D`, `--delete` (`-d`), `--force` (`-f`) | None | None | `--dry-run` (`-n`) |
| Harmless | `--quiet` (`-q`), `--no-quiet`, `--refresh`, `--no-refresh`, `--no-recurse-submodules` | `--quiet` (`-q`) | `--quiet` (`-q`) | None | `--force` (`-f`), `-d`, `-x`, `-X`, `--exclude` (`-e`) with a value, `--quiet` (`-q`), `--interactive` (`-i`) |
| `--` | No: paths follow, and then it fails | Yes, tried | Yes, tried | Yes, tried | Yes, tried |
| Joined letters | No | Yes, tried | No | No | Yes, documented |
| `worse` | `exists`: `--recurse-submodules` | `not-known` | `none` | `none` | `none` |

`git clean -f -f` gives a repeated option and so `DON'T KNOW`. That is an option given twice (BR4.6), and no story asks for more.

The answer for `git reset` follows mockup 3c:

| Field | `git reset --hard` | `git branch -D` |
| --- | --- | --- |
| Undo | `git reflog`, then `git branch rescue <commit-from-the-reflog>` | `git branch <branch> <last-commit>`, the commit by the person |
| Check, before | `git status --short`: does this print nothing? it does not show ignored files | None |
| Check, after | Nothing can show it | `git show --no-patch <last-commit>`: is the commit still there? |
| Lost | Uncommitted changes, and any untracked or ignored files it overwrote | If git has cleaned up: the commits that only this branch had |
| Notes | The three of mockup 3c about the 30 days, each with `git config --get gc.reflogExpireUnreachable`. An ignored file that is in the way is overwritten too. If the setting "submodule.recurse" is on, submodules are reset as well. The branch "rescue" has the old commits, and your own branch stays where it is | The deletion prints the last commit. If the branch was checked out in this folder, this shows it as well: `git reflog`. `git config --get gc.pruneExpire` shows how long git keeps such commits, and no output means its default of 2 weeks, counted from the age of the commit |

| Field | `git stash drop`, `git stash clear` | `git clean` |
| --- | --- | --- |
| Lost | The stash entry, or every stash entry of the repository | Every file it deleted that git did not track |
| Notes | `git fsck --unreachable` lists what git has not cleaned up yet. An entry is a commit there, and git can apply such a commit like an entry. For `drop`: the command printed the commit of the entry | None |
| Pages read | None needed | The page of `git clean`, and the chapter "Stashing and Cleaning" of Pro Git |

The trials of `facts-local.md` moved the branch back in another way. The steps of mockup 3c and those of `git branch -D` were run on 2026-12-27 with git 2.98.0 in a throwaway repository, from another folder with `-C`: all four commits came back. W12 repeats them for the finished rule.

### gh repo delete

| Field | Content |
| --- | --- |
| Things | 0 or 1 repository: `https://github.com/<owner>/<name>`, `github.com/<owner>/<name>`, `<owner>/<name>`, `<name>` |
| Harmless | `--yes`, `--accept-cascading-deletion-of-private-forks` |
| `worse` | `none` |
| Undo | By hand: on GitHub, open the settings of the account or organization that owned it, then "Deleted repositories", and click "Restore" |
| Checks, before | `gh repo view <repository> --json isFork`: is it false? `gh repo view <repository> --json forkCount`: is it 0? Without a name, the same without `<repository>` |
| Check, after | Nothing can show it with a command |
| Lost | Always: team permissions. If it was in a fork network: the repository |
| Notes | This is about github.com. A server of your own can have other rules. It can take up to an hour until it can be restored. In an organization only an owner can restore it. Deleting a private repository also deletes its forks |
| Tried | Not on a real account |

One command with both fields would need a comma, which a command of a rule may not have.

### npm unpublish, docker compose down, rm

| | `npm unpublish` | `docker compose down` | `rm` |
| --- | --- | --- | --- |
| Things | 0 or 1 package: `@<scope>/<package>`, `<package>`. A version belongs to `<package>` | 0 or more services, `<service>` | One or more paths, `<path...>` |
| Chooses | `--dry-run` | `--volumes` (`-v`) | None |
| Harmless | `--force` (`-f`) | `--remove-orphans`, `--rmi` with `all` or `local`, `--timeout` (`-t`) with a value | `-r`, `-R`, `--recursive`, `-d`, `--dir`, `-f`, `--force`, `-i`, `-I`, `--interactive`, `-v`, `--verbose`, `--one-file-system`, `--preserve-root`, `--no-preserve-root`, `-x`, `-P` |
| Left out | `--registry`, `--workspace`, `--otp` and all other settings | `--dry-run`, and every option before `down` | `-W`, which brings files back on macOS, `--help`, `--version` |
| `--` | No | No | Yes |
| Joined letters | No | No | Yes |
| `worse` | `none` | `none` | `none` |
| Lost | The published package, and the same version can never be published again | Everything in the volumes of this project | Everything that was deleted, unless a recovery happens to work |
| Notes | After all versions are gone, 24 hours have to pass before a new one | Volumes that are "external" are never removed | None |

`-r`, `-R` and `--recursive` are one option with three spellings, and so are the other pairs. `rm -r -R` is therefore a repeated option and gives `DON'T KNOW`.

`docker compose -f other.yml down -v` has an option inside the command name. No name fits, so it gives `no-rule` (BR12.6).

## Rule Sheets: Cluster and Infrastructure

### kubectl

Options of both rules. `-n` may stand anywhere, all others stand after the command.

| Kind | Options |
| --- | --- |
| Place | `--namespace` (`-n`), `--context`, `--cluster`, `--user`, `--kubeconfig`, `--server` (`-s`), `--as`, `--as-group`, `--as-uid` |
| Harmless with a value | `--cascade`, `--timeout`, `--output` (`-o`), `--grace-period`, `--request-timeout`, `--cache-dir` |
| Harmless switches | `--ignore-not-found`, `--wait`, `--interactive` (`-i`), `--now`, `--disable-compression`, `--match-server-version`, `--warnings-as-errors` |

Everything else in the list of `facts-cloud-cluster.md` is left out, above all `--force`, `--all`, `-l`, `-A`, `-f`, `-k` and `--dry-run`.

| | `kubectl delete namespace` | `kubectl delete pvc` |
| --- | --- | --- |
| Second names | `namespaces`, `ns` | `persistentvolumeclaim`, `persistentvolumeclaims` |
| Things | One or more namespaces, `<namespace>` | One or more claims, `<claim>` |
| `worse` | `none`: every option only names more or acts sooner, and the answer is `NO` already | `exists`: `--all` and `-l` name others |
| Undo | None | By hand: make a new PersistentVolume with the same storage asset, and a new claim |
| Checks | None | Before and after, `kubectl get pv`: is the reclaim policy of the volume with your claim "Retain"? |
| Lost | Everything in the namespace | Without Retain: the volume and its data |
| Notes | Volumes with the reclaim policy Retain are kept | After the run a kept volume is "Released". When it is not in the list, it is gone |

The quote for the names is "Resource types are case-insensitive and you can specify the singular, plural, or abbreviated forms." on the overview page of kubectl. Its table gives `ns` and `pvc`. Both texts were found with the quote check on 2026-12-27.

`kubectl get pv` gets the place options too. `-n` means nothing for volumes and does no harm there.

### helm uninstall

| Field | Content |
| --- | --- |
| Things | One or more releases, `<release>` |
| Chooses | `--keep-history` |
| Place | `--namespace` (`-n`), `--kube-context`, `--kubeconfig`, `--kube-apiserver`, `--kube-as-user`, `--kube-as-group`, `--kube-ca-file`, `--kube-tls-server-name` |
| Harmless | `--cascade` with `background` or `foreground` only, `--description`, `--timeout`, `--ignore-not-found`, `--wait`, `--no-hooks`, `--debug` |
| `worse` | `exists`: `--keep-history=false` could follow |
| Undo, with the history | `helm rollback <release> <revision>`, the revision by the person |
| Note, with the history | `helm history <release>`: use the last revision in this list, because without a number Helm goes to the one before it |
| Lost | Without the history: the release, its resources and its history. With it: the data in the volumes it removed |
| Tried | Not on a real account, because no cluster may be used |

### terraform state rm

| Field | Content |
| --- | --- |
| Things | One or more addresses, `<address...>` |
| Harmless | `-var`, `-var-file`, `-lock-timeout`, `-lock` with `true` or `false`, `-ignore-remote-version` |
| Place, not carried over | `-chdir`, before the subcommand, see `entities.md` |
| Left out | `-backup`, `-state`, `-state-out`, `-dry-run` |
| `worse` | `exists`: `-backup=-` |
| Undo | `terraform state push -force <backup-file>`, the file by the person |
| Check, after | `terraform state pull`: is this the same as the backup file, apart from what you removed and the number "serial"? |
| Notes | The command writes a backup to disk. With local state it lies next to the state, and its name ends in ".backup". The undo discards every change of the state since, so do not use it when something has changed. Run no apply until it is undone, because it would create the objects again. When the state has changed, import the objects one at a time instead |
| Lost | If something has changed since: those changes, when you use the undo |
| Tried | `terraform 1.17.3`, 2026-12-27 |

The quote for the check says that the command outputs the state. So the person compares the whole content, and no meaning is given to the serial number, which no page explains far enough.

### terraform destroy

| Field | Content |
| --- | --- |
| Things | None are named |
| Harmless | `-target`, `-auto-approve`, `-input`, `-compact-warnings`, `-no-color`, `-json`, `-lock`, `-lock-timeout`, `-parallelism`, `-refresh`, `-var`, `-var-file` |
| Place, not carried over | `-chdir`, as above |
| `worse` | `none` |
| Lost | Every object that this configuration manages, or only the chosen ones and what depends on them |
| Pages read | The four in `facts-cloud-cluster.md`, section 15 |
| Note | Some vendors keep a deleted object for a while. Ask about the vendor's own delete command |

## Rule Sheets: AWS

All have the options of every `aws` command (U3). `--dry-run`, `--cli-input-json`, `--cli-input-yaml` and `--generate-cli-skeleton` are left out (BR19.4).

| Command | Named by | Pattern | Other options | `worse` |
| --- | --- | --- | --- | --- |
| `aws secretsmanager delete-secret` | `--secret-id` | `<secret...>` | `--recovery-window-in-days` sets the period. `--force-delete-without-recovery` chooses. `--no-force-delete-without-recovery` is harmless | `exists` |
| `aws s3 rb` | The word | `s3://<bucket>` | `--force` chooses | `exists` |
| `aws dynamodb delete-table` | `--table-name` | `<table>`. An ARN does not fit, because its region would be missing in the commands that are shown | None | `none` |
| `aws rds delete-db-instance` | `--db-instance-identifier` | `<instance>` | `--skip-final-snapshot`, `--final-db-snapshot-identifier`, `--no-delete-automated-backups` and `--delete-automated-backups` choose. `--no-skip-final-snapshot` is harmless | `exists` |
| `aws ec2 terminate-instances` | `--instance-ids`, one value | `<instance-id>` | `--force`, `--no-force`, `--skip-os-shutdown`, `--no-skip-os-shutdown` are harmless | `none` |
| `aws cognito-idp delete-user-pool` | `--user-pool-id` | `<user-pool-id>` | None | `none` |
| `aws logs delete-log-group` | `--log-group-name` | `<log-group...>` | None | `none` |
| `aws organizations close-account` | `--account-id` | `<account-id>` | None | `none` |

`--force` and `--skip-os-shutdown` of `terminate-instances` can lose data that was not written yet. The answer is `NO` with and without them, so `none` is right. A note says it.

| Command | Undo | Checks | Notes |
| --- | --- | --- | --- |
| `secretsmanager delete-secret` | `aws secretsmanager restore-secret --secret-id <secret>` | None, there is no condition | Until it is restored, nobody can read the secret. `aws secretsmanager describe-secret --secret-id <secret>` shows "DeletedDate". The page also says "When you delete a replica, it is deleted immediately", so do not count on the time for a replica in another Region |
| `s3 rb` | None | None | With `--force`: a bucket with versioning is not deleted, and its old versions stay. Its objects are then a case of their own |
| `dynamodb delete-table` | `aws dynamodb restore-table-from-backup --target-table-name <table> --backup-arn <backup-arn>`, the ARN by the person | Before: `aws dynamodb describe-continuous-backups --table-name <table>`: is "PointInTimeRecoveryStatus" "ENABLED"? After: `aws dynamodb list-backups --backup-type SYSTEM`: is there a backup of your table? | "ContinuousBackupsStatus" is always "ENABLED" and does not count |
| `rds delete-db-instance`, final snapshot | `aws rds restore-db-instance-from-db-snapshot --db-instance-identifier <instance> --db-snapshot-identifier <snapshot>`, the snapshot from the option | None: nobody can check what a person can do without | `aws rds describe-db-snapshots --db-snapshot-identifier <snapshot>`: the snapshot is complete when it says "available" |
| `rds delete-db-instance`, kept backups only | `aws rds restore-db-instance-to-point-in-time --source-dbi-resource-id <resource-id> --target-db-instance-identifier <instance> --use-latest-restorable-time`, the resource ID by the person | Before: `aws rds describe-db-instances --db-instance-identifier <instance>`: is "BackupRetentionPeriod" above 0? After: `aws rds describe-db-instance-automated-backups`: is your instance in the list with the status "retained"? | The same command shows the resource ID, and until when there is something to restore |
| `rds delete-db-instance`, nothing kept | None | None | Contact AWS Support at once. A manual snapshot taken earlier, if there is one, is still there: `aws rds describe-db-snapshots --snapshot-type manual`. An Aurora instance keeps its data in the cluster |
| `ec2 terminate-instances` | None | None | A volume that was not set to go with the instance is still there. `aws ec2 list-volumes-in-recycle-bin` shows volumes that a Recycle Bin rule kept |
| `cognito-idp delete-user-pool` | By hand: contact AWS Support with the ID of the user pool | Nothing can show it | Until then, nobody can sign in with it |
| `logs delete-log-group` | None | None | None |
| `organizations close-account` | By hand: sign in to the management account, open a case of the type "Account and billing", and ask to reopen the member account | Nothing can show it | `aws organizations describe-account --account-id <account-id>` shows the state of the account |

The filter form of the last two `rds` commands in `facts-aws.md` has the signs `=` and `,`, which a command of a rule may not have (BR11.1). The form without a filter shows more, and the question says what to look for.

## Rule Sheets: Google Cloud and Azure

Options of both `gcloud` rules, all after the command: `--account`, `--impersonate-service-account`, `--configuration` and `--project` are place options, `--billing-project`, `--verbosity`, `--format`, `--flatten`, `--quiet` (`-q`), `--log-http`, `--user-output-enabled` and `--no-user-output-enabled` are harmless. `--flags-file`, `--access-token-file` and `--trace-token` are left out.

Options of all `az` rules, all after the command: `--subscription` is a place option, `--output` (`-o`), `--query`, `--change-reference`, `--debug`, `--verbose`, `--only-show-errors` and `--acquire-policy-token` are harmless.

| Command | Named by | Pattern | Other options | `worse` |
| --- | --- | --- | --- | --- |
| `gcloud projects delete` | The word | `<project>` | None | `none` |
| `gcloud secrets delete` | The word | `projects/<project>/secrets/<secret>`, `<secret>` | `--etag` is harmless, `--location` is a place | `none` |
| `az keyvault delete` | `--name` (`-n`) | `<vault>` | `--resource-group` (`-g`) and `--no-wait` are harmless. The undo works without the group, and `show-deleted` does not know it. `--hsm-name` is left out | `none` |
| `az keyvault secret delete` | `--name` (`-n`) | `<secret>` | `--vault-name` chooses, and its value is used in the commands. `--id` is left out | `none` |
| `az group delete` | `--name` (`-n`, `--resource-group`, `-g`) | `<group>` | `--yes` (`-y`), `--no-wait` and `--force-deletion-types` (`-f`) are harmless | `none` |

| Command | Undo | Checks | Notes |
| --- | --- | --- | --- |
| `gcloud projects delete` | `gcloud projects undelete <project>` | None | `gcloud projects describe <project>` shows the state. After the undo, link the project to its billing account again. It can take up to 36 hours until everything works |
| `gcloud secrets delete` | None | None | A backup that was made before can be restored to a new secret |
| `az keyvault delete` | `az keyvault recover --name <vault>` | Before: `az keyvault show --name <vault>`: is "enableSoftDelete" true? After: `az keyvault show-deleted --name <vault>`: is the vault shown? | Somebody with the right to purge can end it at any time, unless purge protection is on. `az keyvault show-deleted --name <vault>` shows "scheduledPurgeDate", the end |
| `az keyvault secret delete` | `az keyvault secret recover --vault-name <vault> --name <secret>` | Before: `az keyvault show --name <vault>`: is "enableSoftDelete" true? After: `az keyvault secret show-deleted --vault-name <vault> --name <secret>`: is the secret shown? | The same, with the second command |
| `az group delete` | None | None | Some resources can be restored one by one. Ask about the delete command of each |

`--vault-name` selects a place, but a place option goes into every command, and `az keyvault show` does not know it. So the rule marks it as an option that chooses the outcome, and puts its value where it belongs.

The quotes for "enableSoftDelete" and "scheduledPurgeDate" describe the fields in the REST reference. The command quote and the sentence that the command shows the details of the vault are on the page of the CLI. The output quote of the check is the one that names the field.

## Examples

| Command | First line | Exit code |
| --- | --- | --- |
| `git -C ../site reset --hard HEAD~3` | `IF you had no uncommitted changes` | 3 |
| `git reset HEAD~3` | `DON'T KNOW the rule does not cover "HEAD~3"` | 5 |
| `git branch -D topic` | `IF git has not cleaned up its commits yet` | 3 |
| `git branch topic` | `DON'T KNOW the rule does not cover "topic"` | 5 |
| `git clean -fdx` | `NO way back is mentioned in the documentation` | 4 |
| `git clean -nfd` | `DON'T KNOW the rule does not cover "git clean"` | 5 |
| `rm -rf build`, `rm -r -f build`, `rm -rf "$DIR"` | `NO dependable way back, only a chance to recover some of it` | 4 |
| `gh repo delete octo/demo --yes` | `IF it was not part of a fork network that still has repositories, until 90 days after you run it` | 3 |
| `gh repo delete ghe.example.com/octo/demo` | `DON'T KNOW "ghe.example.com/octo/demo" is not the kind of name this command needs` | 5 |
| `docker compose down` | `DON'T KNOW the rule does not cover "docker compose down"` | 5 |
| `helm uninstall web` | `NO the documentation says it cannot be undone` | 4 |
| `helm uninstall web --keep-history` | `IF you can do without the data in the volumes it removed` | 3 |
| `terraform state rm aws_instance.web` | `IF you have the backup file and nothing has changed the state since` | 3 |
| `terraform -chdir=prod state rm aws_instance.web` | `DON'T KNOW -chdir may lead to another place` | 5 |
| `aws secretsmanager delete-secret --secret-id db --recovery-window-in-days 7` | `UNTIL 7 days after you run it` | 0 |
| The same with `$DAYS` | `DON'T KNOW $DAYS has no quotes and could add options` | 5 |
| `aws rds delete-db-instance --db-instance-identifier $DB` | `DON'T KNOW $DB has no quotes and could add options` | 5 |
| `aws rds delete-db-instance --db-instance-identifier "$DB"` | `DON'T KNOW the rule does not cover "$DB"` | 5 |
| `aws rds delete-db-instance --db-instance-identifier orders` | `DON'T KNOW the rule does not cover "orders"` | 5 |
| `aws rds delete-db-instance --db-instance-identifier orders --skip-final-snapshot` | `NO dependable way back, only a chance to recover some of it` | 4 |
| `aws ec2 terminate-instances --instance-ids i-1 i-2` | `DON'T KNOW "i-2" is not expected after "aws ec2 terminate-instances --instance-ids i-1"` | 5 |
| `aws dynamodb delete-table --table-name arn:aws:dynamodb:eu-west-1:123456789012:table/orders` | `DON'T KNOW "arn:aws:dynamodb:eu-west-1:123456789012:table/orders" is not the kind of name this command needs` | 5 |
| `gcloud projects delete my-project` | `IF you can do without some of its data, until 30 days after you run it` | 3 |
| `az keyvault delete --name prod` | `IF soft-delete was on for the vault, until at least 7 days after you run it` | 3 |

## Answers That the Stories Left Open

AC2.7.2 and AC2.7.3 ask that these first lines are written down before the rules are.

| Criterion | Answer | Why |
| --- | --- | --- |
| AC2.7.2, `helm uninstall --keep-history` | `IF you can do without the data in the volumes it removed` | A page says that a rollback brings the release back. No page says that the content of a removed volume comes back |
| AC2.7.3, `terraform state rm` | `IF you have the backup file and nothing has changed the state since` | The push without `-force` failed in every trial, and with it a later change was lost |

## Left to U6

Their quotes are collected in the three files with the facts, and until then they give `no-rule`.

| Command | Why not now |
| --- | --- |
| `git push --force` | It names a remote and a branch, two kinds of things. The form has one, and a rule without them could not say which branch is meant |
| `gcloud storage rm` | A quoted `*` or `#` in a name has a meaning for the tool, and the form cannot refuse it |
| `gcloud kms keys versions destroy`, `gcloud iam service-accounts delete`, `gcloud sql instances delete`, `az ad app delete` | Medium confidence, or a condition that needs more checks |
| `aws ec2 delete-volume`, `delete-snapshot`, `deregister-image` | Ready in substance. The unit has enough rules without them |
| `bq rm`, `railway volume delete` | Not looked at again, so they are not in those files. `railway` belongs to no tool of this release |

## Entities at a Glance

Derived from `entities.md`, which is the source.

```mermaid
erDiagram
    RELEASE_RULE ||--o{ SECOND_NAME : "is also called"
    RELEASE_RULE }o--|{ COLLECTED_QUOTE : uses
    RELEASE_RULE ||--o{ UNDO_TRIAL : "was tried in"
```

In words: a rule can have further names, uses collected quotes, and has a trial when its undo runs here for free.

## Rules at a Glance

Derived from `rules.md`, which is the source.

| Step | Rules | What must never happen |
| --- | --- | --- |
| W11 | BR19.1 to BR19.5, BR19.7, BR20.1 to BR25.4 | A promise that no quote carries |
| W12 | BR19.6 | `tried` for steps that nobody ran |
| W5 of U3 | BR19.8 | `DON'T KNOW` for the most common `rm` |
| W7 of U3 | BR19.9 | A note that names more than the variable |

## Corners Looked At

- **Things that others can change:** a purge, a cleanup and a new push of the state are conditions or notes with a command.
- **A command that does nothing:** `--dry-run` and `--help` never get a `NO` or an `IF` (BR19.4, BR24.4, BR25.2).
- **A setting that the command does not show:** `clean.requireForce`, `submodule.recurse`, a registry in `.npmrc` and a default resource group. The first and the third can only make the answer too strict. `submodule.recurse` is named in a note of `git reset`. Without a group in the command, `az group delete` is incomplete.
- **A secret in a command:** options for tokens and passwords are left out (BR19.4).
- **An old page:** the quote check of U2 reads the pages of every rule each time it runs, and U4 adds nothing to it.

## What This Changes in Approved Documents

The approved files stay as they are. Where they differ from this one, this one holds.

| Document | Change | Why |
| --- | --- | --- |
| `unit-of-work.md`, U3: "U4 and U6 add data and no logic" | BR19.8 and BR19.9 change the program | `rm -rf build` gives `DON'T KNOW` today, seen on 2026-12-27, and AC2.8.5 asks for `NO` |
| `mockups.md`, 3c | `lost` names ignored files too, and there are three more notes | The trial overwrote an ignored file without a warning |
| `docs/sources.md` | The corrections listed at the end of `facts-cloud-cluster.md` and `facts-aws.md` | The pages say more than the first collection did |
