# Infrastructure Design Questions: `u1-first-answers`

takebacks has no server, no database, no secret and no environments. The only infrastructure of this unit is the workflow on GitHub that checks each pull request, and the settings that block a merge. Releases come with U5.

## Q1. [Process] Direct pushes to `main` when a check is required

A required check on `main` also stops direct pushes, because a commit has to pass the check first. The AI-DLC record is pushed directly to `main` today.

- A. Repository admins may bypass the required check, and the maintainer is the only one. Code still goes through pull requests. The price: the maintainer could also merge a pull request whose checks failed, but has to say so on purpose. A second rule without any exception forbids force pushes to `main` and deleting it
- B. No exception. The record goes through pull requests too, and each one waits for all checks
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Repository admins may bypass the required check (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q2. [Cost] When only the record changes

- A. A direct push that changes only files under `aidlc/` starts no checks. Pull requests always run all of them, because GitHub would block a pull request for ever if its required check never starts
- B. Every push runs everything, also for the record
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. No checks for a direct push of the record (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Q3. [Maintenance] How fixed versions are raised

- A. By hand: before each release, and when `govulncheck` or a runner image forces it. No robot opens pull requests
- B. Dependabot opens a pull request each month for GitHub Actions. Go, Node and the linters are still raised by hand
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. By hand (**Mode:** chat; the proposal shown was accepted with "全部やれ。")

## Consolidated Summary Confirmation

- Repository admins may bypass the required check, so the record can still be pushed directly to `main`. Force pushes to `main` and deleting it are forbidden for everyone (Q1)
- A direct push with only record files starts no checks. Pull requests always run all of them (Q2)
- Versions are raised by hand (Q3)
- One workflow with seven jobs: tests on Linux and macOS, linters, watching with `strace`, random input, timing, building the four targets, and the last job that collects the results
- Runners are `ubuntu-26.04` and `macos-26`. Every other tool has an exact version, `strace` included
- Read-only rights, no secrets, no stored results between runs, and a time limit for each job
- GitHub tells the maintainer when a check fails. There is no other monitoring
- The settings on GitHub are switched on only after the maintainer's go, and after the workflow has passed once

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
