# Feasibility Assessment

Based on `intent-statement.md` and the answers in `feasibility-questions.md`.

## Verdict

Feasible, with no deadline and no spending. The hard part is not the software. It is getting every rule right: the accuracy target in the intent statement is that no published rule promises an undo that does not exist.

## What Was Tried

Checked on 2026-12-26 from a developer machine, with plain page requests and no login.

| Check | Result |
| --- | --- |
| Pages in `docs/sources.md` that hold the quotes | 38 of 38 answered |
| Quotes still on their page, ignoring formatting and punctuation | All found |
| Pages linked in the table of undo and check commands | 29 of 29 rows answered, and the words of each command are on its page |

What this does not show:

- That the scheduled job can fetch the same pages. Requests from GitHub's servers may be refused where a developer machine is not.
- That any undo command works. The words being on the page is weaker evidence than running the command.
- That a quote covers the exact conditions of its rule.

## Viability by Area

| Area | Assessment | Confidence |
| --- | --- | --- |
| Answering without running anything | Feasible. The tool reads the text of a command and needs no network, account or credentials | High |
| Reading commands correctly | Feasible for the listed commands, but every option that changes the answer must be known. Anything else must lower the answer, never raise it | Medium |
| Computing the time left | Feasible when the period is in the command or is a documented default. Where the period is a setting on the resource, only the documented range is certain | Medium |
| Checking that quotes are still there | Feasible, shown above. Pages change wording and layout, so false alarms are expected | Medium |
| Trying undo commands for real | Local tools only: git, Docker, Helm, kubectl, Terraform and files. Cloud undo commands stay untried in the first version, and each rule says so | High |
| About 40 commands in the first version | Possible, but not promised. A rule that is not fully checked is left out | Medium |
| Hosting and distribution | Feasible at no cost with the existing public GitHub repository | High |

## Main Risks

1. **A wrong promise.** A rule says an undo exists, or lasts longer than it does. This is the worst failure, because the person stops looking for another way.
2. **Conditions that are missed.** Many undos depend on how the resource was set up before the command, which the tool cannot see.
3. **Rules that go out of date.** A provider can change a period. A quote check notices changed wording, but not a new condition added elsewhere on the page.

The full list with responses is in `raid-log.md`.

## Provider and Compliance View

- **Cloud accounts**: none are needed to use, build or test the tool. AWS, Google Cloud and Azure appear only as the subject of rules.
- **Regulation**: no personal data, credentials or payment data are handled, so no sector rules were identified as applying.
- **Vendor text**: rules republish short quotes, each with a link to its source. This is an assessment, not legal advice.

## Recommendation

Go ahead. Settle two points before rules are written: what a rule must pass to ship, and what the tool says when it is not certain.
