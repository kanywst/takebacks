# Construction Check

**Verdict: pass.** All six Units are built, tested and merged, and every requirement leads to code.

| Check | Result |
| --- | --- |
| Units built, reviewed and merged | 6 of 6 |
| Functional requirements with code | 71 of 71 |
| Acceptance criteria with code | 128 of 128 |
| Non-functional requirements with targets | 10 of 10 |
| Quality targets met | 138 of 138 |
| Entries marked `GAP` or `ORPHAN` | 0 |
| CI runs the commands of Build and Test | Yes, except the scan for personal data, which runs by hand before a push |

The sources are `cross-unit-traceability.md`, `build-and-test-summary.md` and `ci-config.md`.

## Deferred From the Inception Check

| ID | Then | Now |
| --- | --- | --- |
| NFR9 | Could be measured only with code | 97.3% of all statements are covered. The limit is 80% |
| US5.1 | No component for building and installing | `release.yml`, `publish.yml` and the README. `v0.1.0-rc.1` was installed in both ways |

## Still Open

Nothing. `v0.1.0` was published on 2026-12-29 from commit 30b9c65, with the maintainer's go. `v0.1.1` replaced it on 2026-12-30.
