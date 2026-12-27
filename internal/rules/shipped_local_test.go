package rules

const (
	gitDocs   = "https://git-scm.com/docs/"
	gitBook   = "https://git-scm.com/book/en/v2/"
	restoring = "https://docs.github.com/en/repositories/creating-and-managing-repositories/restoring-a-deleted-repository"
	ghManual  = "https://cli.github.com/manual/"
	npmPolicy = "https://docs.npmjs.com/policies/unpublish"
	composeRm = "https://docs.docker.com/reference/cli/docker/compose/down/"
	debianRm  = "https://manpages.debian.org/bookworm/coreutils/rm.1.en.html"
)

var (
	reflogQuotes = [][3]string{
		{"git reflog", "git reflog [show] [<log-options>] [<ref>]", gitDocs + "git-reflog"},
		{"the output of git reflog", `The "show" subcommand (which is also the default, in the absence of any subcommands) shows the log of the reference provided in the command-line (or HEAD, by default).`, gitDocs + "git-reflog"},
		{"git config --get", "Replaced by git config get [--value=<pattern>] <name>.", gitDocs + "git-config"},
		{"the output of git config --get", "Emits the value of the specified key.", gitDocs + "git-config"},
	}
	stashQuotes = [][3]string{
		{"only a chance", "If you mistakenly drop or clear stash entries, they cannot be recovered through the normal safety mechanisms.", gitDocs + "git-stash"},
		{"only a chance", "However, you can try the following incantation to get a list of stash entries that are still in your repository, but not reachable any more:", gitDocs + "git-stash"},
		{"only a chance", "Unlike pop, <stash> may be any commit that looks like a commit created by stash push or stash create.", gitDocs + "git-stash"},
		{"git fsck --unreachable", "git fsck [--tags] [--root] [--unreachable]", gitDocs + "git-fsck"},
		{"the output of git fsck --unreachable", "Print out objects that exist but that aren’t reachable from any of the reference nodes.", gitDocs + "git-fsck"},
	}
)

