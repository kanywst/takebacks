# takebacks

You ran it. Can you take it back?

`takebacks` takes a command and answers four things: can it be undone, until when, with which command, and what stays lost. When it is not certain, it says `DON'T KNOW`. Every other answer quotes the vendor's documentation.

It reads the command as text. It never runs it, opens no network connection and needs no credentials.

Say you scheduled the deletion of a KMS key two hours ago:

```text
$ takebacks 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' --ran 2h
UNTIL 2027-01-02 03:10 +09:00 (6 days 22 hours left)

  undo    aws kms cancel-key-deletion --key-id 1234
          aws kms enable-key --key-id 1234
  note    until both steps are done, anything that uses the key fails
  tried   no, not on a real account
  source  it can be undone:
          "Before the waiting period ends, you can use CancelKeyDeletion to
          cancel the deletion of the KMS key."
          https://docs.aws.amazon.com/kms/latest/APIReference/API_ScheduleKeyDeletion.html
...
```

In this README, `...` marks where an example is cut.

## Install

There is no finished version yet. Trial versions, such as `0.1.0-rc.1`, are on the [releases page](https://github.com/kanywst/takebacks/releases) as soon as they are out. Until `0.1.0`, `go install` with `@latest` gives you the newest trial version or, when there is none, the newest code.

### Download

There is one file for each system:

| `uname -sm` prints | `system` | File |
| --- | --- | --- |
| `Linux x86_64` | `linux_amd64` | `takebacks_X.Y.Z_linux_amd64.tar.gz` |
| `Linux aarch64` | `linux_arm64` | `takebacks_X.Y.Z_linux_arm64.tar.gz` |
| `Darwin x86_64` | `darwin_amd64` | `takebacks_X.Y.Z_darwin_amd64.tar.gz` |
| `Darwin arm64` | `darwin_arm64` | `takebacks_X.Y.Z_darwin_arm64.tar.gz` |

Set the two values at the top. The newest version is on the [releases page](https://github.com/kanywst/takebacks/releases). Write it without the `v`.

```bash
version=X.Y.Z
system=linux_amd64

file="takebacks_${version}_$system.tar.gz"
address="https://github.com/kanywst/takebacks/releases/download/v$version"
curl --fail --location --remote-name-all "$address/$file" "$address/checksums.txt"
grep -F "$file" checksums.txt | shasum --algorithm 256 --check && tar -xzf "$file" takebacks
```

The check has to end with `OK`. Otherwise nothing is unpacked. If your Linux has no `shasum`, use `sha256sum --check` in its place.

Then run `./takebacks --help`, or move the file to a folder on your `PATH`.

On a Mac, use `curl` as above and not a browser. The program is not signed by Apple, so macOS stops a file that came through a browser.

### With Go

This needs Go 1.27 or newer:

```bash
go install github.com/kanywst/takebacks/cmd/takebacks@latest
```

## Use it

Put the command in single quotes, so that your shell does not change it first.

```bash
takebacks 'COMMAND'
takebacks 'COMMAND' --ran 2h
takebacks --list
```

`--ran` says when the command ran: how long ago, such as `30m`, `2h` or `8d`, or a time, such as `2026-12-26T03:10`. With it, you see the end as a date and how much time is left. Leave it out when the command has not run yet.

`--list` prints the commands that takebacks has a rule for, one on each line. A rule can cover only some options of its command.

## The five answers

| Answer | Exit code | Meaning |
| --- | --- | --- |
| `YES` | 0 | It can be undone, and there is no fixed end. |
| `UNTIL` | 0 | It can be undone until a time. |
| `IF` | 3 | It can be undone only if something else is true, or only a part comes back. The first line says what it depends on. |
| `NO` | 4 | It cannot be undone, or there is no way back to count on. |
| `DON'T KNOW` | 5 | Not certain. This does not mean that it is safe. |

Exit code 1 means that takebacks itself failed, and 2 means wrong usage. Neither is an answer about your command.

The example at the top is an `UNTIL`. Here is one of each of the others.

`YES`:

```text
$ takebacks 'gh repo archive octo/demo'
YES no fixed end

  undo    gh repo unarchive octo/demo
  note    until then, the repository is read-only for everyone
  tried   no, not on a real account
  source  it can be undone:
          "You can also unarchive repositories that have been archived."
          https://docs.github.com/en/repositories/archiving-a-github-repository/archiving-repositories
...
```

`IF`, with a command that shows whether the condition is true:

```text
$ takebacks 'git reset --hard HEAD~3'
IF you had no uncommitted changes

  check   before you run it: does this print nothing?
          it does not show ignored files, or files marked with assume-unchanged
          git status --short --untracked-files=all --ignore-submodules=none
          already ran it: nothing can show this any more
  undo    git reflog
          git branch rescue <commit-from-the-reflog>
  lost    uncommitted changes, and any untracked or ignored files it overwrote
...
```

`NO`:

```text
$ takebacks 'rm -rf build'
NO dependable way back, only a chance to recover some of it

  lost    everything that was deleted, unless a recovery happens to work
  source  only a chance:
          "Note that if you use rm to remove a file, it might be possible to
          recover some of its contents, given sufficient expertise and/or
          time."
          https://manpages.debian.org/bookworm/coreutils/rm.1.en.html
...
```

`DON'T KNOW`, because the shell could turn `$DB` into more than one word:

```text
$ takebacks 'aws rds delete-db-instance --db-instance-identifier $DB'
DON'T KNOW $DB has no quotes and could add options

  This does not mean it is safe. Check the documentation before you run it.
```

## For scripts and agents

`--json` prints the same facts as JSON. [docs/answer.schema.json](docs/answer.schema.json) describes it. The exit codes stay the same.

Exit code 0 says that the documentation has a way back. It does not say that running the command is a good idea.

A person should look at the undo before an agent runs it. It is a command that changes something too.

## What is covered

| Tool | Commands |
| --- | --- |
| AWS | `aws cognito-idp delete-user-pool`, `aws dynamodb delete-table`, `aws ec2 delete-snapshot`, `aws ec2 delete-volume`, `aws ec2 deregister-image`, `aws ec2 terminate-instances`, `aws kms schedule-key-deletion`, `aws logs delete-log-group`, `aws organizations close-account`, `aws rds delete-db-instance`, `aws s3 rb`, `aws s3 rm`, `aws secretsmanager delete-secret`, `aws sqs purge-queue` |
| Azure | `az ad app delete`, `az group delete`, `az keyvault delete`, `az keyvault secret delete` |
| Google Cloud | `bq rm`, `gcloud iam service-accounts delete`, `gcloud kms keys versions destroy`, `gcloud projects delete`, `gcloud secrets delete`, `gcloud sql instances delete`, `gcloud storage rm` |
| Docker | `docker compose down`, `docker volume rm` |
| Files | `rm` |
| git | `git branch`, `git clean`, `git push`, `git reset`, `git stash clear`, `git stash drop` |
| GitHub | `gh repo archive`, `gh repo delete` |
| Helm | `helm uninstall` |
| Kubernetes | `kubectl delete namespace`, `kubectl delete namespaces`, `kubectl delete ns`, `kubectl delete persistentvolumeclaim`, `kubectl delete persistentvolumeclaims`, `kubectl delete pvc` |
| npm | `npm unpublish` |
| Railway | `railway volume delete`, `railway volume remove`, `railway volume rm`, `railway volumes delete`, `railway volumes remove`, `railway volumes rm` |
| Terraform | `terraform destroy`, `terraform state rm` |

## What is not covered

- Every other command gets `DON'T KNOW`, and so does an option that takebacks does not know.
- Some commands on the list have an answer only in the form that deletes something, such as `git reset --hard` or `git branch -D`.
- One run takes one command. Pipes, redirects and several commands in one line get `DON'T KNOW`.
- takebacks sees only the text of the command. It does not know your aliases, your account or what was set up there. When a rule knows that the answer depends on that, the answer says so.
- It does not block a command and does not run an undo.
- SQL, and calls through an SDK or `curl`, are not covered. There is no version for Windows.

## Report a wrong or missing rule

[Open an issue](https://github.com/kanywst/takebacks/issues). It asks for three things:

1. The command
2. The answer that you expected
3. A link to the documentation, if there is one

Replace names, account numbers and secrets first, because the report is public.

## How far to trust it

Information from vendor documentation, not a guarantee.

Each quote has a link to its page and the day on which it was last found there. A job looks for every quote on its page once a week. The line `tried` says whether the undo was run for real.

The idea and the evidence behind it are in [docs/brief.md](docs/brief.md). takebacks is being built with [AI-DLC](https://github.com/awslabs/aidlc-workflows).

## License

[Apache-2.0](LICENSE)
