package cli

import (
	"slices"
	"strings"
	"testing"
)

const (
	onlyChance   = "NO dependable way back, only a chance to recover some of it"
	notMentioned = "NO way back is mentioned in the documentation"
	isDocumented = "NO the documentation says it cannot be undone"
	triedToday   = "tried: yes 2026-12-28 git 2.98.0"
)

// gitWithPlace gives the commands of rows the place that the command has.
func gitWithPlace(place string, rows ...string) []string {
	placed := make([]string, len(rows))
	for i, row := range rows {
		placed[i] = strings.Replace(row, "| git ", "| git"+place+" ", 1)
	}
	return placed
}

// resetRows are those of git reset --hard, with the start of the note about the
// usual 30 days.
func resetRows(ranGiven bool, usual string) []string {
	rows := []string{"lost: uncommitted changes, and any untracked or ignored files it overwrote"}
	if !ranGiven {
		rows = append(rows, "before: does this print nothing? it does not show ignored files, or files marked with assume-unchanged | git status --short --untracked-files=all --ignore-submodules=none")
	}
	return append(
		rows,
		"after: nothing can show this any more",
		"undo: | git reflog",
		"undo: | git branch rescue <commit-from-the-reflog>",
		"note: "+usual+" Settings can make that shorter. No output from this one means the default: | git config --get gc.reflogExpireUnreachable",
		"note: this setting can make it shorter too. No output means its default of 90 days: | git config --get gc.reflogExpire",
		"note: a setting for some refs only is not shown by these two commands",
		"note: the days count from the age of each entry in the reflog, not from the reset. When the last commit is old, it can be gone right after the reset",
		"note: right after the reset, ORIG_HEAD names the old commit too",
		"note: an ignored file that is in the way is overwritten too",
		`note: if the setting "submodule.recurse" is on, submodules are reset as well`,
		`note: the branch "rescue" has the old commits, and your own branch stays where it is. Take another name when "rescue" exists already`,
		triedToday,
	)
}

func TestExpectedAnswersForGitReset(t *testing.T) {
	const (
		first  = "IF you had no uncommitted changes"
		byRule = "git keeps the old commits for 30 days by default."
		before = "git's default of 30 days has not passed yet."
		after  = "git's default of 30 days has passed, so the commits may be gone."
	)
	for _, test := range []expected{
		{"git reset --hard HEAD~3", "", 3, first, resetRows(false, byRule)},
		{"git reset --hard", "", 3, first, resetRows(false, byRule)},
		{"sudo git reset origin/main --hard -q", "", 3, first, resetRows(false, byRule)},
		{"git -C ../site reset --hard HEAD~3", "", 3, first, gitWithPlace(" -C ../site", resetRows(false, byRule)...)},
		{"git -C ../site reset --hard HEAD~3", "29d", 3, first, gitWithPlace(" -C ../site", resetRows(true, before)...)},
		// The usual end never changes the answer: one second before, at and after it.
		{"git reset --hard HEAD~3", "2026-11-26T05:10:01", 3, first, resetRows(true, before)},
		{"git reset --hard HEAD~3", "2026-11-26T05:10:00", 3, first, resetRows(true, after)},
		{"git reset --hard HEAD~3", "2026-11-26T05:09:59", 3, first, resetRows(true, after)},
		{"git reset --hard HEAD~3", "400d", 3, first, resetRows(true, after)},
	} {
		test.check(t)
	}
}

func branchRows(reflog, commits string, undo ...string) []string {
	rows := []string{"lost: " + reflog, "lost: " + commits, "after: is the commit still there? | git show --no-patch <last-commit>"}
	for _, step := range undo {
		rows = append(rows, "undo: | "+step)
	}
	return append(
		rows,
		"note: the deletion prints the last commit, unless it has --quiet",
		"note: in a trial, the upstream and the description of the branch did not come back",
		"note: if the branch was checked out in this folder, this shows the commit as well: | git reflog",
		"note: this shows how long git keeps such commits. No output means its default of 2 weeks, counted from the age of the commit: | git config --get gc.pruneExpire",
		triedToday,
	)
}