// localQuotes are those of the local commands and of code hosting.
var localQuotes = map[string][][3]string{
	"git reset": append([][3]string{
		{"only committed work comes back", "In this particular case, we still have the v3 version of our file in a commit in our Git DB, and we could get it back by looking at our reflog, but if we had not committed it, Git still would have overwritten the file and it would be unrecoverable.", gitBook + "Git-Tools-Reset-Demystified"},
		{"the undo", "It looks like the bottom commit is the one you lost, so you can recover it by creating a new branch at that commit.", gitBook + "Git-Internals-Maintenance-and-Data-Recovery"},
		{"the old commits stay for a while", "git reflog expire removes reflog entries older than this time and are not reachable from the current tip; defaults to 30 days.", gitDocs + "git-gc"},
		{"another setting for the days", reflogExpire, gitDocs + "git-gc"},
		{"a setting for some refs only", patternSetting, gitDocs + "git-gc"},
		{"the days count from the age of the entry", reflogExpire, gitDocs + "git-gc"},
		{"another name for the old commit", origHead, gitDocs + "git-reset"},
		{"settings can hide changes from the check", eachUntracked, gitDocs + "git-status"},
		{"settings can hide changes from the check", untrackedSetting, gitDocs + "git-status"},
		{"settings can hide changes from the check", noneIgnored, gitDocs + "git-status"},
		{"a mark can hide changes from the check", assumeUnchanged, gitDocs + "git-update-index"},
		{"what is lost", "Running git reset --hard ORIG_HEAD will let you go back to where you were, but it will discard your local changes, which you do not want.", gitDocs + "git-reset"},
		{"what is lost", "Overwrite all files and directories with the version from <commit>, and may overwrite untracked files.", gitDocs + "git-reset"},
		{"a setting can reset submodules as well", submoduleSetting, gitDocs + "git-config"},
		{"a setting can reset submodules as well", submoduleReset, gitDocs + "git-reset"},
		{"git status --short --untracked-files=all --ignore-submodules=none", "git status [<options>]", gitDocs + "git-status"},
		{"the output of git status --short", "Displays paths that have differences between the index file and the current HEAD commit, paths that have differences between the working tree and the index file, and paths in the working tree that are not tracked by Git (and are not ignored by gitignore[5]).", gitDocs + "git-status"},
		{"git branch rescue", "[--recurse-submodules] <branch-name> [<start-point>]", gitDocs + "git-branch"},
	}, reflogQuotes...),
	"git branch": append([][3]string{
		{"git cleans up old commits by itself", "Prune loose objects older than date (default is 2 weeks ago, overridable by the config variable gc.pruneExpire).", gitDocs + "git-gc"},
		{"git cleans up old commits by itself", "When common porcelain operations that create objects are run, they will check whether the repository has grown substantially since the last maintenance, and if so run git gc automatically.", gitDocs + "git-gc"},
		{"the undo", "Even commits that were on branches that were deleted or commits that were overwritten with an --amend commit can be recovered (see Data Recovery for data recovery).", gitBook + "Git-Basics-Undoing-Things"},
		{"the undo", "For example, you can start a branch named recover-branch at that commit (ab1afef):", gitBook + "Git-Internals-Maintenance-and-Data-Recovery"},
		{"what is always lost", branchReflog, gitDocs + "git-branch"},
		{"lost when git has cleaned up", "Prune loose objects older than date (default is 2 weeks ago, overridable by the config variable gc.pruneExpire).", gitDocs + "git-gc"},
		{"git branch <branch>", "[--recurse-submodules] <branch-name> [<start-point>]", gitDocs + "git-branch"},
		{"git show --no-patch", "git show [<options>]", gitDocs + "git-show"},
		{"the output of git show --no-patch", "For commits it shows the log message and textual diff.", gitDocs + "git-show"},
	}, reflogQuotes...),
	"git push": {
		{"a clone can still have the commits", pushFromAClone, gitHubLost},
		{"the undo", "The simplest way to push is git push <remote> <branch>.", gitDocs + "git-push"},
		{"the undo", pushRefspec, gitDocs + "git-push"},
		{"the remote may not keep them", pushDangling, gitDocs + "git-push"},
		{"the remote may not keep them", pushCollected, gitDocs + "git-push"},
		{"the remote may not keep them", pushMaintained, gitDocs + "git-config"},
		{"the push prints the old commit", pushSummary, gitDocs + "git-push"},
		{"the push prints the old commit", pushQuiet, gitDocs + "git-push"},
		{"the reflog of the remote's branch", pushReflog, gitDocs + "git-reflog"},
		{"it can overwrite several branches", pushAllRefs, gitDocs + "git-push"},
		{"what a fetch does to the protection", pushFetch, gitDocs + "git-push"},
		{"settings for the branches", pushSettings, gitDocs + "git-push"},
		{"a remote that is a mirror", pushMirror, gitDocs + "git-push"},
		{"other addresses for pushing", pushAddresses, gitDocs + "git-push"},
		{"a shallow clone", pushShallow, gitDocs + "git-config"},
		{"another way on GitHub", pushOnGitHub, gitHubLost},
		{"what is lost", pushDangling, gitDocs + "git-push"},
		{"what is lost", pushCollected, gitDocs + "git-push"},
		{"what is lost", pushOthers, gitDocs + "git-push"},
		{"git push <remote>", pushRefspec, gitDocs + "git-push"},
		{"git ls-remote", "git ls-remote [--branches] [--tags] [--refs] [--upload-pack=<exec>]", gitDocs + "git-ls-remote"},
		{"the output of git ls-remote", pushListed, gitDocs + "git-ls-remote"},
		{"git show --no-patch", "git show [<options>]", gitDocs + "git-show"},
		{"the output of git show --no-patch", "For commits it shows the log message and textual diff.", gitDocs + "git-show"},
	},
	"git stash drop": append([][3]string{
		{"what the command does", "Remove a single stash entry from the list of stash entries.", gitDocs + "git-stash"},
	}, stashQuotes...),
	"git stash clear": append([][3]string{
		{"what the command does", "Remove all the stash entries.", gitDocs + "git-stash"},
		{"what the command does", "Note that those entries will then be subject to pruning, and may be impossible to recover (see EXAMPLES below for a possible strategy).", gitDocs + "git-stash"},
	}, stashQuotes...),
	"git clean": {
		{"what the command does", "Cleans the working tree by recursively removing files that are not under version control, starting from the current directory.", gitDocs + "git-clean"},
		{"what is lost", "Normally, only files unknown to Git are removed, but if the -x option is specified, ignored files are also removed.", gitDocs + "git-clean"},
		{"what is lost", "If you change your mind, there is often no retrieving the content of those files.", gitBook + "Git-Tools-Stashing-and-Cleaning"},
	},
	"gh repo delete": {
		{"it can be undone outside a fork network", "If your repository was part of a fork network, it cannot be restored unless every other repository in the network is deleted or has been detached from the network.", restoring},
		{"it can be undone outside a fork network", "A fork network consists of a parent repository, the repository's forks, and forks of the repository's forks.", restoring},
		{"the period", "A deleted repository can be restored within 90 days, unless the repository was part of a fork network that is not currently empty.", restoring},
		{"the undo", `Under "Repositories", click Deleted repositories.`, restoring},
		{"the undo", "Next to the repository you want to restore, click Restore.", restoring},
		{"who can restore it, and how soon", "Organization owners can restore deleted repositories that were owned by the organization.", restoring},
		{"who can restore it, and how soon", "It can take up to an hour after a repository is deleted before that repository is available for restoration.", restoring},
		{"what is always lost", "Restoring a repository will not restore team permissions.", restoring},
		{"the forks of a private repository", "Deleting a private repository that is not itself a fork also deletes its forks, including forks you may not be able to see.", ghManual + "gh_repo_delete"},
		{"the repository without a name", "With no argument, deletes the current repository.", ghManual + "gh_repo_delete"},
		{"gh repo view", "gh repo view [<repository>] [flags]", ghManual + "gh_repo_view"},
		{"the output of gh repo view", "isEmpty, isFork, isInOrganization", ghManual + "gh_repo_view"},
		{"the output of gh repo view", "forkCount, fundingLinks", ghManual + "gh_repo_view"},
	},
	"npm unpublish": {
		{"it cannot be undone", "Once you have unpublished a package, you will not be able to undo the unpublish.", npmPolicy},
		{"what is lost", "Once package@version has been used, you can never use it again.", npmPolicy},
		{"what is lost", "Even if you unpublish a package version, that specific name and version combination can never be reused.", "https://docs.npmjs.com/cli/v12/commands/npm-unpublish"},
		{"a new version has to wait", "If you entirely unpublish all versions of a package, you may not publish any new versions of that package until 24 hours have passed.", npmPolicy},
	},
	"docker compose down": {
		{"what the command does", "Stops containers and removes containers, networks, volumes, and images created by up.", composeRm},
		{"what is lost", `Remove named volumes declared in the "volumes" section of the Compose file and anonymous volumes attached to containers`, composeRm},
		{"the containers are lost", composeContainers, composeRm},
		{"the images are lost", composeImages, composeRm},
		{"external volumes stay", "Networks and volumes defined as external are never removed.", composeRm},
	},
	"rm": {
		{"only a chance", "Note that if you use rm to remove a file, it might be possible to recover some of its contents, given sufficient expertise and/or time.", debianRm},
		{"what the command does", "rm removes each specified file.", debianRm},
	},
}

