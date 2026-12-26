# Reliability Requirements: `u2-quote-check`

Built on NFR4 and NFR6 to NFR9 in `requirements.md`, on `functional-spec.md`, on `rules.md` and on C6 in `contract-summary.md`.

Here "reliable" means that a red run has a real reason and a green run can be trusted. When both cannot be had, red is right.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR4.14 | A short failure of a site does not turn the run red | A page that fails twice and then answers is read. This holds for every problem of a single try in the table of `functional-spec.md`, which is every one except the 20 minutes | Tests with a local site. The waits are measured with a clock that the test moves on |
| NFR6.5 | The same pages give the same report | 20 runs against local sites that answer in changing order and speed give the same bytes | A test |
| NFR7.3 | The words say it all | The report has no colour and no symbols that carry a meaning. A line without a quote or an address fits in 80 columns | A check on every report that the tests produce |
| NFR8.3 | It works on Linux and macOS | All tests pass on both, except the slow ones and the one for memory, which run on Linux only | The checks of every pull request |
| NFR9.6 | The tests reach the code | At least 80% of all statements in the module are covered, with the quote check counted | Measured in the checks on Linux |
| NFR9.7 | The normal tests need no network | Every test of this unit uses local sites. A test that asks for an address outside the computer fails | The tests use a connection that refuses every other address and reports it |
| NFR9.8 | A stopped run is red | The job on GitHub has a time limit of 30 minutes, 10 more than the program needs at most. A run that GitHub stops is not a success | The test that reads the workflow files |

## Failures and What Happens

| Failure | What the maintainer sees | What they can do |
| --- | --- | --- |
| A quote is gone or has other words | `missing` with the quote and the page | Read the page and correct the rule. This comes before any other work |
| A site is down or refuses GitHub | `not read` with the problem | Start the run again. If it stays, `bolt-plan.md` says what to do |
| A page has moved | `moved`, or `not read` for a page under "pages read" | Change the address in the rule |
| GitHub does not start the run | No run in the list for that week | Start it by hand. See below |

## The Schedule Can Fail Quietly

GitHub's documentation, read on 2026-12-27, names two cases ([events that trigger workflows](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows)):

- In a public repository, a schedule is switched off when nothing has happened in the repository for 60 days.
- At busy times, such as the start of every hour, runs can come late or be dropped.

So the schedule does not start at a full hour. Neither case lets a bad quote into a release, because the release calls the check itself (C6). The first one is accepted: it can only happen when nobody works on takebacks, and the note about old quotes in the answers still tells people how old a quote is.

## Does Not Apply

| Topic | Why |
| --- | --- |
| Uptime target, failover, disaster recovery | No server |
| Backup and restore | Nothing is stored. The logs on GitHub may go |