func TestExpectedAnswersForGitBranch(t *testing.T) {
	const first = "IF git has not cleaned up its commits yet"
	one := branchRows(
		"the reflog of the branch topic",
		"the commits that only the branch topic had, if git has cleaned them up", "git branch topic <last-commit>",
	)
	for _, test := range []expected{
		{"git branch -D topic", "", 3, first, one},
		{"git branch -D topic", "400d", 3, first, one},
		{"git branch -qD -- topic", "", 3, first, one},
		{"git branch -d -f topic", "", 3, first, one},
		{"git branch --delete topic --force", "", 3, first, one},
		{"git -C ../site branch -D topic", "", 3, first, gitWithPlace(" -C ../site", one...)},
		{"git branch -D topic fix/a", "", 3, first, branchRows(
			"the reflogs of the branches topic and fix/a",
			"the commits that only the branches topic and fix/a had, if git has cleaned them up",
			"git branch topic <last-commit>", "git branch fix/a <last-commit>",
		)},
		{`git branch -D "fix/$NAME"`, "", 3, first, branchRows(
			"the reflogs of the deleted branches",
			"the commits that only the deleted branches had, if git has cleaned them up", "git branch <branch> <last-commit>",
		)},
	} {
		test.check(t)
	}
}

const (
	seenBefore = "shows only what this folder last saw there. That can be older than what was overwritten"
	mayShowIt  = "may show it"
)

// pushRows are those of a forced push to a remote. The two ways to force it differ
// in what the reflog shows and in the note about a fetch.
func pushRows(ranGiven bool, remote, reflog, aboutFetch string) []string {
	rows := []string{"lost: the commits that it replaced, if no clone has them"}
	if !ranGiven {
		rows = append(rows, "before: is the commit that this shows for each branch that will be overwritten also in this folder? | git ls-remote "+remote)
	}
	rows = append(
		rows,
		"after: is the old commit still in this folder? | git show --no-patch <old-commit>",
		"undo: | git push "+remote+" <old-commit>:refs/heads/rescue",
		`note: the push printed the old commit before the "...". With --quiet it does not, and the reflog of the remote's branch, such as "origin/main", `+reflog,
		`note: the undo makes the branch "rescue" and leaves the one that was overwritten as it is. Take another name for each further branch, and when "rescue" exists already`,
		`note: an annotated tag is no commit, so the remote refuses it as a branch. If you overwrote one, end the undo with "refs/tags/rescue" instead`,
		"note: when this folder does not have them, somebody else who fetched them can do the same",
		"note: on GitHub, the activity of the repository may still show the old commit, also when no clone has it",
		"note: the remote can refuse the undo when this folder is a shallow clone, which has only the newest commits, or a partial one, which can lack files and folders. Use a full clone that already had the old commits then",
		"note: settings can decide which branches it overwrites, also when you name one, so read what it printed for each",
		"note: without a branch in the command, a remote that is set up as a mirror also loses every branch and tag that this folder does not have. The push prints no commit for them, and the undo then needs the address of the remote instead of its name",
	)
	if !ranGiven {
		rows = append(rows, "note: a remote can have other addresses for pushing. The check before the run and a fetch do not look at them")
	}
	if aboutFetch != "" {
		rows = append(rows, "note: "+aboutFetch)
	}
	return append(rows, triedToday)
}

func TestExpectedAnswersForGitPush(t *testing.T) {
	const (
		first      = "IF some clone still has the commits it replaced"
		fetchFirst = "before the run, fetch each branch that will be overwritten, so that this folder has its commits"
		lease      = "--force-with-lease protects the work of others only as long as nothing has fetched since you last looked. After a fetch, look at what came in before you push"
	)
	forced := pushRows(false, "origin", seenBefore, fetchFirst)
	for _, test := range []expected{
		{"git push --force origin main", "", 3, first, forced},
		{"git push origin main -f", "", 3, first, forced},
		{"git push -f origin", "", 3, first, forced},
		{"git push -fuq origin HEAD", "", 3, first, forced},
		{"git push -f", "", 3, first, pushRows(false, "<remote>", seenBefore, fetchFirst)},
		{"git push --force origin main", "2h", 3, first, pushRows(true, "origin", seenBefore, "")},
		{"git push --force origin main", "400d", 3, first, pushRows(true, "origin", seenBefore, "")},
		{"git -C ../site push -f origin main", "", 3, first, gitWithPlace(" -C ../site", forced...)},
		{`git push -f origin "fix/$NAME"`, "", 3, first, forced},
		{"git push -f https://user:s3cret@host/r.git main", "", 3, first, pushRows(false, "<remote>", seenBefore, fetchFirst)},
		{"git push -f git@github.com:octo/demo.git main", "", 3, first, pushRows(false, "git@github.com:octo/demo.git", seenBefore, fetchFirst)},

		{"git push --force-with-lease origin main", "", 3, first, pushRows(false, "origin", mayShowIt, lease)},
		{"git push --force-with-lease --force-if-includes", "2h", 3, first, pushRows(true, "<remote>", mayShowIt, lease)},
		// With both, --force counts, so the fetch before it helps.
		{"git push --force-with-lease --force origin main", "", 3, first, forced},
	} {
		test.check(t)
	}
}

