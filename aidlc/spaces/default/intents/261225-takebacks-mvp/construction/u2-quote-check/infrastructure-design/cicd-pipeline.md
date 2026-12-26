# Pipeline: `u2-quote-check`

One new workflow looks up the quotes. The workflow for pull requests gets more tests and no new job. Built on `security-design.md`, `reliability-design.md`, `performance-design.md`, `scalability-design.md`, `observability-design.md` and `logical-components.md`, and on C6 in `contract-summary.md`.

## The Workflow of the Quote Check

```yaml
name: quote-check

on:
  schedule:
    - cron: "17 4 * * 1"
  workflow_dispatch:
    inputs:
      ref:
        description: Commit, tag or branch to check. Empty for the commit of the run
        type: string
        required: false
  workflow_call:
    inputs:
      ref:
        description: Commit, tag or branch to check. Empty for the commit of the run
        type: string
        required: false

permissions:
  contents: read

defaults:
  run:
    shell: bash

jobs:
  quotes:
    runs-on: ubuntu-26.04
    timeout-minutes: 30
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          ref: ${{ inputs.ref }}
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache: false
      - name: The commit that is checked
        run: git rev-parse HEAD
      - name: Build the check
        run: go build -o quotecheck ./cmd/quotecheck
      - name: Look up every quote
        run: ./quotecheck
```

| Start | What is checked | Why |
| --- | --- | --- |
| Monday, 04:17 UTC | The newest commit on `main` | Quotes change without any commit of ours. Not at a full hour, when GitHub is busy |
| By hand | What is named, or the newest commit of the chosen branch | After a site was down, or for a draft that is older than a day (C6) |
| Called by the release (U5) | The commit of the release, because no `ref` is given | The first gate of a release |

- `inputs` is empty in a scheduled run. The checkout action takes an empty `ref` as none and checks out the commit of the run.
- When a workflow calls this one, the commit of the run is that of the caller. The first real call comes with U5. GitHub's documentation says so, and the logged hash shows it.
- Runs do not wait for each other and do not stop each other.
- The workflow does not run for pull requests. A site that is down must not block a merge that has nothing to do with it. A new rule gets its quotes checked by hand, or on Monday, and in any case before a release.

## What Changes in the Workflow for Pull Requests

| Job of `checks.yml` | New | Time |
| --- | --- | --- |
| `tests` | The tests of this unit, on both systems, and its code in the coverage | Seconds. The clock of the long waits is a made-up one |
| `random-input` | Three tests in `./internal/quotecheck/text` | 45 seconds more, 105 in all |
| `timing` | Two marked tests: the five page shapes, and the memory of a run | About a minute |
| `build` | `./cmd/quotecheck` for `linux/amd64`, the only system it runs on in GitHub, and `darwin/arm64`, for runs on a Mac | Seconds |
| `touches-nothing` | Nothing. It watches `takebacks` only | None |
| `linters`, `all-checks` | Nothing | None |

All jobs stay below their limit of 10 minutes.

## What the Test of the Workflows Looks At

| Part | Rule |
| --- | --- |
| The folder | It has `checks.yml` and `quote-check.yml` and no other file. U5 adds its own |
| `quote-check.yml` | Equal, line by line, to the text above, without the comments. The hashes and versions of the actions may change, and have to be the same as in `checks.yml` |
| `checks.yml` | As before, with the new names |

## Before the Merge

A schedule and a start by hand work only when the file is on `main` (GitHub's documentation, read on 2026-12-27). A failure there would show only after the merge. So the workflow is tried first, with the maintainer's go, on a branch that is thrown away afterwards:

1. The branch has the finished code and one more workflow, `trial.yml`, which starts with a push to this branch.
2. Its first job calls `quote-check.yml`. This shows whether the sites of the five rules answer GitHub, and that a call checks the commit of the caller.
3. Its second job asks once for one page of each other site in `docs/sources.md` and prints the status and the size. `bolt-plan.md` asks for this before Bolt 4.
4. The branch is deleted. It is never merged, and no pull request is opened for it.

When a site does not answer GitHub, `external-dependency-map.md` has the way out. After the merge, one run by hand on `main` shows that this start works too.

## Security

| Point | Choice |
| --- | --- |
| Rights | `contents: read`, once at the top. The caller cannot give it more than that |
| Secrets | None. A caller does not hand any over |
| The token of the checkout | Not kept |
| The named commit | Goes to the checkout action and into no command |
| Code of a named commit | It runs with the rights above. Only people with write access can start the workflow by hand |
| Stored results | None |

## Release, Rollback and Promotion

| Point | Answer |
| --- | --- |
| Deployment strategy | None. The quote check is never released |
| Undoing a change | A pull request that reverts it |
| Stopping the schedule | The maintainer switches the workflow off on GitHub. The release still calls it |

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Checking the quotes in every pull request | It would make every merge depend on 13 sites |
| Opening an issue when a quote is gone | The team's practices say that the run turns red and nothing else happens |
| Every day | A quote rarely changes. Once a week asks less of the sites |
