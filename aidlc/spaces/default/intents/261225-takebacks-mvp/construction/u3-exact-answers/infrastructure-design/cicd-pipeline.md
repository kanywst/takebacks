# Pipeline: `u3-exact-answers`

The workflow for pull requests gets more tests and no new job. Built on `security-design.md`, `reliability-design.md`, `performance-design.md`, `scalability-design.md`, `observability-design.md`, `logical-components.md` and C1 in `contract-summary.md`, and on `cicd-pipeline.md` of `u1-first-answers`. Everything there stays: when it runs, the rights, the fixed versions and the last job that the merge waits for.

## What Changes in `checks.yml`

| Job | New | Time |
| --- | --- | --- |
| `tests` | The tests of this unit on both systems, with the ones that go through all rules | Below a minute more |
| `touches-nothing` | Nothing in the file. The marked test watches two more runs, one with `--json` and one with three things | Seconds |
| `random-input` | One line: `./internal/cli FuzzNamesAndValues`. `FuzzCommandText` asks both forms | 15 seconds more, 120 in all with those of U2 |
| `timing` | Three names: `TestSpeedOfManyThings`, `TestSpeedOfLongRows` and `TestTimeGrowsWithThings` | At most about four minutes more. The job took less than two until now |
| `linters`, `build`, `all-checks` | Nothing | None |

All jobs stay below their limit of ten minutes. If `timing` comes close to it, its tests are divided into two jobs. The limit of a job is not a target of this unit, so it may change.

## What Guards the New Names

Nothing has to be added. The ordinary test of U1 compares the names in the workflow with the marked tests and the random input tests in the code, in both directions. A new test that is not named fails it, and so does a name without a test. The jobs then look for a sign that each test really ran.

## What the Test of the Code Looks At

| Part | Change |
| --- | --- |
| Allowed packages | `encoding/json` in `internal/present` |
| Who may use whom | `internal/demo` may use `internal/rules`. `internal/present/presenttest` may use `internal/engine` and `internal/safe`. No package of the program may use either of the two |
| Samples that have to be found | A program that imports `internal/demo`, and one that uses `encoding/json` outside `internal/present` |

## Stages and Gates

| Stage | Gate |
| --- | --- |
| On the developer's computer | All ordinary tests, the linters, the random input tests for 15 seconds each, the timing tests in a Linux container, and the hand check of the schema (T11) |
| Push of a branch and pull request | The maintainer's go. Then `all-checks` |
| Merge | The maintainer's go. The run on `main` is looked at afterwards |
| Quotes | The rule for KMS keys gets one new quote. The quote check looks it up, once by hand on the branch's code before the merge, and then every Monday |
| Release | None in this unit. U5 brings it |

The quote check on the developer's computer asks the real pages. It is the only step that uses the network, and it is no test.

## Rollback and Secrets

| Point | Answer |
| --- | --- |
| Undoing the change | A pull request that reverts it. Nothing was published, so nobody has the JSON yet |
| Undoing it after a release | C2 is then a promise. A changed field needs a new `format` |
| Secrets | None |

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| A job for the independent schema checker | T11 in `tech-stack-decisions.md`: the file hardly changes, and the job would need one more tool at a fixed version |
| Timing on macOS | Its runners vary more, and there are too few of them |
| Making the macOS job optional while runners are missing | A merge could then break macOS without anybody seeing it |
