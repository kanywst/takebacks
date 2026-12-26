## Review

**Verdict:** READY
**Reviewer:** aidlc-architecture-reviewer-agent
**Date:** 2026-12-27
**Iteration:** 1
**Verdict Dictated:** no

### Summary

All seven open findings are fixed in the revised contract summary. Checked against the approved mockups, the stories, the unit definitions and the component design, the changes cause no new problem that would make something get built or decided wrongly. Schema validity, the two JSON examples and the compiling of the Go blocks were reported as checked by script and were not repeated.

### Prior findings

| ID | Now | Severity | Note |
|---|---|---|---|
| R-01 | Fixed | Major | `UntilOver` is now a value of both `ClaimWhen` and `NoteWhen`, and the rules of use say it hides the KMS note and the enabling quote once the time is over. This matches mockup 4d, and both stay visible in 5c. |
| R-02 | Fixed | Major | `Option` has `CarriedOver`, and the rules of use say that "no" gives `DON'T KNOW` with `place-option`. |
| R-03 | Fixed | Minor | `Limit.Left` is now below zero after the end, with the JSON value of 0 stated separately, and `ThingResult.BeforePart` holds the text before an unexpected word. |
| R-04 | Fixed | Minor | `case-not-covered` and `NotCertain` are added, and the engine's answer when no outcome applies is stated. Variables with no common answer have `variable-decides`, and unsafe names have `not-yet` until placeholders exist. |
| R-05 | Fixed | Minor | `UndoStep` has `SourceHeading`, and its comment says a step by hand needs it. |
| R-06 | Fixed | Minor | The name in brackets now appears only when the entries would have different first lines, in line with mockup 4e. |
| R-07 | Fixed | Minor | The workflow has an optional `ref` input, checks it out and logs the commit. The second run before publishing passes the version tag. |

### New findings

| Severity | Location | Finding | Required action |
|---|---|---|---|

### Findings

| ID | Severity | Location | Finding | Required action | Status |
|---|---|---|---|---|---|
| R-01 | Major | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > C3 Rule Form, `Note.ShownWhen` and `Claim.AppliesWhen` | A rule cannot say that a note or a source quote is shown only while the time is not over. Mockup 4d (KMS key deletion with `--ran 8d`) shows no note, and shows the sources of 1a without the quote about enabling the key. The KMS note "until both steps are done, anything that uses the key fails" could only be `Always`, and `NoteWhen` has no "not over" value. `LossWhen` has none either, and nothing else marks the enabling quote as belonging to the undo steps. The KMS rule is one of the first five. | Add the missing case to the form, for example a `NoteWhen` value `UntilOver` and a matching value for claims. Or state the engine rule that drops notes and claims when the answer is `time-over`, and how it knows which ones to drop. | New |
| R-02 | Major | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > C3 Rule Form, `type Option` | A rule cannot say that an option selects the place but cannot be carried over. `Option` has only `SelectsPlace`. The reason `place-option` (example `--endpoint-url`), AC3.1.4 with its test rule, and the first unit's list of form parts all need this. With the form as written, the engine would either copy every such option into the commands, or the rule would leave the option out and the answer would be `unknown-option`. | Add a field to `Option`, for example `CarriedOver YesNo`, required when `SelectsPlace` is yes, and say that "no" gives `DON'T KNOW` with `place-option`. | New |
| R-03 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > C4 Question and Answer, `Answer` and `Limit` | The output gets only the `Answer`, and two approved first lines need values that it does not clearly hold. "NO the time to undo it ended ... (1 day ago)" needs the time since the end. `Limit` has only `Left`, the JSON table sets the seconds left to 0 for `time-over`, and `Answer` has no current time. `"now" is not expected after "gh repo archive octo/demo"` needs the text before the unexpected word, which `RuleName` and `Things` cannot rebuild when options stand in between. | Say that `Limit.Left` is negative after the end (the JSON shows 0), or add a field for the time since. Add a field for the text before the part, or change that first line and list the change. | New |
| R-04 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > Values of `reason` | Some `DON'T KNOW` cases that upstream requires have no value. The first unit answers `DON'T KNOW` for a name that cannot be pasted safely, such as `x;reboot`. It must also say `DON'T KNOW` for a KMS key that it cannot tell apart from a multi-Region key. FR2.4 gives `DON'T KNOW` when no answer is true for every value of a variable. No value covers a command that matches a rule but none of its outcomes, and `WayBack` has no value with which a rule could say that a case is not certain. | Name the reason for each of these cases, adding values such as `name-not-safe` and `case-not-covered` where none fits, and say what the engine does when no outcome applies. | New |
| R-05 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > C3 Rule Form, `type UndoStep` | A step done by hand has a quote that is shown in `source`, and every source block and every JSON `sources` entry needs a claim heading. `UndoStep` has `Sentence` and `Evidence` but no heading, and no claim kind stands for such a step. | Add a source heading to `UndoStep`, or state which fixed text the engine uses as its claim. | New |
| R-06 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > The Overall Answer and the Results, `first_line` | The first line gets the name in brackets whenever there is more than one result. The approved mockups (4e) and the interaction specification add it when things have different answers. Two results can stay apart with the same first line, for example when only a loss or a check differs, so the two rules print different lines. This change is not listed under Changes to Approved Documents, which says the text output stays as approved apart from one row. | Decide which rule applies. Keep the approved one, or list the new one under Changes to Approved Documents. | New |
| R-07 | Minor | aidlc/spaces/default/intents/261225-takebacks-mvp/inception/contract-design/contract-summary.md > C6 Quote Check, `workflow.inputs` | The unit definition of the quote check says the workflow runs on a schedule, by hand, or on a given commit, and that the release uses the last one. C6 has no inputs and checks out the commit of the run, so a run by hand can only take a branch or a tag, not a given commit. The second check before publishing works only if it is started on the tag. This change is not listed. | Add an optional `ref` input, or state that the check is always started on the branch or tag to be checked, that the second run is started on the version tag, and list the change from the unit definition. | New |

> R-01 Not re-checked this round

> R-02 Not re-checked this round

> R-03 Not re-checked this round

> R-04 Not re-checked this round

> R-05 Not re-checked this round

> R-06 Not re-checked this round

> R-07 Not re-checked this round
