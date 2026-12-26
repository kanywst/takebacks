# Functional Design Questions: `u1-first-answers`

These are the points of the first unit that no approved document settles. Vendor pages named here were read on 2026-12-27.

## Q1. [Product] Whether `--ran=2h` works as well as `--ran 2h`

- A. Yes, both. Many tools accept both, and a person in a hurry should not be stopped by it
- B. Only `--ran 2h`. `--ran=2h` is wrong usage
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Both forms work (**Mode:** chat; the proposal shown was accepted with "done")

## Q2. [Architect] Who splits the text into words

- A. Our own small reader. It has to understand only one plain command and names everything else. Tests compare it with the real `sh` on harmless words
- B. The library `mvdan.cc/sh`. It reads the whole shell language, most of which we would refuse again, and it is a dependency to follow
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Our own small reader (**Mode:** chat; the proposal shown was accepted with "done")

## Q3. [Architect] KMS keys whose ID starts with `mrk-`

These are multi-Region keys. If one is a primary key with replicas, its waiting period starts only when the last replica is gone. A deleted replica can be created again. So `NO` after 7 days could be wrong.

- A. In U1, a key that starts with `mrk-` gives `DON'T KNOW`, as an ID and inside an ARN. U3 makes it exact: `UNTIL at least 7 days`, and after that `DON'T KNOW` with the undo steps. This adds one case to the list of answers that U3 may change
- B. Build the exact answer in U1 already. It needs the parts for "at least" and "may be over" that belong to U3
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. `DON'T KNOW` in U1, exact in U3 (**Mode:** chat; the proposal shown was accepted with "done")

## Q4. [Product] What is shown after a KMS key is gone

The approved sample says that the key and any data that only this key can decrypt are lost. AWS names exceptions: multi-Region replica keys, and asymmetric or HMAC keys with imported key material. The ID does not show whether key material was imported.

- A. Keep `NO`, because the key itself does not come back. Add a note for this case only: with key material that was imported and kept, an asymmetric or HMAC key may still be usable. Add the AWS quote about it to `source`
- B. Keep the sample as it is, without the exception
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Keep `NO`, with a note and a quote about imported key material (**Mode:** chat; the proposal shown was accepted with "done")

## Q5. [Product] Which options the first five rules know

Every other option gives `DON'T KNOW` and is named in the first line.

- A. A short list. Copied into every command shown: `--region` and `--profile`. Known to change nothing: `--output`, `--color`, `--debug` and `--no-cli-pager` for `aws`, `--quiet` and `--only-show-errors` for `aws s3 rm`, `--yes` for `gh repo archive`, `--force` for `docker volume rm`, with their short forms. `--endpoint-url` gives `DON'T KNOW`, because the command may then reach something that is not AWS. `aws s3 rm --recursive` also gives `DON'T KNOW` in U1 and is added with the rules of U4
- B. The same list, and `aws s3 rm --recursive` already in U1
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. The short list, with `--recursive` added in U4 (**Mode:** chat; the proposal shown was accepted with "done")

## Q6. [Architect] Which reason is named when several apply

- A. First whatever keeps the text from being one plain command, then the first problem from left to right, and last what is missing in the command as a whole
- B. The most serious one. It needs a ranking of all reasons that nobody can guess from the output
- C. Not yet defined
- X. Other (please specify)

[Answer]: A. Shell syntax first, then from left to right, then what is missing (**Mode:** chat; the proposal shown was accepted with "done")

## Q7. [Design] First lines that no sample shows

`...` stands for the part of the command.

- A. The wording in the table below
- B. Other wording for some of them
- C. Not yet defined
- X. Other (please specify)

| Case | First line |
| --- | --- |
| An option without its value | `DON'T KNOW --key-id has no value` |
| A thing or option is missing | `DON'T KNOW the command needs --key-id`, `DON'T KNOW the command names no volume` |
| A value that the vendor does not accept | `DON'T KNOW "5" is not a value that --pending-window-in-days accepts` |
| A name that does not fit | `DON'T KNOW "s3://my-bucket" is not the kind of name this command needs` |
| An option that cannot be carried over | `DON'T KNOW --endpoint-url may lead to another place` |
| A case that the quotes do not settle | `DON'T KNOW the rule does not cover "mrk-1234"` |
| Other shell syntax | `DON'T KNOW it is not one plain command (if)` |
| What U1 cannot do yet | `DON'T KNOW this version cannot judge "$DAYS" yet` |

[Answer]: A. The wording in the table (**Mode:** chat; the proposal shown was accepted with "done")

## Consolidated Summary Confirmation

- `--ran 2h` and `--ran=2h` both work.
- We write our own small reader for the command text, and tests compare it with the real `sh`.
- A KMS key that starts with `mrk-` gives `DON'T KNOW` in U1. U3 makes it exact.
- After the time is over, the KMS answer stays `NO`, with a note and a quote about imported key material.
- The five rules know a short list of options. `--recursive` and `--endpoint-url` give `DON'T KNOW`.
- When several reasons apply: shell syntax first, then from left to right, then what is missing.
- The first lines are worded as in the table of Q7.

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