func TestAPushThatIsNotCovered(t *testing.T) {
	const unknown = `the option %s is not in the rule for "git push"`
	for command, reason := range map[string]string{
		"git push":                                       `the rule does not cover "git push"`,
		"git push origin":                                `the rule does not cover "git push"`,
		"git push origin main":                           `the rule does not cover "main"`,
		"git push -u origin main":                        `the rule does not cover "main"`,
		"git push --force-if-includes origin main":       `the rule does not cover "main"`,
		"git push -f origin :main":                       `the rule does not cover ":main"`,
		"git push origin :main":                          `the rule does not cover ":main"`,
		"git push origin +main":                          `the rule does not cover "+main"`,
		"git push -f origin +main":                       `the rule does not cover "+main"`,
		"git push -f origin main:other":                  `the rule does not cover "main:other"`,
		"git push -f origin HEAD~3":                      `the rule does not cover "HEAD~3"`,
		"git push -f origin HEAD^":                       `the rule does not cover "HEAD^"`,
		"git push -f origin 'refs/heads/*'":              `the rule does not cover "refs/heads/*"`,
		"git push -f origin refs/tags/v1":                `the rule does not cover "refs/tags/v1"`,
		"git push --force-with-lease origin tags/v1":     `the rule does not cover "tags/v1"`,
		"git push --force origin main topic":             `"topic" is not expected after "git push --force origin main"`,
		"git push -f origin -- main":                     `"--" is not expected after "git push -f origin"`,
		"git push --force --force origin main":           "--force is given twice",
		"git push -f --force-with-lease=main:abc origin": strings.Replace(unknown, "%s", "--force-with-lease=main:abc", 1),
		"git push --force-with-lease=main origin main":   strings.Replace(unknown, "%s", "--force-with-lease=main", 1),
		"git push -fn origin main":                       strings.Replace(unknown, "%s", "-n", 1),
		"git push -f origin $BRANCH":                     "$BRANCH has no quotes and could add options",
		`git push -f "$REMOTE" main`:                     `"$REMOTE" stands alone and could be an option`,
		"sudo git push -f origin main":                   "sudo may make git act on another account",
		"git --git-dir=/x/.git push -f origin main":      "--git-dir may lead to another place",
		"git -c push.default=matching push -f origin":    `the option -c is not in any rule for "git"`,
	} {
		noAnswer(t, command, reason)
	}
	for _, option := range []string{
		"--delete", "-d", "--mirror", "--all", "--branches", "--tags", "--follow-tags", "--prune", "--dry-run", "-n",
		"--receive-pack=x", "--exec=x", "--repo=x", "--push-option=x", "-o", "--signed", "--recurse-submodules=no",
		"--no-force", "--no-force-with-lease",
	} {
		name, _, _ := strings.Cut(option, "=")
		reason := strings.Replace(unknown, "%s", name, 1)
		noAnswer(t, "git push "+option+" origin main", reason)
		noAnswer(t, "git push -f origin main "+option, reason)
	}
}

// Forcing the branch back would take away what others pushed since.
func TestTheUndoOfAPushForcesNothing(t *testing.T) {
	asked := 0
	for _, pushed := range []string{
		"git push FORCE", "git push FORCE origin", "git push FORCE origin main", "git -C ../site push FORCE https://host/r.git main -u",
	} {
		for _, force := range []string{"-f", "--force", "--force-with-lease", "--force --force-with-lease"} {
			r := call(strings.Replace(pushed, "FORCE", force, 1), "--json").run(t)
			for _, row := range rowsOf(t, r.stdout) {
				_, command, isStep := strings.Cut(row, "undo: | ")
				if !isStep {
					continue
				}
				asked++
				if words := strings.Fields(command); strings.ContainsAny(command, "+") ||
					slices.ContainsFunc(words, func(word string) bool { return word == "-f" || strings.HasPrefix(word, "--force") }) {
					t.Errorf("%s: the undo forces something: %s", pushed, command)
				}
				if !strings.HasSuffix(command, " <old-commit>:refs/heads/rescue") {
					t.Errorf("%s: the undo does not make a new branch: %s", pushed, command)
				}
			}
		}
	}
	if asked != 16 {
		t.Errorf("got %d steps, want 16", asked)
	}
}

