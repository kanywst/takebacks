# Local and code hosting commands: facts for the rules

Pages fetched and trials run on 2026-12-27. Trials: git 2.98.0 on macOS, each in a new repository in a temporary folder. The git settings of the machine were active, but none of those named in this file was set. The commits used the identity that git resolved, because a guard on the machine refuses another one.
Quotes stand as `>` lines with their page below them. All pages have their text in the plain HTML.

## Points that hold for all git rules

### Global options (page `git`)

They stand before the subcommand only. `git reset -C <path>` fails (tried).

| Option | Effect |
| --- | --- |
| `-C <path>` | selects the place, carry over. May be given several times, each relative to the one before |
| `--git-dir=<path>`, `--work-tree=<path>` | select the place, carry over |
| `--namespace=<path>`, `--bare` | select the place in another way: leave out (DON'T KNOW) |
| `-c <name>=<value>`, `--config-env=...` | can switch the reflog off or change what is pushed: leave out (DON'T KNOW) |
| `--exec-path=<path>` | other programs may run: leave out |
| `--attr-source=<tree-ish>`, `--no-lazy-fetch`, `--no-replace-objects` | leave out, not needed |
| `-p`, `--paginate`, `-P`, `--no-pager`, `--no-advice`, `--no-optional-locks` | nothing |
| `--literal-pathspecs`, `--glob-pathspecs`, `--noglob-pathspecs`, `--icase-pathspecs` | only for paths. Nothing for reset --hard, branch, stash and push. For `git clean` they change what is deleted |
| `-v`, `--version`, `-h`, `--help`, `--html-path`, `--man-path`, `--info-path`, `--list-cmds` | no command runs: leave out |

> Run as if git was started in <path> instead of the current working directory.
> — <https://git-scm.com/docs/git>

### Joined and shortened options

> Commands that support the enhanced option parser allow you to aggregate short options.
> — <https://git-scm.com/docs/gitcli>

> Commands that support the enhanced option parser accepts unique prefix of a long option as if it is fully spelled out, but use this with a caution.
> — <https://git-scm.com/docs/gitcli>

`--har` worked as `--hard` in the trial. A shortened option is best left as an unknown option.
Long options can be negated with `--no-`, and the last one wins. `--hard --soft` acts as `--soft`, and `--force --no-force` does not force.
`--end-of-options` ends the options in every command.

### How long commits stay

> git reflog expire removes reflog entries older than this time and are not reachable from the current tip; defaults to 30 days.
> — <https://git-scm.com/docs/git-gc>

> The value "now" expires all entries immediately, and "never" suppresses expiration altogether.
> — <https://git-scm.com/docs/git-gc>

> Prune loose objects older than date (default is 2 weeks ago, overridable by the config variable gc.pruneExpire).
> — <https://git-scm.com/docs/git-gc>

> When common porcelain operations that create objects are run, they will check whether the repository has grown substantially since the last maintenance, and if so run git gc automatically.
> — <https://git-scm.com/docs/git-gc>

30 days is a default that can be set to "now", so it is never a limit. It counts only for commits that stand in a reflog. Everything else has only the 2 weeks, counted from the age of the object, not from the deletion.

### Commands for checks and notes

| Command | Command quote | Output quote |
| --- | --- | --- |
| `git reflog` | usage line 1 | see below |
| `git config --get gc.reflogExpireUnreachable` | see below | see below |
| `git status` | usage line | see below |
| `git show --no-patch <commit>` | see below | see below. It fails when the commit is gone (tried with `git cat-file -t`) |
| `git fsck --unreachable` | usage line | see below |

> git reflog [show] [<log-options>] [<ref>]
> — <https://git-scm.com/docs/git-reflog>

> The "show" subcommand (which is also the default, in the absence of any subcommands) shows the log of the reference provided in the command-line (or HEAD, by default).
> — <https://git-scm.com/docs/git-reflog>

> Replaced by git config get [--value=<pattern>] <name>.
> — <https://git-scm.com/docs/git-config>

> Emits the value of the specified key.
> — <https://git-scm.com/docs/git-config>

> Returns error code 1 if key is not present.
> — <https://git-scm.com/docs/git-config>

`git config --get` is the older spelling, listed under the deprecated modes. It still works in 2.98.0: no output and exit code 1 when nothing is set, which means the default of 30 days. The story fixes this spelling. `git config get` is the current one, but old versions of git do not have it.

> git status [<options>] [--] [<pathspec>…​]
> — <https://git-scm.com/docs/git-status>

> Displays paths that have differences between the index file and the current HEAD commit, paths that have differences between the working tree and the index file, and paths in the working tree that are not tracked by Git (and are not ignored by gitignore[5]).
> — <https://git-scm.com/docs/git-status>

> git show [<options>]
> — <https://git-scm.com/docs/git-show>

> For commits it shows the log message and textual diff.
> — <https://git-scm.com/docs/git-show>

> git fsck [--tags] [--root] [--unreachable]
> — <https://git-scm.com/docs/git-fsck>

> Print out objects that exist but that aren’t reachable from any of the reference nodes.
> — <https://git-scm.com/docs/git-fsck>

The usage quote of `git status` contains an invisible character after the dots, as do other usage lines with `…`. Take `git status [<options>]` instead.

## git reset --hard

**Proposed first line:** `IF you had no uncommitted changes` (fixed by the story). Confidence: high.

### Quotes

Condition and loss (uncommitted changes):

> In this particular case, we still have the v3 version of our file in a commit in our Git DB, and we could get it back by looking at our reflog, but if we had not committed it, Git still would have overwritten the file and it would be unrecoverable.
> — <https://git-scm.com/book/en/v2/Git-Tools-Reset-Demystified>

> Running git reset --hard ORIG_HEAD will let you go back to where you were, but it will discard your local changes, which you do not want.
> — <https://git-scm.com/docs/git-reset>

Condition and loss (untracked files in the way):

> Overwrite all files and directories with the version from <commit>, and may overwrite untracked files.
> — <https://git-scm.com/docs/git-reset>

The undo itself, which was still missing:

> It looks like the bottom commit is the one you lost, so you can recover it by creating a new branch at that commit.
> — <https://git-scm.com/book/en/v2/Git-Internals-Maintenance-and-Data-Recovery>

> Remember, anything that is committed in Git can almost always be recovered.
> — <https://git-scm.com/book/en/v2/Git-Basics-Undoing-Things>

> Often, the quickest way is to use a tool called git reflog.
> — <https://git-scm.com/book/en/v2/Git-Internals-Maintenance-and-Data-Recovery>

> Before the operation, ORIG_HEAD is set to the tip of the current branch.
> — <https://git-scm.com/docs/git-reset>

Period: none, see "How long commits stay".

### Options

| Option | Effect |
| --- | --- |
| `--hard` | needed. Without it the rule does not cover the command |
| `-q`, `--quiet`, `--no-quiet` | nothing |
| `--refresh`, `--no-refresh` | nothing |
| `--no-recurse-submodules` | nothing |
| `--recurse-submodules` | **worse**: also resets every active submodule. Leave out (DON'T KNOW) |
| `--soft`, `--mixed`, `--merge`, `--keep` | the last mode wins: leave out |
| `-p`, `-U`, `--inter-hunk-context`, `--auto-advance`, `-N`, `--pathspec-from-file`, `--pathspec-file-nul` | with `--hard`, `-p`, `-U` and `--pathspec-from-file` fail (tried). Leave all out |

- Worse option: exists (`--recurse-submodules`, also through the setting `submodule.recurse`, which nobody can see from the command).
- Options may stand before or after the commit (tried).
- `--`: what follows is a path, and `git reset --hard -- HEAD~1` fails with "Cannot do hard reset with paths". So set `SupportsDoubleDash: No`.

### Names

0 or 1 word: a commit (`HEAD~3`, a branch, a tag, a hash, `ORIG_HEAD`, `HEAD@{1}`). All mean the same for the answer. A path is not possible: a path or a second word fails, and nothing changes (tried).
Without a word, or with `HEAD` or `@`, no commit is lost, only uncommitted changes. The first line stays true, but the undo does nothing useful.

> <commit> defaults to HEAD.
> — <https://git-scm.com/docs/git-reset>

### Undo and checks

- After, check: `git reflog`. The line above (older than) `reset: moving to ...` has the hash.
- Undo: `git reset --keep <old-commit>`, with the hash from the person. It is **safer than `--hard`**: it stops when it would overwrite newer changes.

> git reset [--soft | --mixed [-N] | --hard | --merge | --keep] [-q] [<commit>]
> — <https://git-scm.com/docs/git-reset>

> If a file that is different between <commit> and HEAD has local changes, reset is aborted.
> — <https://git-scm.com/docs/git-reset>

- Gentlest other undo: `git branch <new-branch> <old-commit>`, which changes no file.
- Do not print `HEAD@{1}` as a fixed text: it is right only while HEAD has not moved again. `ORIG_HEAD` has the same problem.
- Before, check: `git status`. It does not show ignored files, and an ignored file can be overwritten (tried).
- After the run, nothing can show whether there were uncommitted changes.
- Note: `git config --get gc.reflogExpireUnreachable`.

### Trials

| Commands | Result |
| --- | --- |
| 4 commits, `git reset --hard HEAD~3`, `git reflog`, `git reset --keep <hash>` | all 4 commits and their files are back |
| unstaged edit before the reset | **gone**, in no object |
| new file, staged with `git add`, before the reset | gone from the folder. Its content was still a dangling blob in `git fsck --lost-found`, without a name |
| untracked file, no file of that name in the target | untouched |
| untracked file, same name in the target | **overwritten without a warning**, in no object |
| ignored file, same name in the target | **overwritten without a warning**, not shown by `git status` before |
| new edits after the reset, then `git reset --keep <hash>` | refused, edits kept. `git reset --hard <hash>` destroyed them |
| new untracked file in the way, then `--keep` | refused, file kept |
| `git gc` with default settings right after | commits still there |
| `git gc` with `gc.reflogExpireUnreachable=now`, `gc.reflogExpire=now`, `gc.pruneExpire=now` | commits gone at once |
| `core.logAllRefUpdates=false` | reflog empty, only `ORIG_HEAD` still knew the commit |
| `git -C <dir> reset --hard HEAD~2`, then every command with `git -C <dir>` | works |

### Doubts

- "Uncommitted changes" has to include untracked and ignored files with the same name as a file in the target. Put this in `lost`.
- `git reflog` shows HEAD of this worktree only.

## git branch -D

**Proposed first line:** `IF git has not cleaned up its commits yet`. Confidence: high for the IF, medium for the wording. No time limit.

### Quotes

> Generally, this happens because you force-delete a branch that had work on it, and it turns out you wanted the branch after all; or you hard-reset a branch, thus abandoning commits that you wanted something from.
> — <https://git-scm.com/book/en/v2/Git-Internals-Maintenance-and-Data-Recovery>

> Even commits that were on branches that were deleted or commits that were overwritten with an --amend commit can be recovered (see Data Recovery for data recovery).
> — <https://git-scm.com/book/en/v2/Git-Basics-Undoing-Things>

The second one carries the way back best. What ends it early: the three `git-gc` quotes at the top, above all the one about 2 weeks.

Loss:

> If the branch currently has a reflog then the reflog will also be deleted.
> — <https://git-scm.com/docs/git-branch>

The upstream setting and the description of the branch are lost as well. That was seen in the trial, but **no quote was found: leave it out**, or put it in a note without a claim.

### Options

> Shortcut for --delete --force.
> — <https://git-scm.com/docs/git-branch>

| Option | Effect |
| --- | --- |
| `-D` | needed. `-d -f` and `--delete --force` do the same (tried) |
| `-q`, `--quiet` | the hash is not printed, so the undo is harder. The answer stays |
| `-r`, `--remotes` | deletes remote-tracking branches, another case: leave out |
| `-d` without `-f` | refuses branches that are not merged, another case: leave out |
| `--delete-merged`, `--dry-run`, `-m`, `-c`, `-l` and all options for listing or creating | another action: leave out |

- Worse option: none known that works together with `-D`.
- Joined short options work (`-Dq`, tried). `--` works (`git branch -D -- name`, tried). Options may stand after the name (tried).

### Names

1 or more branches.

> With a -d or -D option, <branch-name> will be deleted. You may specify more than one branch for deletion.
> — <https://git-scm.com/docs/git-branch>

- A name can contain `/`, so the pattern has to take the rest: `<branch...>`.
- `HEAD~1` and `refs/heads/main` are "not found" (tried). `@{-1}` works and means the branch before this one (tried): it must not be copied into the undo.
- The branch that is checked out cannot be deleted (tried).

### Undo and checks

- Undo: `git branch <branch> <last-commit>`, the hash from the person.

> [--recurse-submodules] <branch-name> [<start-point>]
> — <https://git-scm.com/docs/git-branch>

> For example, you can start a branch named recover-branch at that commit (ab1afef):
> — <https://git-scm.com/book/en/v2/Git-Internals-Maintenance-and-Data-Recovery>

- The hash is **not in the original command**. It comes from the printed line `Deleted branch topic (was 95b152c).`, or from `git reflog`, or from `git fsck --unreachable --no-reflogs`.
- Before, check: `git rev-parse <branch>` prints the hash, to be written down. Page: `git-rev-parse`, usage quote below.

> git rev-parse [<options>] <arg>
> — <https://git-scm.com/docs/git-rev-parse>

- After, check: `git show --no-patch <last-commit>`, or `git reflog` when the hash is not known.
- Note: `git config --get gc.pruneExpire`.

### Trials

| Commands | Result |
| --- | --- |
| branch checked out before, then `git branch -D topic`, `git reflog`, `git branch topic <hash>` | both commits are back. The printed hash was **not needed**, the reflog had it |
| branch never checked out here, `git branch -q -D side` | not in the reflog at all. **Without the printed hash, only `git fsck` finds it** |
| never checked out, commit 3 weeks old, `git branch -D`, then `git gc` with default settings | **gone at once** |
| reflog, upstream setting and description of the branch | do not come back |
| two names, one of them wrong | the other one is deleted, exit code 1 |

### Doubts

- Pro Git says "almost always". With the last trial in mind, `IF` without any time is the most that can be promised.
- The default 30 days (AC2.8.6) must not be used here. They count only for a branch that was checked out in this worktree.

## git stash drop

**Proposed first line:** `NO dependable way back, only a chance to recover some of it`. Confidence: high.

### Quotes

> If you mistakenly drop or clear stash entries, they cannot be recovered through the normal safety mechanisms.
> — <https://git-scm.com/docs/git-stash>

> However, you can try the following incantation to get a list of stash entries that are still in your repository, but not reachable any more:
> — <https://git-scm.com/docs/git-stash>

> Remove a single stash entry from the list of stash entries.
> — <https://git-scm.com/docs/git-stash>

`IF` would also fit, but the page itself says "cannot be recovered through the normal safety mechanisms". The NO promises less.

### Options

| Option | Effect |
| --- | --- |
| `-q`, `--quiet` | the hash is not printed. The answer stays |

Worse option: none. `--` works, with nothing after it (tried). There is only one short option.

### Names

0 or 1: `stash@{<n>}`, a number, or `stash@{<time>}`. Without a name it is the latest. Two names fail (tried).

> A reference of the form stash@{<revision>}. When no <stash> is given, the latest stash is assumed (that is, stash@{0}).
> — <https://git-scm.com/docs/git-stash>

### Note instead of an undo

`git fsck --unreachable` lists what is still there and only reads. A stash is found as a commit. `git stash apply <commit>` brings it back:

> git stash apply [--index] [-q | --quiet]
> — <https://git-scm.com/docs/git-stash>

> Unlike pop, <stash> may be any commit that looks like a commit created by stash push or stash create.
> — <https://git-scm.com/docs/git-stash>

### Trials

| Commands | Result |
| --- | --- |
| `git stash drop` | prints `Dropped refs/stash@{0} (<hash>)` |
| `git stash apply <hash>` after the drop | changes are back, also the untracked file of `git stash push -u` |
| the incantation of the manual | finds only entries without an own message, because it looks for `WIP`. **A stash made with `-m` is missing from the list** |
| the same without `--grep=WIP` | finds both |
| objects 3 weeks old, `git stash drop`, `git gc` with default settings | **gone** |

## git stash clear

**Proposed first line:** `NO dependable way back, only a chance to recover some of it`. Confidence: high.

> Remove all the stash entries.
> — <https://git-scm.com/docs/git-stash>

> Note that those entries will then be subject to pruning, and may be impossible to recover (see EXAMPLES below for a possible strategy).
> — <https://git-scm.com/docs/git-stash>

The two quotes about "mistakenly drop or clear" count here too.

- Options: none. `-q` and any name fail (tried). `--` works. Worse option: none.
- Names: none. Loss: every stash entry of the repository.
- Note: `git fsck --unreachable`, as for `drop`. **No hash is printed**, so this is the only way to find them.
- Trial: after `git stash clear`, `git fsck --unreachable` still listed all entries, also after a `git gc` with default settings, because they were new. After `git gc --prune=now` none was left.

## git clean

**Proposed first line:** `NO way back is mentioned in the documentation`. Confidence: high that it is a NO, medium for the form.

### Quotes

> Cleans the working tree by recursively removing files that are not under version control, starting from the current directory.
> — <https://git-scm.com/docs/git-clean>

> If you change your mind, there is often no retrieving the content of those files.
> — <https://git-scm.com/book/en/v2/Git-Tools-Stashing-and-Cleaning>

Because of "often", this sentence does not carry "the documentation says it cannot be undone". No page describes a way back, so the form "not mentioned" is right, with this sentence as a second quote. Pages read: `docs/git-clean` and the chapter above.

> Normally, only files unknown to Git are removed, but if the -x option is specified, ignored files are also removed.
> — <https://git-scm.com/docs/git-clean>

### Options

| Option | Effect |
| --- | --- |
| `-f`, `--force` | needed unless `clean.requireForce` is false. Given twice, nested repositories go too. The answer stays |
| `-d` | also folders. The answer stays |
| `-x`, `-X` | also, or only, ignored files. The answer stays |
| `-e <pattern>`, `--exclude=<pattern>` | takes a value. The answer stays |
| `-q`, `-i`, `--interactive` | nothing |
| `-n`, `--dry-run` | **nothing is deleted**, also with `-f` (tried). A NO would be wrong: use an outcome that is not certain |

- Worse option: none, because the answer is already NO.
- Joined short options work: the page `gitcli` names `git clean -fdx`. `--` works (tried).
- Without `-f` it refuses by default (tried). The setting cannot be seen, so keep the NO.

> Don’t actually remove anything, just show what would be done.
> — <https://git-scm.com/docs/git-clean>

### Names

0 or more paths. Without one, everything from the current folder down.

### Trials

`git clean -f`, `-fd`, `-fdx`, `-fX`: the files are in no object and not in the reflog. Nothing brings them back. One exception: a file that was once staged with `git add` was still a dangling blob, without its name.

## git push --force

**Proposed first line:** `IF your clone has the commits that were overwritten`. Confidence: medium.

### Quotes

Loss:

> It can cause the remote repository to lose commits; use it with care.
> — <https://git-scm.com/docs/git-push>

> If somebody else built on top of your original history while you are rebasing, the tip of the branch at the remote may advance with their commit, and blindly pushing with --force will lose their work.
> — <https://git-scm.com/docs/git-push>

> Commits A and B would no longer belong to a branch with a symbolic name, and so would be unreachable.
> — <https://git-scm.com/docs/git-push>

> As such, these commits would be removed by a git gc command on the origin repository.
> — <https://git-scm.com/docs/git-push>

Way back. The only page that says it can be recovered is from GitHub, and it is about GitHub only:

> If you cannot find or open the SHA, or if the branch was deleted, ask a collaborator who still has the commit in a local clone to push it to a new branch.
> — <https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits>

> If a force push overwrote branch history, you may be able to recover it on GitHub, including in a private repository.
> — <https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits>

git's own page carries the mechanism:

> The <src> is often the name of the local branch to push, but it can be any arbitrary "SHA-1 expression" (see gitrevisions[7]).
> — <https://git-scm.com/docs/git-push>

Period: none is documented for the remote.

### Options

| Option | Effect |
| --- | --- |
| `-f`, `--force` | needed |
| `--force-with-lease[=...]`, `--force-if-includes` | next to `--force` they add no protection, see the quote below. Alone they are not this command |
| `-q`, `-v`, `--progress`, `--porcelain`, `--thin`, `--no-thin`, `-4`, `-6`, `-u`, `--set-upstream`, `--atomic`, `--verify`, `--no-verify`, `--signed`, `-o`, `--push-option` | nothing for the answer. `-o` takes a value |
| `--repo=<repository>` | selects the place |
| `--receive-pack`, `--exec` | another program on the remote: leave out |
| `--all`, `--branches`, `--tags`, `--follow-tags` | more refs: leave out |
| `--mirror`, `--prune`, `-d`, `--delete` | **worse**: refs are deleted on the remote. Leave out |
| `--recurse-submodules=...` | **worse** with `on-demand` or `only`: also pushes submodules. Leave out |
| `-n`, `--dry-run` | nothing is sent: leave out |

> This flag disables that check, the other safety checks in PUSH RULES below, and the checks in --force-with-lease.
> — <https://git-scm.com/docs/git-push>

- Worse option: exists. Joined short options work (`-fq`, tried), and options may stand after the names (tried). `--` works (tried).

### Names

`[<repository> [<refspec>...]]`: a remote, a URL or a group, then 0 or more refspecs.

- `git push --force origin main`: one branch. This is the case to cover.
- `src:dst`: the branch on the remote is `dst`, and the undo has to use it.
- `:branch` deletes. `:` and patterns with `*` push many. `+branch` is force without the option. Leave all out.
- Without a refspec, the settings decide:

> Note that --force applies to all the refs that are pushed, hence using it with push.default set to matching or with multiple push destinations configured with remote.<name>.push may overwrite refs other than the current branch (including local refs that are strictly behind their remote counterpart).
> — <https://git-scm.com/docs/git-push>

- The form has one kind of thing. Here word 1 is the remote and the others are refs. Either the form learns this, or `<remote>` and `<branch>` are filled in by the person.

### Undo and checks

- Undo: `git push --force-with-lease=<branch>:<new-commit> <remote> <old-commit>:<branch>`. It refuses when somebody has pushed since (tried). Simpler, but it can destroy newer work: `git push --force <remote> <old-commit>:<branch>`.

> --force-with-lease=<refname>:<expect> will protect <refname> (alone), if it is going to be updated, by requiring its current value to be the same as the specified value <expect> (which is allowed to be different from the remote-tracking branch we have for the refname, or we do not even have to have such a remote-tracking branch when this form is used).
> — <https://git-scm.com/docs/git-push>

- `<old-commit>` is not in the original command. The push prints it: `+ <old>...<new> main -> main (forced update)`.

> For a successfully pushed ref, the summary shows the old and new values of the ref in a form suitable for using as an argument to git log (this is <old>..<new> in most cases, and <old>...<new> for forced non-fast-forward updates).
> — <https://git-scm.com/docs/git-push>

- Before, check: `git ls-remote <remote> <branch>` shows the hash on the remote. Then `git show --no-patch <hash>` shows whether this clone has it.

> Displays references available in a remote repository along with the associated object IDs.
> — <https://git-scm.com/docs/git-ls-remote>

- After, check: `git show --no-patch <old-commit>`. When the hash is lost: `git reflog show <remote>/<branch>`, but only if it was fetched.

### Trials (remote: a local bare repository)

| Commands | Result |
| --- | --- |
| a colleague's commit was never fetched, `git push --force origin main` | overwritten without a warning. The old hash is printed |
| undo from this clone | **fails**: this clone does not have the commit |
| undo from the colleague's clone, `git push --force origin <old>:refs/heads/main` | old state is back |
| the old commit was fetched before the push, `git push --force origin <old>:main` | old state is back. `git reflog show origin/main` had the hash |
| undo with `--force-with-lease=main:<new>` after somebody else pushed | refused, their work is kept |
| `receive.denyNonFastForwards=true` on the remote | the forced push is refused |
| new bare repository | has no reflog. The old commit was still there as an unreachable object, and `git fetch origin <full hash>` got it. Not documented as a way back: leave out |

### Doubts

- "Your clone" is too narrow in fact: any clone will do. "IF a clone still has the overwritten commits" is truer, but then the check works only for one's own clone.
- A URL as remote can hold a password. Never repeat it in a command.

## gh repo delete

**Proposed first line:** `IF it was not part of a fork network that still has repositories, until 90 days after you run it`. Confidence: high.

### Quotes

> A deleted repository can be restored within 90 days, unless the repository was part of a fork network that is not currently empty.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

> If your repository was part of a fork network, it cannot be restored unless every other repository in the network is deleted or has been detached from the network.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

> A fork network consists of a parent repository, the repository's forks, and forks of the repository's forks.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

Losses:

> Restoring a repository will not restore team permissions.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

> Deleting a private repository that is not itself a fork also deletes its forks, including forks you may not be able to see.
> — <https://cli.github.com/manual/gh_repo_delete>

Note:

> It can take up to an hour after a repository is deleted before that repository is available for restoration.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

Who can do it:

> Organization owners can restore deleted repositories that were owned by the organization.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

Period: 90 days, fixed. No setting is mentioned.

### Options

| Option | Effect |
| --- | --- |
| `--yes` | nothing |
| `--accept-cascading-deletion-of-private-forks` | nothing new: the forks go in either case. It does show that there may be forks |

- No short options. Worse option: none on the page.

### Names

0 or 1, the same forms as `gh repo archive`: `<name>`, `<owner>/<name>`, `<host>/<owner>/<name>`, a URL.

> With no argument, deletes the current repository.
> — <https://cli.github.com/manual/gh_repo_delete>

The page is for github.com. With another host the rule should not answer (DON'T KNOW). On GitHub Enterprise Server somebody else has to do it, and the page says only "usually":

> Usually, deleted repositories can be restored within 90 days by an enterprise owner on your GitHub Enterprise Server instance.
> — <https://docs.github.com/en/enterprise-server@3.23/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

### Undo and checks

By hand, on the website. For a personal account: Settings, Repositories, Deleted repositories. For an organization: its Settings, Deleted repositories.

> Under "Repositories", click Deleted repositories.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

> Next to the repository you want to restore, click Restore.
> — <https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository>

- Before, check: `gh repo view <repository> --json isFork,forkCount`. "Is `isFork` false and `forkCount` 0?"

> gh repo view [<repository>] [flags]
> — <https://cli.github.com/manual/gh_repo_view>

> Output JSON with the specified fields
> — <https://cli.github.com/manual/gh_repo_view>

  The page lists both fields under "JSON Fields", but explains neither. The output quote can only be that list: `forkCount, fundingLinks` and `isEmpty, isFork, isInOrganization`.
- After: no command shows it. The page "Deleted repositories" does.
- Tried: no, not on a real account.

### Doubts

- Whether private forks that were deleted along with it can be restored is not said: leave out.
- For an organization, someone who may delete is not always someone who may restore (owners only). A note is needed.
- `gh repo view` without a name after the deletion fails, so the check is for before only.

## npm unpublish

**Proposed first line:** `NO the documentation says it cannot be undone`. Confidence: high for the public registry.

### Quotes

> Once you have unpublished a package, you will not be able to undo the unpublish.
> — <https://docs.npmjs.com/policies/unpublish>

> Once package@version has been used, you can never use it again.
> — <https://docs.npmjs.com/policies/unpublish>

> Even if you unpublish a package version, that specific name and version combination can never be reused.
> — <https://docs.npmjs.com/cli/v12/commands/npm-unpublish>

Notes:

> If you entirely unpublish all versions of a package, you may not publish any new versions of that package until 24 hours have passed.
> — <https://docs.npmjs.com/policies/unpublish>

`docs.npmjs.com/policies/unpublish` answers with a redirect to the same address with a `/` at the end.

### Options

| Option | Effect |
| --- | --- |
| `-f`, `--force` | allows all versions at once. The answer stays |
| `--dry-run` | **nothing is deleted**: use an outcome that is not certain |
| `-w`, `--workspace <name>`, `--workspaces` | name other packages. The answer stays, but `lost` cannot name them |
| `--otp=<code>` | nothing. Never repeat the value |
| `--registry <url>` | **another registry, with other rules**: DON'T KNOW |

npm takes every setting as an option, and before the subcommand too. Unknown ones should give DON'T KNOW only if they could change the registry (`--registry`, `--@scope:registry`, `--userconfig`). Worse option: none, the answer is already NO.

### Names

0 or 1 on the usage line: `<name>`, `<name>@<version>`, `@<scope>/<name>`, `@<scope>/<name>@<version>`. Without a name, the package in the current folder. Without a version, all versions.

> If you do not specify a package name at all, the name and version to be unpublished will be pulled from the project in the current directory.
> — <https://docs.npmjs.com/cli/v12/commands/npm-unpublish>

### Trial

None, as agreed. No undo steps.

### Doubts

- A scope can be set to another registry in `.npmrc`. takebacks cannot see that. The NO is then too strict, never too generous.

## docker compose down -v

**Proposed first line:** `NO way back is mentioned in the documentation`. Confidence: high.

### Quotes

> Remove named volumes declared in the "volumes" section of the Compose file and anonymous volumes attached to containers
> — <https://docs.docker.com/reference/cli/docker/compose/down/>

> Stops containers and removes containers, networks, volumes, and images created by up.
> — <https://docs.docker.com/reference/cli/docker/compose/down/>

> Networks and volumes defined as external are never removed.
> — <https://docs.docker.com/reference/cli/docker/compose/down/>

Pages read that mention no way back: `reference/cli/docker/compose/down/`, `engine/storage/volumes/`, `reference/compose-file/volumes/`, `reference/cli/docker/volume/rm/`. The page about volumes describes restoring only from a backup that was made before.

### Options of `down`

| Option | Effect |
| --- | --- |
| `-v`, `--volumes` | needed. Without it, not covered |
| `--remove-orphans` | removes more containers. The answer stays |
| `--rmi local` or `all` | removes images too. The answer stays |
| `-t`, `--timeout <seconds>` | nothing |
| `--dry-run` | also accepted here (help of Docker Compose 5.7.0, not on the page). **Nothing is deleted**: not certain |

### Options of `docker compose` (between `compose` and `down`)

| Option | Effect |
| --- | --- |
| `-f`, `--file`, `--project-directory`, `-p`, `--project-name`, `--env-file`, `--profile` | select the project or a part of it. Carry over (`-f` and `--profile` can be repeated) |
| `--dry-run` | **nothing is deleted**: not certain |
| `--all-resources`, `--ansi`, `--compatibility`, `--parallel`, `--progress` | nothing for the answer |

### Options of `docker` (between `docker` and `compose`)

| Option | Effect |
| --- | --- |
| `-c`, `--context`, `-H`, `--host` | select the place |
| `--config`, `--tls`, `--tlscacert`, `--tlscert`, `--tlskey`, `--tlsverify` | belong to the connection: carry over or leave out |
| `-D`, `--debug`, `-l`, `--log-level` | nothing |

- `-f` means `--file` before `down`. `-v` directly after `docker` means the version. So the place of an option matters: the form knows "after the tool" and "after the command", but not "between `compose` and `down`".
- Worse option: none, the answer is already NO.

### Names

0 or more services (`docker compose down [OPTIONS] [SERVICES]`). They are services, not volumes, so `lost` cannot name a volume.

### Check

Not needed for a NO. No trial, because there is no undo.

## rm

**Proposed first line:** `NO dependable way back, only a chance to recover some of it` (fixed by the story). Confidence: high.

### Quotes

> Note that if you use rm to remove a file, it might be possible to recover some of its contents, given sufficient expertise and/or time.
> — <https://manpages.debian.org/bookworm/coreutils/rm.1.en.html>

> rm removes each specified file.
> — <https://manpages.debian.org/bookworm/coreutils/rm.1.en.html>

The current GNU manual says it more hopefully. It is not a way back either, so take the Debian page:

> Warning: If you use rm to remove a file, it is usually possible to recover the contents of that file.
> — <https://www.gnu.org/software/coreutils/manual/html_node/rm-invocation.html>

### Options

| Option | Effect |
| --- | --- |
| `-r`, `-R`, `--recursive`, `-d`, `--dir` | also folders. The answer stays |
| `-f`, `--force`, `-i`, `-I`, `--interactive[=WHEN]`, `-v`, `--verbose` | nothing |
| `--one-file-system`, `--preserve-root[=all]`, `--no-preserve-root` | nothing for the answer |
| `-x`, `-P` | macOS only, nothing for the answer |
| `-W` | macOS only: tries to **undelete**. Leave out |
| `--help`, `--version` | nothing is deleted: leave out |

- Worse option: none (fixed by the story). Joined short options work (`-rf`). `--` is supported on Linux and macOS.

> To remove a file whose name starts with a '-', for example '-foo', use one of these commands:
> — <https://manpages.debian.org/bookworm/coreutils/rm.1.en.html>

### Names

1 or more paths, any form.

> rm [OPTION]... [FILE]...
> — <https://manpages.debian.org/bookworm/coreutils/rm.1.en.html>

### Trial

None: there is no undo to try.
