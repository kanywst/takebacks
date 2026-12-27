# Security Design: `u5-release`

How `security-requirements.md` and the requirements in `tech-stack-decisions.md` are met. Built also on C6 and C7 in `contract-summary.md`. This unit is packaging, so it has no `functional-spec.md`, `performance-requirements.md`, `scalability-requirements.md`, `reliability-requirements.md` or `observability-requirements.md`, and this is its only design file. The full text of the workflows comes in the pipeline design.

The second review of the requirements left two findings. They are settled here, under "The Same Bytes Every Time" and "When a Run Stops Halfway". Where the requirements say something else, this file holds.

## Who May Do What

```mermaid
flowchart LR
  subgraph release["release.yml, started by hand on main"]
    V[version] --> C[checks]
    V --> Q[quotes]
    V --> B[build]
    B --> T[trial on 4 systems]
    C --> D[draft]
    Q --> D
    T --> D
  end
  D -. the maintainer reads the draft and starts .-> F
  subgraph publish["publish.yml, started by hand on main"]
    F[find] --> Q2[quotes]
    F --> R[rebuild]
    Q2 --> P[publish]
    R --> P
    P --> A[after]
    A --> I[installs on 2 systems]
  end
```

In words: `release.yml` looks at the version, then runs the checks, the quote check and the build side by side, tries the files on four systems, and makes the draft only when all of this has succeeded. The maintainer reads the draft and starts `publish.yml`. It finds the draft, runs the quote check and a second build for its commit, publishes, looks at what GitHub made of it, and tries both ways to install.

| Job | Rights | Checks out the repository | Runs our code | Reads from outside GitHub |
| --- | --- | --- | --- | --- |
| `version`, `find` | `contents: write`, because GitHub shows drafts only to those who may write | No | No | No |
| `checks` | `contents: read` | Yes | Yes | Tools of the checks |
| `quotes` | `contents: read` | Yes | Yes | The documentation pages |
| `build`, `rebuild` | `contents: read` | Yes | Compiles it | Go |
| `trial` | `contents: read` | Yes, for the script | Yes | Nothing |
| `draft`, `publish` | `contents: write` | No | No | No |
| `after` | `contents: read` | No | No | No |
| `installs` | `contents: read` | Yes, for the script | Yes | Go's module proxy |

- The four jobs with `contents: write` hold only `gh`, the action that fetches files between jobs, and shell steps that stand in the workflow file.
- What a job without the right to write hands to one with it is a file or a value. The value is a commit hash or a time, and it is looked at before it is used. A file is only compared, listed or uploaded, never started.
- `GITHUB_TOKEN` is the only key. Each job gets its own, and GitHub ends it with the job.

## The Commit Goes Through Unchanged (NFR10.9, NFR10.10, NFR10.17)

| Place | Which commit | How it is known |
| --- | --- | --- |
| All jobs of `release.yml` | The commit of the run, `github.sha` | A called workflow has the `github` values of its caller, and `actions/checkout` without `ref` takes that commit |
| The program | The same | Go writes `vcs.revision` into it. The build stops when it is another hash, or when `vcs.modified` is not `false` |
| The draft | The same | `gh release create --draft --target <full hash>` |
| `find` | The target of the draft | It has to be 40 letters and digits of a hash. GitHub's comparison with `main` has to say `ahead` or `identical`, seen from that commit |
| `quotes`, `rebuild` | The output of `find` | Given as `ref` |
| `publish` | The same | It reads, compares and publishes the draft by its number from `find`, never by its name. Directly before publishing, the draft is read again. Its version and its target have to be the same, and no tag of that name may exist |
| `after` | The same | The tag is read back. It has to be a plain tag that points to it |

The jobs `checks` and `quotes` in `release.yml` are calls of the files `checks.yml` and `quote-check.yml` with `./`. So they come from the same commit too. `checks.yml` gets the trigger `workflow_call` without inputs. The name of its group for parallel runs is changed from the number of the run to `github.run_id`, because the number of a caller could be the number of another run.

## What GitHub Made of It (NFR10.12, NFR10.17)

`after` has two questions for GitHub, and it is red when one answer is another or does not come:

1. The tag of the version has the type `commit` and the hash from `find`.
2. The release that GitHub shows for the tag has the number from `find`, `draft` is `false` and `immutable` is `true`.

