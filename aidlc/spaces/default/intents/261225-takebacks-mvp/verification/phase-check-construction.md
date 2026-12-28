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

- The job that installs `v0.1.0-rc.1` on macOS waits for a free Mac on GitHub. The same steps passed by hand.
- `v0.1.0` needs the maintainer's go.
