# User Stories Assessment

## Decision

Execute.

## Rationale

takebacks is a developer tool, which alone would speak for skipping. But people read its answers under pressure and act on them, and the same answer has to serve someone who has already run the command, someone deciding whether to approve it, and a script that sees only an exit code. The requirements say what is true of the output. They do not show what each of these users needs in order to act.

## Factors Considered

| Factor | Finding |
| --- | --- |
| Project type | New project, with nothing existing to protect |
| User-facing scope | Text, JSON and exit codes, all read or used by someone outside the project |
| Users | Several, with different moments and different needs |
| Complexity | Five answers, time limits, conditions, partial loss, and many ways to write the same command |
| Teams | One maintainer, so stories are not needed for coordination |

## Where Stories Add the Most Value

- What a person does next after each of the five answers, above all `IF` and `DON'T KNOW`.
- The difference between asking before a command and asking after it.
- What makes a rule finished, seen from the person who relies on it.
- What an outside contributor needs in order to report a wrong or missing rule, because the stop rule depends on such reports.
