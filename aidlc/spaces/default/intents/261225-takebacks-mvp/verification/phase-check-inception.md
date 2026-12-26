# Inception Check

**Verdict: pass.** Every requirement leads to a story, every story to a part of the design and to a unit. Nothing is missing, and nothing stands alone.

## Result

| Check | Result |
| --- | --- |
| Requirements in `requirements.md` that have a story | 80 of 81. NFR9 is checked in Build and Test |
| Stories that come from a requirement | 25 of 25 |
| Stories that have a component | 24 of 25. US5.1 is about building and installing, so no component holds it |
| Stories that have a unit | 25 of 25 |
| Units that have a Bolt | 6 of 6 |
| Entries marked `GAP` or `ORPHAN`, or with a target that does not exist | 0 |

The numbers come from a script that compared the three `traceability.json` files with the IDs in `requirements.md` and `stories.md`. The Bolts were compared by hand with `unit-of-work.md`.

## Deferred on Purpose

| ID | Why | Where it is met |
| --- | --- | --- |
| NFR9 | Coverage of at least 80% can be measured only when there is code | Build and Test, and the checks for pull requests from Bolt 1 on |
| US5.1 | The design has no component for building and installing | U1 for the checks on both systems, U5 for the rest |

## Requirements to Stories

| Requirements | Stories |
| --- | --- |
| FR1.1, FR1.2 | US1.1 |
| FR1.3, FR1.4, FR1.7 | US1.3 |
| FR1.5, FR1.6 | US2.1 |
| FR1.8 | US4.3 |
| FR1.9 | US1.3, US5.2 |
| FR2.1, FR2.3, FR2.9 | US2.1 |
| FR2.2 | US1.3 |
| FR2.4, FR2.5, FR2.8 | US2.2 |
| FR2.6 | US2.3 |
| FR2.7 | US2.1, US5.3 |
| FR3.1, FR3.2 | US2.5 |
| FR3.3 | US2.5, US2.6, US3.4 |
| FR3.4, FR3.5 | US2.6, US3.2 |
| FR3.6 | US2.5, US2.8 |
| FR3.7 | US2.1 |
| FR3.8 | US3.4 |
| FR4.1, FR4.2, FR4.3, FR4.5 | US1.2 |
| FR4.4 | US1.1 |
| FR4.6, FR4.7, FR4.8, FR4.10 | US3.3 |
| FR4.9 | US3.2 |
| FR5.1 | US1.1 |
| FR5.2, FR5.3 | US3.2 |
| FR5.4, FR5.5, FR5.12, FR5.13 | US3.1 |
| FR5.6, FR5.7, FR5.8, FR5.9, FR5.10 | US2.4 |
| FR5.11 | US4.1 |
| FR6.1 | US4.1 |
| FR6.2, FR6.3, FR6.4, FR6.5 | US4.2 |
| FR7.1, FR7.2, FR7.4 | US2.5 |
| FR7.3 | US2.6, US2.7, US2.8 |
| FR7.5 | US2.6 |
| FR7.6, FR7.7 | US2.9 |
| FR8.1, FR8.2, FR8.3, FR8.4 | US6.1 |
| FR8.5, FR8.6 | US6.2 |
| FR9.1 | US5.1 |
| FR9.2 | US5.2 |
| FR9.3 | US5.2, US5.3 |
| FR9.4 | US5.4 |
| NFR1, NFR2, NFR3, NFR6 | US4.3 |
| NFR4 | US4.1 |
| NFR5 | US2.2 |
| NFR7 | US5.2 |
| NFR8 | US5.1 |
| NFR9 | Deferred, see above |
| NFR10 | US5.1, US6.2 |

## Stories to Components, Units and Bolts

Bolt numbers are the same as unit numbers. Where a story is split, `unit-of-work-story-map.md` says which criterion belongs to which unit.

| Story | Components | Unit and Bolt |
| --- | --- | --- |
| US1.1 | CommandLine, AnswerEngine, Presenter | U1 |
| US1.2 | CommandLine, AnswerEngine, Presenter | U1 |
| US1.3 | CommandReader, CommandLine, AnswerEngine | U1 |
| US2.1 | AnswerEngine, CommandReader, Presenter | U1 |
| US2.2 | AnswerEngine, CommandReader, RuleCatalogue | U3 |
| US2.3 | AnswerEngine, Presenter | U3 |
| US2.4 | RuleCatalogue, AnswerEngine, Presenter | U1 |
| US2.5 | RuleCatalogue, CommandReader, AnswerEngine, Presenter, CommandLine | U1 |
| US2.6, US2.7, US2.8 | RuleCatalogue, AnswerEngine | U4 |
| US2.9 | RuleCatalogue, AnswerEngine | U6 |
| US3.1 | AnswerEngine, RuleCatalogue, Presenter | U1, U3 |
| US3.2 | RuleCatalogue, AnswerEngine, Presenter | U1, U3 |
| US3.3 | AnswerEngine, RuleCatalogue | U1, U3 |
| US3.4 | RuleCatalogue, AnswerEngine, Presenter | U1, U3 |
| US4.1 | CommandLine, CommandReader | U1, U3 |
| US4.2 | Presenter, AnswerEngine | U3 |
| US4.3 | CommandLine, CommandReader | U1 |
| US5.1 | None | U1, U5 |
| US5.2 | CommandLine, Presenter | U1, U5 |
| US5.3 | Presenter, CommandLine | U1, U5 |
| US5.4 | RuleCatalogue, CommandLine | U6 |
| US6.1 | QuoteChecker | U2 |
| US6.2 | QuoteChecker, RuleCatalogue | U5 |

## Still Open, and Where It Is Settled

None of these is a gap in the coverage. They are details that a later step decides.

- Open review findings of Refined Mockups and Domain Design: listed with their unit in `unit-of-work-story-map.md`.
- Open questions of Contract Design: listed with their step at the end of `contract-summary.md`.
- The seven findings of Contract Design are fixed in the document, and the second review says so in its text. The findings table under that review still shows them as not checked again, so they were approved in that state.