func TestExpectedAnswersForGitStashAndGitClean(t *testing.T) {
	const (
		unreachable = "note: this lists what git has not cleaned up yet. An entry is a commit there, and git can apply such a commit like an entry: | git fsck --unreachable"
		pages       = "page: https://git-scm.com/docs/git-clean"
		chapter     = "page: https://git-scm.com/book/en/v2/Git-Tools-Stashing-and-Cleaning"
	)
	drop := []string{"lost: the stash entry", unreachable, "note: the command prints the commit of the entry, unless it has --quiet"}
	clear := []string{"lost: every stash entry of the repository", unreachable}
	clean := []string{"lost: every file it deleted that git did not track", pages, chapter}
	for _, test := range []expected{
		{"git stash drop", "", 4, onlyChance, drop},
		{"git stash drop stash@{2} -q", "2h", 4, onlyChance, drop},
		{"git -C ../site stash drop 1", "", 4, onlyChance, gitWithPlace(" -C ../site", drop...)},
		{"git stash clear", "", 4, onlyChance, clear},
		{"git stash clear --", "", 4, onlyChance, clear},
		{"git clean -fdx", "", 4, notMentioned, clean},
		{"git clean -f -d -e '*.log' build", "2h", 4, notMentioned, clean},
		{"git clean -i", "", 4, notMentioned, clean},
	} {
		test.check(t)
	}
}

// deletedRows are those of gh repo delete until its time is over.
func deletedRows(ranGiven bool, name string) []string {
	rows := []string{
		"lost: team permissions",
		"lost: the repository, if it was in a fork network that still has repositories",
	}
	if !ranGiven {
		rows = append(rows, "before: is it false? | gh repo view "+name+"--json isFork", "before: is it 0? | gh repo view "+name+"--json forkCount")
	}
	return append(
		rows,
		"after: nothing can show this any more",
		`undo: on GitHub, open the settings of the account or organization that owned it, then "Deleted repositories", and click "Restore"`,
		"note: this is about github.com. A server of your own can have other rules",
		"note: it can take up to an hour until it can be restored",
		"note: in an organization, only an owner can restore it",
		"note: in a fork network that still has repositories, only GitHub Support may still restore it, and only on a paid plan",
		"note: deleting a private repository that is not itself a fork also deletes its forks",
		"tried: not-on-a-real-account",
	)
}

func TestExpectedAnswersForGhRepoDelete(t *testing.T) {
	const first, demo = "IF it was not part of a fork network that still has repositories, until ", "octo/demo "
	over := []string{
		"lost: team permissions", "lost: the repository",
		"note: this is about github.com. A server of your own can have other rules",
		"note: deleting a private repository that is not itself a fork also deletes its forks",
	}
	for _, test := range []expected{
		{"gh repo delete octo/demo --yes", "", 3, first + "90 days after you run it", deletedRows(false, demo)},
		{"gh repo delete", "", 3, first + "90 days after you run it", deletedRows(false, "")},
		{"gh repo delete https://github.com/octo/demo", "", 3, first + "90 days after you run it", deletedRows(false, "https://github.com/octo/demo ")},
		{"gh repo delete github.com/octo/demo --accept-cascading-deletion-of-private-forks", "", 3, first + "90 days after you run it", deletedRows(false, "github.com/octo/demo ")},
		{"gh repo delete demo", "2h", 3, first + "2027-03-26 03:10 +09:00 (89 days 22 hours left)", deletedRows(true, "demo ")},
		// One second before the end, at the end and one second after it.
		{"gh repo delete octo/demo", "2026-09-27T05:10:01", 3, first + "2026-12-26 05:10 +09:00 (less than 1 minute left)", deletedRows(true, demo)},
		{"gh repo delete octo/demo", "2026-09-27T05:10:00", 4, "NO the time to undo it ended 2026-12-26 05:10 +09:00 (just now)", over},
		{"gh repo delete octo/demo", "2026-09-27T05:09:59", 4, "NO the time to undo it ended 2026-12-26 05:09 +09:00 (just now)", over},
	} {
		test.check(t)
	}
}

