# Team-Level Rules

> This team's affirmed practices and corrections. Loaded after `org.md` as
> strict-additive guidance.
> Populated by the practices-discovery affirmation gate. Edit at the gate,
> not directly.

## Way of Working

- **Integration branch**: main
- **Changes reach main**: by pull request
- Branches are short-lived and start from `main`. There is no long-lived `develop` or release branch.
- One pull request holds one logical change and is squash-merged into one commit on `main`.
- A pull request merges when its checks pass and the maintainer gives the go. It needs no second reviewer, because there is one maintainer.
- The AI-DLC `audit/` folder stays out of git, because its file name holds the computer's name. The rest of the AI-DLC record is committed.

## Walking Skeleton

- We build a thin end-to-end slice first (backlog item B-1): a command goes in and an answer comes out, for all five kinds of answer.
- The rules in the slice are real and fully checked, not made up.
- The slice is done when the built binary gives the right answer and exit code for one real command of each kind, and the maintainer has approved it. The other rules come after that.

## Testing Posture

- **Methodology**: tdd
- **Ordering**: For each rule or behaviour, write a failing test first, with the expected answer taken from the quoted documentation or the requirement, then write the code or rule that makes it pass.
- **Methodology evidence**: The maintainer chose tests before code. An expected answer that comes from the source cannot simply repeat what the code does.
- Coverage is at least 80% of statements, which is what Go measures.
- An unknown option or variable never improves an answer. Every rule is tested for this.
- Exit code 0 is given only for `YES` and `UNTIL`. Tests check that every other answer, wrong usage, unreadable input and an internal failure give another code.
- Every rule has a test for each answer it can give. Time limits are tested just before, at and just after the end, with a fixed clock.
- A rule with no source link, exact quote or check date fails the tests.
- The normal tests need no network, credentials or cloud, and check that the tool never runs the command it is given. The quote check, which fetches the documentation pages, is separate and scheduled.
- An undo is tried only in a temporary folder or a throwaway resource, never on real data. A test with a stand-in does not count as "tried".

## Guard Policy

<!-- Affirmed by the team. Mode: strict, relaxed, or off. Strict here holds for every intent, whatever one person asks in chat; relaxed or off here applies to every intent whose policy came from its scope, unless project.md or the person sets another; changing this line changes it. A section under the retired Change Control heading, written by an earlier release, is still read. -->

## Deployment

- There is no server, so there is no staging or production. Merging to `main` publishes nothing, and "deploying" means publishing a release.
- We release when there is something worth shipping, by version tag from `v0.1.0`, each time with the maintainer's go. Versions follow semantic versioning.
- Before a release, the quote check must pass for every quote. A page that could not be read counts as not checked, so it blocks the release.
- GitHub Actions builds the release from a commit on `main` whose checks have passed, as a draft with checksums. Before the draft is published, the built binary must give the right answer and exit code for one known command of each kind. After that, installing from GitHub Releases and with `go install` is tried once each.
- The first binaries are for Linux and macOS, on amd64 and arm64. Windows comes later.
- A bad release is replaced by a new version, not deleted. It is marked on GitHub and retracted in `go.mod`, and its tag is never moved or used again.
- A rule that promises too much is fixed and released before any other work.
- When the scheduled quote check fails, the run turns red and nothing else happens.

## Code Style

- `gofmt`, `go vet`, `golangci-lint` and `govulncheck` must pass before a merge.
- The standard library comes first. Another dependency needs a reason in the pull request and a licence that fits Apache-2.0.
- Names follow normal Go style. Code, comments and output are in English.
- Errors are returned with context and never ignored. An internal failure is never shown as an answer about the command.
- GitHub Actions are pinned to a full commit hash, and each workflow gets only the permissions it needs.
- Markdown is checked with `markdownlint-cli2` before a merge, with settings kept in the repository. Only the files AI-DLC generates are left out.
## Forbidden

<!-- Team-specific forbidden patterns -->

## Mandated

<!-- Team-specific mandates -->

## Corrections

<!-- Self-learning loop appends here. -->
