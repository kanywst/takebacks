<!-- INVARIANT: examples are single-line HTML comments so a fresh template parses to total=0 (MEMORY_EMPTY). Do NOT un-comment or split across lines. t100 guards this. -->
> This file is kept up to date automatically while the stage runs.

## Interpretations
<!-- example: 2026-05-29T10:14:32Z — chose REST over GraphQL; the consuming team only needs CRUD, revisit if subscriptions land -->

## Deviations
<!-- example: 2026-05-29T10:14:32Z — skipped the optional caching layer the stage prose suggested; the dataset is small enough that it adds risk -->
- 2026-12-28T15:14:00Z — ten targets stay Unverified, and the way back to Code Generation is not used; their cause is not in the code. Six need the checks of a pull request on GitHub and four need a first release, and both wait for the maintainer's go. Later that day the maintainer gave both, and all ten are met.
- 2026-12-28T15:14:00Z — `strace` and `jq` were not added to the throwaway container; a check stopped it, because no approved plan names them. The two tests that need them on Linux run in the checks of a pull request.

## Tradeoffs
<!-- example: 2026-05-29T10:14:32Z — picked TDD over BDD this run; the team is unit-first and the domain is well-understood -->
- 2026-12-28T15:14:00Z — tested all six open changes put together, not each branch alone; this shows that they fit. Each branch gets its own run on GitHub before its merge.

## Open questions
<!-- example: 2026-05-29T10:14:32Z — confirm the retention window with compliance before the next stage hardens the schema -->
