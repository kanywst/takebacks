# Performance Test Instructions

takebacks is a program for the command line, so there is no load to test. What counts is the time of one run and, for the quote check, the memory. The targets are NFR1.1 to NFR1.10, NFR4.8 and NFR4.9.

## Run

On Linux only, and with nothing else running:

```bash
TAKEBACKS_RUNNER_TESTS=1 go test -v -count=1 -p 1 -run '^(TestSpeedOfAnswers|TestSpeedOfLongText|TestTimeGrowsWithLength|TestSpeedOfManyRules|TestSpeedOfManyThings|TestSpeedOfLongRows|TestTimeGrowsWithThings|TestSpeedOfLargePages|TestMemoryOfARun)$' ./...
```

On a Mac, the same runs in a throwaway container with `golang:1.27.5`. The job `timing` in `checks.yml` runs it for each pull request, and fails when one of the tests did not run.

## Limits

| Test | Limit |
| --- | --- |
| One command for each name, `--list`, the longest text, many things | 200 ms in 95 of 100 runs |
| Long rows, inside the program | 150 ms in 95 of 100 tries |
| 500 made-up rules | 20 ms in 95 of 100 tries |
| Text 16 times as long | At most 32 times the time |
| A page of 10,000,000 bytes | 5 seconds |
| 200 pages just below the limit | 1 GB of memory |

The tests make their own data. A result just below a limit is a reason to look, because a new rule can make it worse.

## Based On

The `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of all six Units, each in `<unit>/code-generation/`.