// aDayLater are the quotes that were looked up a day later than the others.
var aDayLater = []string{
	submoduleSetting, submoduleReset, reflogExpire, origHead, eachUntracked, untrackedSetting, noneIgnored,
	branchReflog, composeContainers, composeImages, patternSetting, assumeUnchanged,
	pushFromAClone, "The simplest way to push is git push <remote> <branch>.", pushRefspec, pushDangling, pushCollected, pushMaintained,
	pushSummary, pushQuiet, pushReflog, pushAllRefs, pushFetch, pushOthers, pushListed,
	pushSettings, pushMirror, pushAddresses, pushShallow, pushOnGitHub,
	"git ls-remote [--branches] [--tags] [--refs] [--upload-pack=<exec>]",
	helmRollsBack, targetOption,
	helmReplace, customObjects, cleanUpVolume, preBind, bindsTheVolume, reservesVolume, forceNotRecommended, otherState, noUndo,
}

const (
	reflogExpire      = "git reflog expire removes reflog entries older than this time; defaults to 90 days."
	origHead          = "Before the operation, ORIG_HEAD is set to the tip of the current branch."
	eachUntracked     = "Also show individual files in untracked directories."
	untrackedSetting  = "The default can be changed using the status.showUntrackedFiles configuration variable documented in git-config[1]."
	noneIgnored       = "none will consider the submodule modified when it either contains untracked or modified files or its HEAD differs from the commit recorded in the superproject and can be used to override any settings of the ignore option in git-config[1] or gitmodules[5]."
	branchReflog      = "If the branch currently has a reflog then the reflog will also be deleted."
	patternSetting    = "the setting applies only to the refs that match the <pattern>."
	assumeUnchanged   = "it makes Git to omit any checking and assume it has not changed."
	composeContainers = "Containers for services defined in the Compose file."
	composeImages     = `Remove images used by services. "local" remove only images that don't have a custom tag`

	gitHubLost     = "https://docs.github.com/en/pull-requests/how-tos/commit-changes/troubleshooting-commits"
	pushFromAClone = "ask a collaborator who still has the commit in a local clone to push it to a new branch."
	pushRefspec    = "The format for a refspec is [+]<src>[:<dst>], for example main, main:other, or HEAD^:refs/heads/main."
	pushDangling   = "This can leave unreferenced commits dangling in the origin repository."
	pushCollected  = "As such, these commits would be removed by a git gc command on the origin repository."
	pushMaintained = `By default, git-receive-pack will run "git maintenance run --auto" after receiving data from git-push and updating refs.`
	pushSummary    = "the summary shows the old and new values of the ref in a form suitable for using as an argument to git log"
	pushQuiet      = "Suppress all output, including the listing of updated refs, unless an error occurs."
	pushReflog     = "record when the tips of branches and other references were updated in the local repository."
	pushAllRefs    = "Note that --force applies to all the refs that are pushed"
	pushFetch      = "interacts very badly with anything that implicitly runs git fetch on the remote to be pushed to in the background"
	pushOthers     = "blindly pushing with --force will lose their work."
	pushListed     = "Displays references available in a remote repository along with the associated object IDs."
	pushSettings   = "<src> without a :<dst> means to update the same ref as the <src>, unless the remote.<repository>.push configuration specifies a different <dst>."
	pushMirror     = "deleted refs will be removed from the remote end. This is the default if the configuration option remote.<remote>.mirror is set."
	pushAddresses  = "Pushing to a remote affects all defined pushurls or all defined urls if no pushurls are defined. Fetch, however, will only fetch from the first defined url if multiple urls are defined."
	pushShallow    = "If set to true, .git/shallow can be updated when new refs require new shallow roots. Otherwise those refs are rejected."
	pushOnGitHub   = "If a force push overwrote branch history, you may be able to recover it on GitHub, including in a private repository."

	submoduleSetting = "A boolean indicating if commands should enable the --recurse-submodules option by default."
	submoduleReset   = "using --recurse-submodules will also recursively reset the working tree of all active submodules according to the commit recorded in the superproject"
)
