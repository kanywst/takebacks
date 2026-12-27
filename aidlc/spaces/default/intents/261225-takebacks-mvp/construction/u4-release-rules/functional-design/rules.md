# Business Rules: `u4-release-rules`

What each new rule says, and what holds for all of them. The data is in `entities.md`. The names, options, commands and notes of each rule are in `functional-spec.md`. The numbers go on after BR18.4 of `u3-exact-answers`. All earlier rules stay in force.

"Rule" in the text of a statement means a rule about a vendor's command. "Worst first" means that the outcomes stand in this order, and the first one whose tests hold applies (BR5.2). The word after "answer" is the first line without `--ran`.

```yaml
rules:
  # 19. What holds for every rule of this unit
  - id: BR19.1
    statement: The first release has the 5 rules of U1 and the 27 rules named here
    category: constraint
    applies_to: ReleaseRule
    trigger: the catalogue is built
    logic: >
      The rules are those of BR20 to BR25. BR24.3 has two of them. Together with U1 they are 32, and each of the eleven tools has at least one.
      IF a quote of one of them is no longer found, or does not carry its claim, THEN that rule is left out
      and its command gives no-rule. It must not go below 25 rules or leave a tool without one.
    violation: the release is not prepared
    source: [FR7.3, FR7.5, AC2.6.1, AC2.6.4, AC2.7.1, AC2.7.4, AC2.8.1, AC2.8.4]
  - id: BR19.2
    statement: Another documented name of a command is a second entry with the same data
    category: policy
    applies_to: SecondName
    trigger: the documentation gives another name for the same command
    logic: >
      The data is written once and used for each name. Only the name and the quote for it differ.
      Second names do not count in BR19.1. A name without a quote gives no-rule.
    violation: none
    source: [FR7.1]
  - id: BR19.3
    statement: Where sources are unclear or disagree, the rule takes the answer that promises less
    category: policy
    applies_to: Outcome
    trigger: two official pages differ, or a page says "usually", "might" or "most"
    logic: >
      A shortest documented time counts, not a default (FR4.4). What may be lost is named as lost.
      IF no sentence supports any answer for a case THEN that case is not certain.
    violation: none
    source: [NFR5, FR3.3, FR7.2]
  - id: BR19.4
    statement: An option that can bring in others, or that stops the command from acting, is left out
    category: validation
    applies_to: Option
    trigger: such an option is typed
    logic: >
      Examples are --cli-input-json, --flags-file and --kuberc, which bring in others, and --help, which stops it.
      --dry-run is left out as well, except in git clean and npm unpublish, where it chooses a case that is not certain.
      Left out means that nobody promised anything about it: the answer is unknown-option (BR4.5).
      Options that take a password or a token are left out too, so that no rule has to handle a secret.
    violation: DON'T KNOW with unknown-option, exit code 5
    source: [FR2.3, NFR5]
  - id: BR19.5
    statement: Two switches that say the opposite of each other lead to the worse answer
    category: policy
    applies_to: Option
    trigger: a switch and its --no- form are both typed
    logic: >
      The rule tests for the worse switch first, or asks that the worse one is missing before it gives the better answer.
      It does not rely on which one comes last.
    violation: none
    source: [NFR5]
  - id: BR19.6
    statement: An undo counts as tried only for the steps that were run
    category: policy
    applies_to: UndoTrial
    trigger: the undo runs on this machine without an account
    logic: >
      Run the command and the undo steps as the rule shows them, in a new temporary folder, and compare with what was there before.
      IF everything that the answer promises came back THEN tried is yes with the program, its version and the date.
      IF it needs an account, a cluster or a server that nobody may use THEN tried says that it was not tried on a real account.
    violation: the rule does not ship
    source: [FR7.4, AC2.6.3, AC2.7.3, AC2.8.2]
  - id: BR19.7
    statement: Every shipped quote is also in docs/sources.md
    category: policy
    applies_to: CollectedQuote
    trigger: a rule is added
    logic: >
      Its quotes and pages are added there under the name of the command, and what the file says wrongly about it is put right.
      The file stays material for people. The program reads only the rules.
    violation: the pull request is not ready
    source: [FR7.1]

  - id: BR19.8
    statement: After a command of one word, the next word belongs to the command already
    category: validation
    applies_to: Option
    trigger: the tool has a rule whose whole command name is the tool, such as rm
    logic: >
      Nothing is set aside as an option before the subcommand (BR12.6), because there is no subcommand.
      Options directly after the tool are read as options after the command name, joined letters and -- included.
      A tool with such a rule has no other rule. The check of the catalogue refuses a tool with both.
      Today rm -rf build gives unknown-option. This is a correction of the program, shown first with a test rule.
    violation: none
    replaces: the first step of BR12.6 for such a tool
    source: [AC2.8.5, FR2.1]
  - id: BR19.9
    statement: A variable inside a quoted option is shown as the variable
    category: policy
    applies_to: OpenWord.shownAs
    trigger: the whole option stands in quotes, such as "--pending-window-in-days=$DAYS"
    logic: >
      The note and the brackets of the first line name the value only, $DAYS, as they do without the quotes.
      Today they show the whole word. This is the last open finding of the review of U3.
    violation: none
    source: [FR2.4, NFR6]

  # 20. AWS
  - id: BR20.1
    statement: aws secretsmanager delete-secret can be undone in its recovery window, unless it is forced
    category: policy
    applies_to: 'aws secretsmanager delete-secret'
    trigger: this command
    logic: >
      Worst first.
      --force-delete-without-recovery: answer "NO the documentation says it cannot be undone".
      Any other: full, with the period from --recovery-window-in-days, 7 to 30 days, 30 when it is missing:
      answer "UNTIL 30 days after you run it".
      worseOption is exists, so $DAYS without quotes stops the answer.
    violation: none
    source: [AC2.6.1, FR4.1]
  - id: BR20.2
    statement: aws s3 rb cannot be undone
    category: policy
    applies_to: 'aws s3 rb'
    trigger: this command
    logic: >
      Worst first. --force: documented, and every object in the bucket is lost too. Any other: documented, the bucket is lost.
      Answer for both: "NO the documentation says it cannot be undone".
    violation: none
    source: [AC2.6.1]
  - id: BR20.3
    statement: aws dynamodb delete-table can be undone for 35 days if point-in-time recovery was on
    category: policy
    applies_to: 'aws dynamodb delete-table'
    trigger: this command
    logic: >
      One outcome: only if, setup "point-in-time recovery was on", fixed period of 35 days.
      A name fits, an ARN does not: its region would be missing in the commands that are shown.
      Settings that a restore does not bring back are always lost. The table is lost if it was off.
      Answer "IF point-in-time recovery was on, until 35 days after you run it".
    violation: none
    source: [AC2.6.6, FR3.3]
  - id: BR20.4
    statement: aws rds delete-db-instance depends on the final snapshot and on the automated backups
    category: policy
    applies_to: 'aws rds delete-db-instance'
    trigger: this command
    logic: >
      "Kept" means that --no-delete-automated-backups is given and --delete-automated-backups is not. Worst first.
      1. --skip-final-snapshot and --final-db-snapshot-identifier: not certain, because the service refuses the pair.
      2. --skip-final-snapshot and kept: only if, setup "automated backups were on", early end "the kept backups have not expired yet",
      no period, because no page says when the last one ends: "IF automated backups were on".
      3. --skip-final-snapshot: only a chance: "NO dependable way back, only a chance to recover some of it".
      4. --final-db-snapshot-identifier and kept: only if, always lost "some of its settings":
      "IF you can do without some of its settings".
      5. --final-db-snapshot-identifier: only if, always lost "its automated backups" and "some of its settings":
      "IF you can do without its automated backups".
      6. The rest: not certain. A normal instance refuses it, and an Aurora instance does not.
    violation: none
    source: [AC2.6.5, FR3.4, FR3.6]
  - id: BR20.5
    statement: aws ec2 terminate-instances cannot be undone
    category: policy
    applies_to: 'aws ec2 terminate-instances'
    trigger: this command with one instance
    logic: >
      Documented: "NO the documentation says it cannot be undone". The loss names the instance, its memory and its instance store data,
      and the EBS volumes that are set to go with it, unless a Recycle Bin rule covered them, because two official pages differ there.
      A second instance is an unexpected word.
    violation: none
    source: [AC2.6.1]
  - id: BR20.6
    statement: Only AWS Support can bring back a deleted Cognito user pool
    category: policy
    applies_to: 'aws cognito-idp delete-user-pool'
    trigger: this command
    logic: >
      Only if, someone else "AWS Support can restore it", fixed period of 14 days, a step by hand.
      Answer "IF AWS Support can restore it, until 14 days after you run it".
    violation: none
    source: [AC2.6.2, FR3.5]
  - id: BR20.7
    statement: aws logs delete-log-group cannot be undone
    category: policy
    applies_to: 'aws logs delete-log-group'
    trigger: this command
    logic: >
      Not mentioned, with the four pages that were read. The page says "permanently deletes", but not that nothing can bring it back,
      so the weaker form is taken: "NO way back is mentioned in the documentation".
    violation: none
    source: [AC2.6.1]
  - id: BR20.8
    statement: Only AWS Support can reopen a member account that the organization closed
    category: policy
    applies_to: 'aws organizations close-account'
    trigger: this command
    logic: >
      Only if, someone else "AWS Support reopens it", fixed period of 90 days, a step by hand.
      Domains registered in the account may be lost earlier, so they are always named as lost.
      Answer "IF AWS Support reopens it, until 90 days after you run it".
    violation: none
    source: [AC2.6.1, FR3.5]

  # 21. Google Cloud
  - id: BR21.1
    statement: gcloud projects delete can be undone for 30 days, but some data may be gone
    category: policy
    applies_to: 'gcloud projects delete'
    trigger: this command
    logic: >
      Only if, always lost "some of its data" with a second loss that names Cloud Storage and Pub/Sub, fixed period of 30 days.
      Answer "IF you can do without some of its data, until 30 days after you run it".
    violation: none
    source: [AC2.6.7, FR3.4]
  - id: BR21.2
    statement: gcloud secrets delete cannot be undone
    category: policy
    applies_to: 'gcloud secrets delete'
    trigger: this command
    logic: >
      Documented: "NO the documentation says it cannot be undone".
      A backup made before can be restored to a new secret. That is a note and no way back.
    violation: none
    source: [AC2.6.1]

  # 22. Azure
  - id: BR22.1
    statement: az keyvault delete can be undone for at least 7 days if soft-delete was on
    category: policy
    applies_to: 'az keyvault delete'
    trigger: this command
    logic: >
      Only if, setup "soft-delete was on for the vault", early end "nobody has purged the vault yet",
      shortest period 7 days, longest 90 days. Role assignments and Event Grid subscriptions are always lost.
      Answer "IF soft-delete was on for the vault, until at least 7 days after you run it".
    violation: none
    source: [AC2.6.1, FR3.3, FR4.7]
  - id: BR22.2
    statement: az keyvault secret delete can be undone for at least 7 days if soft-delete was on
    category: policy
    applies_to: 'az keyvault secret delete'
    trigger: this command
    logic: >
      With --vault-name: as BR22.1, without a loss that always applies, and "the secret" instead of "the vault" in the early end.
      Without it: not certain, because the vault then comes from a place that the command does not show.
      Answer "IF soft-delete was on for the vault, until at least 7 days after you run it".
    violation: none
    source: [AC2.6.1, FR3.3]
  - id: BR22.3
    statement: az group delete cannot be undone
    category: policy
    applies_to: 'az group delete'
    trigger: this command
    logic: >
      Documented: "NO the documentation says it cannot be undone". A note says that single resources may be restorable.
    violation: none
    source: [AC2.6.1]

  # 23. Cluster and infrastructure
  - id: BR23.1
    statement: kubectl delete namespace has no documented way back
    category: policy
    applies_to: 'kubectl delete namespace, namespaces and ns'
    trigger: one of these commands
    logic: >
      Not mentioned: "NO way back is mentioned in the documentation". Everything in the namespace is lost.
    violation: none
    source: [AC2.7.1]
  - id: BR23.2
    statement: kubectl delete pvc keeps the data only with the reclaim policy Retain
    category: policy
    applies_to: 'kubectl delete pvc, persistentvolumeclaim and persistentvolumeclaims'
    trigger: one of these commands
    logic: >
      Only if, setup "the reclaim policy of its volume was Retain", no period, a step by hand.
      Answer "IF the reclaim policy of its volume was Retain".
    violation: none
    source: [AC2.7.1, FR3.3]
  - id: BR23.3
    statement: helm uninstall can be undone only when it keeps the history
    category: policy
    applies_to: 'helm uninstall'
    trigger: this command
    logic: >
      --keep-history: only if, always lost "the data in the volumes it removed", no period:
      "IF you can do without the data in the volumes it removed". It is never NO.
      Any other: documented: "NO the documentation says it cannot be undone".
    violation: none
    source: [AC2.7.2, FR3.4]
  - id: BR23.4
    statement: terraform state rm can be undone from its backup file while nothing else has changed the state
    category: policy
    applies_to: 'terraform state rm'
    trigger: this command
    logic: >
      Only if, setup "you have the backup file and nothing has changed the state since", no period.
      The undo needs -force, which discards every later change, so the answer is never YES or UNTIL.
      Answer "IF you have the backup file and nothing has changed the state since".
    violation: none
    source: [AC2.7.3, FR3.3]
  - id: BR23.5
    statement: terraform destroy has no documented way back
    category: policy
    applies_to: 'terraform destroy'
    trigger: this command
    logic: >
      Not mentioned: "NO way back is mentioned in the documentation". It names nothing, so another word is unexpected.
    violation: none
    source: [AC2.7.1]

  # 24. git
  - id: BR24.1
    statement: git reset --hard can be undone for committed work only
    category: policy
    applies_to: 'git reset'
    trigger: this command
    logic: >
      --hard: only if, setup "you had no uncommitted changes", no period, a usual period of 30 days that is never a limit.
      Any other: not certain, because the rule covers --hard only.
      Answer "IF you had no uncommitted changes". After the run nothing can show the condition any more.
    violation: none
    source: [AC2.8.2, AC2.8.3, AC2.8.6, FR3.3, FR4.9]
  - id: BR24.2
    statement: A branch that was deleted by force can be made again while git still has its commits
    category: policy
    applies_to: 'git branch'
    trigger: this command
    logic: >
      -D, or --delete together with --force: only if, early end "git has not cleaned up its commits yet", no period and no usual period,
      because the 30 days hold only for commits that this folder had checked out.
      Any other: not certain, because the rule covers a forced deletion only.
      Answer "IF git has not cleaned up its commits yet".
    violation: none
    source: [AC2.8.2, FR3.3]
  - id: BR24.3
    statement: A dropped stash entry has no dependable way back
    category: policy
    applies_to: 'git stash drop and git stash clear, two rules'
    trigger: one of these commands
    logic: >
      Only a chance: "NO dependable way back, only a chance to recover some of it".
      The manual says that the normal safety mechanisms cannot recover it, and names something to try. That is a note.
    violation: none
    source: [AC2.8.1, FR3.6]
  - id: BR24.4
    statement: git clean has no documented way back
    category: policy
    applies_to: 'git clean'
    trigger: this command
    logic: >
      --dry-run, also as -n in joined letters: not certain, because it deletes nothing and a NO would be wrong.
      Any other: not mentioned: "NO way back is mentioned in the documentation".
      Without --force git may refuse, but a setting can allow it, so the answer stays.
    violation: none
    source: [AC2.8.1]

  # 25. GitHub, npm, Docker and files
  - id: BR25.1
    statement: gh repo delete can be undone for 90 days outside a fork network
    category: policy
    applies_to: 'gh repo delete'
    trigger: this command
    logic: >
      Only if, setup "it was not part of a fork network that still has repositories", fixed period of 90 days, a step by hand.
      Team permissions are always lost. Only names on github.com fit, because the page is about github.com.
      The outcomes for a named and for the current repository differ only in the commands of the checks.
      Answer "IF it was not part of a fork network that still has repositories, until 90 days after you run it".
    violation: DON'T KNOW with value-not-accepted for another host
    source: [AC2.8.1, FR3.3]
  - id: BR25.2
    statement: npm unpublish cannot be undone
    category: policy
    applies_to: 'npm unpublish'
    trigger: this command
    logic: >
      --dry-run: not certain. Any other: documented: "NO the documentation says it cannot be undone".
      --registry is left out, because another registry has its own rules.
    violation: none
    source: [AC2.8.1]
  - id: BR25.3
    statement: docker compose down with --volumes has no documented way back
    category: policy
    applies_to: 'docker compose down'
    trigger: this command
    logic: >
      --volumes: not mentioned: "NO way back is mentioned in the documentation".
      Any other: not certain, because the rule covers the deletion of volumes only.
    violation: none
    source: [AC2.8.1]
  - id: BR25.4
    statement: rm has no dependable way back
    category: policy
    applies_to: rm
    trigger: this command
    logic: >
      Only a chance: "NO dependable way back, only a chance to recover some of it", with every known option.
      worseOption is none, so rm -rf $DIR gets the same answer.
    violation: none
    source: [AC2.8.5, FR3.6]
```