func TestExpectedAnswersForNpmAndDockerCompose(t *testing.T) {
	unpublished := []string{
		"lost: the published package, and the same version can never be published again",
		"note: after all versions are gone, 24 hours have to pass before a new one",
	}
	down := func(more ...string) []string {
		rows := append([]string{"lost: everything in the volumes of this project", "lost: the containers it removed"}, more...)
		return append(rows, afterDown...)
	}
	for _, test := range []expected{
		{"npm unpublish octo-demo@1.0.0", "", 4, isDocumented, unpublished},
		{"npm unpublish @octo/demo --force", "2h", 4, isDocumented, unpublished},
		{"npm unpublish", "", 4, isDocumented, unpublished},
		{"docker compose down -v", "", 4, notMentioned, down()},
		{"docker compose down -v --rmi all", "", 4, notMentioned, down("lost: the images that its services used")},
		{"docker compose down --rmi=local --volumes", "", 4, notMentioned, down("lost: the images that its services used, apart from those with a custom tag")},
		{"sudo docker compose down web --volumes --rmi local -t 5 --remove-orphans", "2h", 4, notMentioned, down("lost: the images that its services used, apart from those with a custom tag")},
	} {
		test.check(t)
	}
}

// afterDown are the rows of docker compose down after the losses.
var afterDown = []string{
	`note: volumes that are "external" are never removed`,
	"page: https://docs.docker.com/reference/cli/docker/compose/down/",
	"page: https://docs.docker.com/engine/storage/volumes/",
	"page: https://docs.docker.com/reference/compose-file/volumes/",
	"page: https://docs.docker.com/reference/cli/docker/volume/rm/",
}

func TestExpectedAnswersForRm(t *testing.T) {
	for _, command := range []string{
		"rm -rf build", "rm -r -f build", "rm -fr -- -x", "sudo rm -rf build", "rm build -rf",
		`rm -rf "$DIR"`, "rm -rf $DIR", "rm -rf *.log", `rm -rf "$HOME"/*`,
	} {
		expected{command, "", 4, onlyChance, []string{"lost: everything that was deleted, unless a recovery happens to work"}}.check(t)
	}
}

func TestLocalCommandsWithoutAnAnswer(t *testing.T) {
	for command, first := range map[string]string{
		"git reset HEAD~3":                            `the rule does not cover "HEAD~3"`,
		"git reset --soft HEAD~3":                     `the option --soft is not in the rule for "git reset"`,
		"git reset --hard --recurse-submodules":       `the option --recurse-submodules is not in the rule for "git reset"`,
		"git reset --hard -- HEAD~1":                  `"--" is not expected after "git reset --hard"`,
		"git reset --hard $REF":                       "$REF has no quotes and could add options",
		"git reset --hard HEAD~3 -q -q":               "-q is given twice",
		"git --git-dir=/x/.git reset --hard":          "--git-dir may lead to another place",
		"git --work-tree=/x reset --hard":             "--work-tree may lead to another place",
		"git -c core.logAllRefUpdates=0 reset --hard": `the option -c is not in any rule for "git"`,
		"git branch topic":                            `the rule does not cover "topic"`,
		"git branch -d topic":                         `the rule does not cover "topic"`,
		"git branch --force topic main":               `the rule does not cover "topic"`,
		"git branch -D -r origin/topic":               `the option -r is not in the rule for "git branch"`,
		"git branch -D":                               "the command names no branch",
		"git stash drop 1 2":                          `"2" is not expected after "git stash drop 1"`,
		"git stash clear -q":                          `the option -q is not in the rule for "git stash clear"`,
		"git clean -nfd":                              `the rule does not cover "git clean"`,
		"git clean --dry-run build":                   `the rule does not cover "build"`,
		"git clean -f -f":                             "-f is given twice",
		"git clean -f $DIR":                           "$DIR has no quotes and could add options",
		"gh repo delete ghe.example.com/octo/demo":    `"ghe.example.com/octo/demo" is not the kind of name this command needs`,
		"sudo gh repo delete octo/demo":               "sudo may make gh act on another account",
		"npm unpublish octo-demo --dry-run":           `the rule does not cover "octo-demo"`,
		"npm unpublish octo-demo $FLAGS":              "$FLAGS has no quotes and could add options",
		"npm unpublish --registry https://x a":        `the option --registry is not in the rule for "npm unpublish"`,
		"npm --workspace a unpublish":                 `the option --workspace is not in any rule for "npm"`,
		"docker compose down":                         `the rule does not cover "docker compose down"`,
		"docker compose down -v --dry-run":            `the option --dry-run is not in the rule for "docker compose down"`,
		"docker compose -f other.yml down -v":         `no rule for "docker compose"`,
		"docker compose down -v --rmi none":           `"none" is not a value that --rmi accepts`,
		"rm":                                          "the command names no path",
		"rm -W build":                                 `the option -W is not in the rule for "rm"`,
		"rm -P build":                                 `the option -P is not in the rule for "rm"`,
		"rm -r -R build":                              "-R is given twice",
	} {
		noAnswer(t, command, first)
	}
}
