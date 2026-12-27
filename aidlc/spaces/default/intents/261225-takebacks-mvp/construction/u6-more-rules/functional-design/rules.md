# Business Rules: `u6-more-rules`

What each new rule says, and what the program has to do for it. The data is in `entities.md`. The names, options, commands and notes of each rule are in `functional-spec.md`. The numbers go on after BR25.4 of `u4-release-rules`. All earlier rules stay in force, above all BR19.2 to BR19.7, which hold for each rule here. "Worst first" and "answer" mean what they mean there.

```yaml
rules:
  # 26. The program and what holds for all
  - id: BR26.1
    statement: Every collected command gets a rule
    category: constraint
    applies_to: MoreRule
    trigger: the catalogue is built
    logic: >
      The rules are those of BR27 to BR31, 11 in all. With the 32 before them they are 43, for 13 tools.
      IF a quote of one of them is no longer found, or does not carry its claim, THEN the rule is left out, its command gives no-rule,
      and docs/sources.md says under the name of the command why it has none.
    violation: the pull request is not ready
    source: [FR7.6, FR7.7]
  - id: BR26.2
    statement: A name with a sign that means something to the tool is not covered
    category: validation
    applies_to: ThingSource.signsNotCovered
    trigger: a name in the command, or the part of it that is certain, holds one of the signs
    logic: >
      The answer is DON'T KNOW with case-not-covered and the name. It comes before the patterns are tried.
      A variable in quotes can hold such a sign without anybody seeing it. That is why a rule may use this field only
      when its answer would be true for such a name too, and only the undo steps would not fit it.
    violation: 'DON''T KNOW the rule does not cover "gs://photos/*", exit code 5'
    source: [FR2.3, NFR5]
  - id: BR26.3
    statement: The first word can say where, and is then not a thing
    category: policy
    applies_to: ThingSource.firstWord
    trigger: a rule with firstWord, such as git push
    logic: >
      The first word that is no option is the place. It is not in the list of things and does not count as one.
      A command that is shown gets it when it is certain and plain. Otherwise, or when it is missing, the placeholder stays.
      It is read like a thing where a variable is concerned: IF it can add words or can be an option THEN BR14 decides as before.
      The words after it are things.
    violation: none
    source: [FR2.1, FR5.1, NFR6]
  - id: BR26.4
    statement: takebacks --list names every command with a rule once
    category: policy
    applies_to: CommandList
    trigger: --list is the only argument
    logic: >
      One name on each line, A to Z, on standard output, nothing else, exit code 0.
      The names come from the same catalogue that answers. Second names (BR19.2) are names that a person can type, so they are listed too.
      It opens no connection and reads no standard input.
      IF there is another argument THEN it is wrong usage: "--list works only by itself", exit code 2, as for --help.
      --help names the option and says that a rule can cover only some options of its command.
    violation: wrong usage, exit code 2
    source: [FR9.4]

  # 27. AWS
  - id: BR27.1
    statement: aws ec2 delete-volume can be undone if a Recycle Bin rule covered the volume
    category: policy
    applies_to: 'aws ec2 delete-volume'
    trigger: this command
    logic: >
      Only if, setup "a Recycle Bin rule covered the volume", shortest period 1 day, longest 7 days.
      Without such a rule the volume is lost.
      Answer "IF a Recycle Bin rule covered the volume, until at least 1 day after you run it".
    violation: none
    source: [FR7.7, FR3.3]
  - id: BR27.2
    statement: aws ec2 delete-snapshot can be undone if a Recycle Bin rule covered the snapshot
    category: policy
    applies_to: 'aws ec2 delete-snapshot'
    trigger: this command
    logic: >
      As BR27.1 with "the snapshot", and a longest period of 365 days.
      What does not come back is a note, because it touches only snapshots with fast restore or of another AWS service.
    violation: none
    source: [FR7.7, FR3.3]
  - id: BR27.3
    statement: aws ec2 deregister-image can be undone if a Recycle Bin rule covered the image
    category: policy
    applies_to: 'aws ec2 deregister-image'
    trigger: this command
    logic: >
      Worst first.
      --delete-associated-snapshots: only if, setup "Recycle Bin rules covered the image and its snapshots". The snapshots are restored first.
      Any other: only if, setup "a Recycle Bin rule covered the image".
      Both: shortest period 1 day, longest 365 days.
    violation: none
    source: [FR7.7, FR3.3]

  # 28. Google Cloud
  - id: BR28.1
    statement: A deleted service account can be undeleted for 30 days if Google Cloud still allows it
    category: policy
    applies_to: 'gcloud iam service-accounts delete'
    trigger: this command
    logic: >
      Only if, someone else "Google Cloud still lets you undelete it", early end "no new account has its name yet", fixed period of 30 days.
      Three pages say that it does not always work, so the first condition stands in the first line.
      Answer "IF Google Cloud still lets you undelete it, until 30 days after you run it".
    violation: none
    source: [FR7.7, FR3.5]
  - id: BR28.2
    statement: gcloud storage rm can be undone for at least 3 days if soft delete was on
    category: policy
    applies_to: 'gcloud storage rm'
    trigger: this command with objects
    logic: >
      Only if, setup "soft delete was on for the bucket", shortest period 3 days, longest 90 days.
      A name with * ? [ ] or # is not covered (BR26.2). --recursive, --all-versions and --read-paths-from-stdin are left out,
      because they take buckets, managed folders and old versions, whose way back has other steps and other losses.
      Answer "IF soft delete was on for the bucket, until at least 3 days after you run it".
    violation: none
    source: [FR7.7, FR3.3]
  - id: BR28.3
    statement: gcloud kms keys versions destroy can be undone for at least 24 hours
    category: policy
    applies_to: 'gcloud kms keys versions destroy'
    trigger: this command
    logic: >
      With --key, --keyring and --location: only if, setup "the key is not for imported versions only", shortest period 24 hours, longest 120 days,
      because such a key can have a waiting time of 0. The command's own page says 24 hours and the guide 30 days, so 24 hours count.
      Always lost: data of services that use the key, when they go without it for too long.
      Without one of the three: not certain, because the key then comes from a place that the command does not show.
      Answer "IF the key is not for imported versions only, until at least 1 day after you run it".
    violation: none
    source: [FR7.7, FR3.3, FR4.4]
  - id: BR28.4
    statement: gcloud sql instances delete depends on a final backup
    category: policy
    applies_to: 'gcloud sql instances delete'
    trigger: this command
    logic: >
      --enable-final-backup: only if, setup "the final backup worked", early end "nobody has deleted the backup yet",
      period from --final-backup-retention-days, 1 to 365 days, 30 when it is missing:
      "IF the final backup worked, until 30 days after you run it".
      Any other: only if, setup "the instance was set to make a final backup", the same early end, shortest period 1 day, longest 3653 days:
      "IF the instance was set to make a final backup, until at least 1 day after you run it".
      Both: its IP address, its backup settings, and its earlier backups unless it was set to keep them, are always lost.
      Without a final backup the instance and its data are lost, and a request to Google within 4 days is a chance and no promise, so it is a note.
      The undo asks for a new name, because the restore overwrites everything in an instance that has the name.
    violation: none
    source: [FR7.7, FR3.3, FR3.4]
  - id: BR28.5
    statement: bq rm can be undone inside the time travel window
    category: policy
    applies_to: 'bq rm'
    trigger: this command
    logic: >
      Worst first.
      --table together with --recursive or --dataset: not certain, because no page says which one counts.
      --recursive, and then --dataset: only if, early end "no new dataset has its name yet", always lost "its tags":
      "IF no new dataset has its name yet, until at least 2 days after you run it".
      --table: only if, setup "it was a standard table, not a view or an external table", always lost its permissions, tags and partitioning:
      "IF it was a standard table, not a view or an external table, until at least 2 days after you run it".
      Any other: not certain, because the command does not show what kind of thing it deletes.
      All: shortest period 2 days, longest 7 days. The fail-safe after it needs Google's support and is a note.
      A name with $ is not covered (BR26.2).
    violation: none
    source: [FR7.7, FR3.3, FR3.4]

  # 29. Azure
  - id: BR29.1
    statement: az ad app delete can be undone for 30 days in an organization
    category: policy
    applies_to: 'az ad app delete'
    trigger: this command
    logic: >
      Only if, setup "it is the app of an organization and nobody has deleted it permanently", fixed period of 30 days, a step by hand.
      The app of a personal Microsoft account cannot be restored. The Conditional Access policies of its service principal are always lost.
      Answer "IF it is the app of an organization and nobody has deleted it permanently, until 30 days after you run it".
    violation: none
    source: [FR7.7, FR3.3]

  # 30. git
  - id: BR30.1
    statement: git push --force can be undone while some clone has the old commits
    category: policy
    applies_to: 'git push'
    trigger: this command
    logic: >
      --force, or --force-with-lease: only if, setup "some clone still has the commits it replaced", no period and no usual period,
      because no page says how long a server keeps them: "IF some clone still has the commits it replaced".
      These are two outcomes, --force first, because the advice to fetch before the run fits only --force.
      Any other: not certain, because the rule covers a forced push only.
      The first word is the remote (BR26.3), and at most one branch follows.
      A name with : + * ^ or ~ is not covered (BR26.2): it can delete, or name several branches.
      Options that push, delete or change more than that are left out: --mirror, --all, --branches, --tags, --follow-tags, --prune, --delete.
    violation: none
    source: [FR7.7, FR3.3]

  # 31. Railway
  - id: BR31.1
    statement: railway volume delete can be undone for 48 hours with the link in an email
    category: policy
    applies_to: 'railway volume delete, and the same with volumes, remove and rm'
    trigger: this command
    logic: >
      Only if, setup "you have the email with the restoration link", fixed period of 48 hours, a step by hand.
      The page says that the volume can be restored during this period, and that the deletion is permanent after 48 hours.
      "Within 48 hours" can mean sooner, so a note says to do it at once.
      Without --volume the command asks which one, so it is incomplete.
      Answer "IF you have the email with the restoration link, until 2 days after you run it".
    violation: none
    source: [FR7.6, FR3.3]
```

## Summary

| Rules | Commands | Answer |
| --- | --- | --- |
| BR26.1 | All | Each collected command has a rule |
| BR26.2, BR26.3 | `gcloud storage rm`, `bq rm`, `git push` | Two additions to the form |
| BR26.4 | `takebacks --list` | The names of the commands |
| BR27.1 to BR27.3 | `aws ec2 delete-volume`, `delete-snapshot`, `deregister-image` | `IF`, for at least 1 day |
| BR28.1 | `gcloud iam service-accounts delete` | `IF`, with a limit |
| BR28.2 to BR28.5 | `gcloud storage rm`, `kms keys versions destroy`, `sql instances delete`, `bq rm` | `IF`, with a limit |
| BR29.1 | `az ad app delete` | `IF`, with a limit |
| BR30.1 | `git push --force` | `IF`, without a limit |
| BR31.1 | `railway volume delete` | `IF`, with a limit |
