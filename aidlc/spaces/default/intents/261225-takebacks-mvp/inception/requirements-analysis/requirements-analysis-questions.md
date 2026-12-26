# Requirements Analysis Questions

These are the points earlier steps left open. Everything already decided is not asked again.

## Q1. [Product manager] Time zone of a time limit

`UNTIL 2027-01-02 03:10` does not say which time zone it uses.

- A. The user's local time with the offset, for example `UNTIL 2027-01-02 03:10 +09:00`. `--json` has the offset too
- B. Always UTC
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The user's local time with the offset (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Product manager] An undo that depends on someone else

A Cognito user pool comes back only by asking AWS Support within 14 days, and AWS promises only "assistance".

- A. `IF`, for example `IF AWS Support can restore it, until ...`, so the exit code is not 0
- B. `UNTIL`, with exit code 0
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. `IF`, so the exit code is not 0 (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Developer] Input that is more than one plain command

- A. One command per run. A leading `sudo` is accepted. Several commands, pipes, redirects, loops and command substitution give `DON'T KNOW`, naming the reason
- B. Check every command in the input, and show the worst answer
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. One command per run, with a leading `sudo` accepted. Anything more gives `DON'T KNOW`, naming the reason (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Security engineer] Names copied into the undo steps

The undo steps reuse names from the input, such as `my-bucket`. A name with special characters could make a pasted command do something else.

- A. Copy only plain names (letters, digits and a few safe signs). Print a placeholder such as `<bucket>` for anything else
- B. Always print placeholders
- C. Copy every name, with shell quoting
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Copy only plain names, and print a placeholder for anything else (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Product manager] The example of `YES`

The first slice needs a real command for each of the five answers. No command in `docs/sources.md` is clearly a `YES`.

- A. Add `gh repo archive` to the sources and use it. Decide the answer for `terraform state rm` when its rule is checked
- B. Use `terraform state rm`, although its undo needs `-force`
- C. Leave `YES` out of the first slice
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. Add `gh repo archive` and use it. Decide the answer for `terraform state rm` when its rule is checked (**Mode:** chat; the proposal shown was accepted with "done")

## Q6. [Developer] Numbers of the exit codes

0, 1 and 2 are settled: a way back, an internal failure and wrong usage.

- A. 3 for `IF`, 4 for `NO`, 5 for `DON'T KNOW`
- B. 10 for `IF`, 20 for `NO`, 30 for `DON'T KNOW`
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. 3 for `IF`, 4 for `NO`, 5 for `DON'T KNOW` (**Mode:** chat; the proposal shown was accepted with "done")

## Q7. [Product manager] "Traffic from outside" in the stop rule

The work stops if nobody else reports a rule within 60 days and there is no traffic from outside. That needs a number.

- A. Traffic means at least 5 stars from other accounts on day 60. With no report and fewer than 5 stars, stop
- B. Drop the traffic part. With no report by day 60, stop
- C. Count downloads from GitHub Releases
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. At least 5 stars from other accounts on day 60 (**Mode:** chat; the proposal shown was accepted with "done")

## Q8. [Quality engineer] Rules that get old in an installed copy

The scheduled check protects new releases. An installed copy never goes online, so it cannot notice that a vendor changed its documentation.

- A. When a rule was checked more than 180 days ago, add a `note` that it may be out of date. The answer and the exit code stay the same
- B. When a rule is that old, answer `DON'T KNOW`
- C. Show only the date, with no extra note
- D. Not yet defined
- X. Other (please specify)

[Answer]: A. After 180 days, add a `note`. The answer and the exit code stay the same (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- Time limits are in the user's local time with the offset.
- An undo that needs someone else's help, such as AWS Support, is `IF`.
- One command per run, with a leading `sudo` accepted. Several commands, pipes, redirects, loops and command substitution give `DON'T KNOW`.
- Only plain names are copied into the undo steps. Anything else becomes a placeholder.
- `gh repo archive` is added to the sources as the example of `YES`.
- Exit codes: 3 for `IF`, 4 for `NO`, 5 for `DON'T KNOW`.
- On day 60 the work stops if nobody else has reported a rule and there are fewer than 5 stars from other accounts.
- A rule checked more than 180 days ago gets a note that it may be out of date.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