`installs` needs `after`, so nothing is installed from a release that fails here.

## The Age of the Quote Check (NFR10.9)

`find` writes down the time in seconds before anything else happens. `publish` takes the difference to its own time directly before it publishes. More than 86,400 seconds stops it. The time is older than the quote check, so the check is never older than the limit.

When failed jobs of the same run are repeated later, GitHub keeps the outputs of the jobs that succeeded. So the old time still counts, and an old result cannot be used.

## The Same Bytes Every Time (NFR6.10, NFR10.11)

One script, `.github/scripts/build-release.sh`, is used by `build` and `rebuild`. It takes the version and a folder for the result.

| Source of a difference | Answer |
| --- | --- |
| Other files in the folder, or no tag | The script makes a clone of the commit in a temporary folder and sets the tag only there. The repository of the person who starts it gets no tag |
| Path of the folder | `-trimpath` |
| C code | `CGO_ENABLED=0` |
| Go version | Exactly the one in the `toolchain` line of `go.mod`, also when a newer one is installed |
| Settings of the computer that change the program | The script sets `GOFLAGS`, `GOAMD64`, `GOARM64`, `GOEXPERIMENT` and `GOWORK` itself. `GOENV=off` keeps Go from reading saved settings, which it does for an empty variable |
| Order, owner, rights and times in the archive | A fixed list of three files, owner 0, fixed rights, and the time of the commit |
| Time in the header of `gzip` | `gzip -n` |

To answer the first open finding, the first workflow builds twice in one job, in two folders and at two times that differ by at least two seconds, and compares. Archives with the time of the build in them would differ. The second build at publishing is made on another day, as a rule.

The version of `gzip` or `tar` on the runner could change between the draft and the publishing. Then `rebuild` gives other bytes and nothing is published. The maintainer deletes the draft and makes a new one.

## The Files

- Four archives, `takebacks_<version without v>_<system>_<processor>.tar.gz`. Each has `takebacks`, `LICENSE` and `LICENSE-go`, without a folder around them.
- `checksums.txt` has one line for each archive, sorted by name.
- The notes of the version, `docs/releases/<version>.md`, are handed from `build` to `draft` like the archives. `build` stops when the file is missing.
- `publish` fetches all files of the draft into an empty folder. The list of names has to be exactly these five. Each file is compared byte by byte with the one from `rebuild`, `checksums.txt` too. So the list does not have to be trusted.

## What a Trial Looks At (NFR8.6, NFR8.7)

One script, `.github/scripts/try-release.sh`, takes the program and the version. It checks the output of `--version` and then one command for each answer:

| Command | First line starts with | Exit code |
| --- | --- | --- |
| `gh repo archive octo/demo` | `YES` | 0 |
| `aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7` | `UNTIL 7 days after you run it` | 0 |
| `git reset --hard HEAD~3` | `IF` | 3 |
| `rm -rf build` | `NO` | 4 |
| `aws rds delete-db-instance --db-instance-identifier $DB` | `DON'T KNOW` | 5 |

- The expected lines are written out in full in the script, taken from the requirements and the mockups.
- In `trial` it runs on `ubuntu-26.04`, `ubuntu-26.04-arm`, `macos-26-intel` and `macos-26`. The archive is unpacked first, so the right to run the file is tested as well.
- In `installs` it runs for the download and for `go install`, on `ubuntu-26.04` and `macos-26`. Then the `--json` output of both for the five commands is compared byte by byte. It holds the dates of the quotes.
- The download goes the same way as in the README: `curl`, then the checksum, then `tar`.

`checks.yml` builds and tries the archives too, in its job `build`, with the version `v0.0.0` on Linux. So a broken script shows in a pull request and not at a release.

## The Input (NFR10.14)

- The version reaches a step as the variable `VERSION`. No `run` has `${{ }}` in it.
- The first step of `version` and `find` compares it with `^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$`. This was tried on 2026-12-28 in the bash of macOS and of Linux with every sample of the requirement.
- The same step asks for `refs/heads/main` as the branch of the run.
- `version` and `find` read the list of tags and look for one with exactly this name. So `v0.1.0-rc.1` does not stand in the way of `v0.1.0`. A question that fails stops the step and is never read as "no tag".
- `version` also reads all releases, drafts included, and stops when one has this version. So a second start never makes a second draft.
- `find` stops when there is not exactly one release with this version, or when it is not a draft. It passes on its number.
- A version with a suffix becomes a pre-release, so that it is not offered as the newest one.