## Summary

| Rules | Commands | Answer |
| --- | --- | --- |
| BR19.1 to BR19.7 | All | What a rule needs before it ships |
| BR19.8, BR19.9 | `rm`, and any quoted option | Two corrections of the program |
| BR20.1 | `aws secretsmanager delete-secret` | `UNTIL`, or `NO` when forced |
| BR20.3, BR20.6, BR20.8 | `dynamodb delete-table`, `cognito-idp delete-user-pool`, `organizations close-account` | `IF`, with a limit |
| BR20.4 | `rds delete-db-instance` | `IF`, `NO` or `DON'T KNOW` |
| BR20.2, BR20.5, BR20.7 | `s3 rb`, `ec2 terminate-instances`, `logs delete-log-group` | `NO` |
| BR21.1 | `gcloud projects delete` | `IF`, with a limit |
| BR21.2 | `gcloud secrets delete` | `NO` |
| BR22.1, BR22.2 | `az keyvault delete`, `az keyvault secret delete` | `IF`, for at least 7 days |
| BR22.3 | `az group delete` | `NO` |
| BR23.1, BR23.5 | `kubectl delete namespace`, `terraform destroy` | `NO` |
| BR23.2, BR23.4 | `kubectl delete pvc`, `terraform state rm` | `IF`, without a limit |
| BR23.3 | `helm uninstall` | `NO`, or `IF` with `--keep-history` |
| BR24.1, BR24.2 | `git reset --hard`, `git branch -D` | `IF`, without a limit |
| BR24.3, BR24.4 | `git stash drop`, `git stash clear`, `git clean` | `NO` |
| BR25.1 | `gh repo delete` | `IF`, with a limit |
| BR25.2 to BR25.4 | `npm unpublish`, `docker compose down -v`, `rm` | `NO` |
