# Observability Requirements: `u2-quote-check`

Built on NFR3 and NFR4 in `requirements.md`, on `functional-spec.md`, on BR5.2, BR5.3 and BR6.2 in `rules.md` and on C6 in `contract-summary.md`.

The report is the log. A person has to be able to act on it without running the check again.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR4.15 | Every problem can be acted on | Each line has the result, every rule that needs the quote or page, the quote if there is one, the page and the problem | Tests for each line in `functional-spec.md` |
| NFR4.16 | The numbers add up | The numbers of the totals line add up to the number of quotes and of pages in the list, in every report | A check on every report that the tests produce |
| NFR4.17 | It is clear what was checked | The log has the full hash of the commit that was checked out (NFR10.7) before the report | The test that reads the workflow files, and the first run on GitHub |

## What Takes the Place of Monitoring

| Usual part | Here |
| --- | --- |
| Alert | The run turns red. GitHub tells the person who created the schedule or changed it last ([notifications for workflow runs](https://docs.github.com/en/actions/concepts/workflows-and-actions/notifications-for-workflow-runs)). The check itself sends nothing (BR5.4) |
| Dashboard | The list of runs on GitHub |
| Health check | The weekly run |
| Error rate | The totals line of each run |

Traces, metrics and service levels need a service that runs. There is none.
