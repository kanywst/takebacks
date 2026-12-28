<!-- INVARIANT: examples are single-line HTML comments so a fresh template parses to total=0 (MEMORY_EMPTY). Do NOT un-comment or split across lines. t100 guards this. -->
> This file is kept up to date automatically while the stage runs.

## Interpretations
<!-- example: 2026-05-29T10:14:32Z — chose REST over GraphQL; the consuming team only needs CRUD, revisit if subscriptions land -->
- 2026-12-28T18:49:34Z — the pipeline was already built by the Units, so this stage compared it with the test instructions and described it instead of generating a new one

## Deviations
<!-- example: 2026-05-29T10:14:32Z — skipped the optional caching layer the stage prose suggested; the dataset is small enough that it adds risk -->
- 2026-12-28T18:49:34Z — no question was put to the maintainer; all four of the stage were answered by earlier decisions, named in the questions file

## Tradeoffs
<!-- example: 2026-05-29T10:14:32Z — picked TDD over BDD this run; the team is unit-first and the domain is well-understood -->
- 2026-12-28T18:49:34Z — the scan for personal data stays a manual step before a push, because CI cannot know the names it looks for

## Open questions
<!-- example: 2026-05-29T10:14:32Z — confirm the retention window with compliance before the next stage hardens the schema -->
- 2026-12-28T18:49:34Z — the macOS install of v0.1.0-rc.1 and the macOS tests on main still wait for a machine at GitHub
