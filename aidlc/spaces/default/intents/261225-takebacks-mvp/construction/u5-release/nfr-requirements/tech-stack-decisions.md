# Tech Stack Decisions: `u5-release`

Built on `requirements.md`, on C6 and C7 in `contract-summary.md`, on the team's practices for releases, and on `security-requirements.md` of this unit. T1 to T19 of the earlier units also hold here. No question was left for the maintainer.

## Decisions

| # | Topic | Decision | Reason | Not chosen |
| --- | --- | --- | --- | --- |
| T20 | Building the release | `go build`, `tar` and `sha256sum` in the workflow file | Four builds and one list of checksums are a few lines. Nothing foreign takes part in what people install | GoReleaser: it does all of this and much more, but it is another program to trust, to pin and to keep up |
| T21 | Two workflows | `release.yml` makes the draft, `publish.yml` publishes it. Both start by hand | Starting the second one is the maintainer's go. It works without any setting on GitHub | One workflow that waits for an approval in a protected environment: the protection is a setting that a file in the repository cannot show or test |
| T22 | What starts a release | A start by hand with the version as input | See "Why the Tag Comes Last" in `security-requirements.md` | A pushed tag |
| T23 | Version in the program | A tag that exists only on the build machine. Go writes it into the program by itself | The program shows the same version as with `go install`, without extra code. Tried on 2026-12-28 with Go 1.27.5: `takebacks 0.1.0`, and `takebacks devel` as soon as a file in the folder is changed | `-ldflags -X`: a second source for the same fact |
| T24 | What people download | One `.tar.gz` for each system, with `takebacks`, `LICENSE` and Go's own license text | The Apache license asks that everyone who gets the program also gets the license, and Go's license asks for its text next to a built program. An archive also keeps the right to run the file. The program needs neither text to run | The bare program: the texts would be missing, and people would have to run `chmod` first |
| T25 | Names | `takebacks_0.1.0_darwin_arm64.tar.gz` and so on, and `checksums.txt` with SHA-256 | Usual for Go programs. `sha256sum --check` and `shasum --algorithm 256 --check` read the list | One file with a checksum for each archive |
| T26 | Systems for the trial | `ubuntu-26.04`, `ubuntu-26.04-arm`, `macos-26-intel` and `macos-26` | GitHub offers all four for public repositories without cost, so nothing has to be emulated | An emulator for the other processor |
| T27 | Reports | One issue form in `.github/ISSUE_TEMPLATE` with three fields | The three things of AC5.3.2 cannot be overlooked, and nothing else is asked | A text template: people delete the questions |
| T28 | Release notes | Written by hand in a file of the repository, one for each version, and shown in the pull request before the release | They have to name a change that can break a script (FR6.5). The maintainer sees the text before it is public | Notes that GitHub makes from the titles of pull requests: they do not say what changes for the person |
| T29 | Tests of the workflows | The Go test in `internal/checks` that already reads the other workflow files. It also takes the longer shell steps out of the files and runs them | Same way as for `checks.yml` and `quote-check.yml` | Trying them only on GitHub: a mistake would show in the middle of a release |

The shell steps stand in the workflow files and not in scripts of their own, because a job with `contents: write` does not check out the repository (NFR10.13).

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR7.6 | The README can be read by everyone | The five answers and the exit codes are explained in words. No meaning is only in a picture, a symbol or a colour. There is no picture | A look at it in review, and `markdownlint-cli2` |
| NFR9.18 | A broken workflow is found before a release | Each requirement in `security-requirements.md` that names the test of the workflow files has at least one broken sample that the test reports. A workflow file that the test does not know fails | The tests of `internal/checks`, on Linux and macOS |
| NFR9.19 | The steps are written down | `docs/releasing.md` holds everything the maintainer does by hand, in order: bringing the dates of the quotes up to date (FR8.6), the notes, the draft, publishing, and replacing a bad release | Followed word for word at the first release |

## Versions

The checks and the release use the Go version in `go.mod`, 1.27.5 today. The hashes of the actions that store and fetch files are looked up when the workflow is written, as for the others.

## When to Look Again

- When Windows or a Homebrew tap is added, a release tool may be worth its price.
- When GitHub ends one of the four systems, the trial moves to the next version of it.