## When a Run Stops Halfway

This settles the second open finding.

| Where it stops | What is true then | What the maintainer does |
| --- | --- | --- |
| Before `draft` | Nothing was made | Starts `release.yml` again after the reason is gone |
| In `draft` | There may be a draft without all files | Deletes the draft and starts again. `publish.yml` would refuse it |
| `rebuild`, or the comparison, finds other files | The draft was changed, or the tools of the runner have changed | Deletes the draft and makes a new one |
| In `publish`, before the request | The draft is still a draft | "Re-run failed jobs", or a new start |
| In `publish`, after the request | The version is public, and the job is red | "Re-run failed jobs". `publish` compares the files as always. Then it sees that the release with the number from `find` is public, publishes nothing and ends well. After that, `after` and `installs` run for the first time |
| In `after` or `installs` | The version is public | "Re-run failed jobs". If it stays red, the steps for a bad release |

The order in `publish` is: compare the files, end well when this release is public already with the same version and target, look at the draft, the tag and the age, publish. So the age does not stop a repeated job when there is nothing left to publish.

## Two Runs at Once

Both workflows are in the group `release` for parallel runs, without stopping the older run. So a second start waits until the first one has ended.

## The README and the Template (NFR5.13, NFR3.7, NFR7.6)

- The test reads the code blocks of the README. A line that starts with `$ takebacks` is run by the same code as the program, with a fixed clock and a width of 80, and the lines below have to be its whole output. Only when they end with a line `...` may the output go on.
- It asks for exactly one example of each of the five answers.
- It looks for each other part that NFR5.13 names: the four names of the archives, the `curl` and the checksum command, the `go install` command, the heading of what is not covered with text below it, the notice, the three things of a report with the link, and the sentence that a person should look before an agent runs an undo. One broken sample for each shows that a missing part is found.
- The version in the download commands is a placeholder that the person sets once at the top, so that the README does not become wrong with each release.
- The template is an issue form with three fields: the command, the expected answer and a link, of which only the last one may be empty. The text above them asks to replace names, account numbers and secrets. The address in the program stays as it is and names no command.

## Tests of the Workflows (NFR9.18)

| Test | What it looks at |
| --- | --- |
| Text of the two files | Equal, line by line, to the text in the test, without comments and versions of actions, as for `quote-check.yml`. So no step, right or condition can be added or left out without changing the test |
| Rules for every workflow | As today, with three exceptions that name the file and the job: `contents: write`, `uses: ./.github/workflows/<name>`, and no time limit for a job that calls a workflow. GitHub does not allow one there, and the jobs of the called file have their own |
| Broken samples | At least one for each requirement that names this test |
| The shell steps of `version`, `find`, `publish` and `after` | Taken out of the files and started with `bash`, with a stand-in for `gh` that answers from files. All samples of NFR10.9, NFR10.11, NFR10.14 and NFR10.17 are here, and for NFR10.12 a release that is not locked. Added are `v0.1.0-rc.1` next to `v0.1.0`, two drafts of one version, and an answer of GitHub that does not come |
| The two scripts | On Linux, in the job `build` of `checks.yml` |

The stand-in is the only `gh` on the search path of these tests, so no test can reach GitHub.

## By Hand

`docs/releasing.md` has the steps in order: the dates of the quotes, the notes in `docs/releases/<version>.md`, the draft, reading it, publishing, the look at the result, and replacing a bad release. The setting "release immutability" is switched on once before the first release, after the maintainer's go.

For a bad release, the fix and the `retract` line go into one pull request. The new version is released first. Only then does Go see the retraction. After that, the title of the bad one begins with "Do not use", and its notes say why and name the new version.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| A record of the build that GitHub signs (`attest-build-provenance`) | It needs two more rights. A locked release has a signed record already, and anyone can build the same bytes again |
| Handing the checksums from the first workflow to the second one | The second build finds a changed file without trusting anything that was stored |
| One job that publishes and looks at the result | It could not be repeated after a failure |
| Trying the draft again before publishing | Its bytes are those of the files that were tried |
