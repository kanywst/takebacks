# Scalability Design: `u1-first-answers`

How `scalability-requirements.md` is met. Built also on `functional-spec.md`, `tech-stack-decisions.md` and `contract-summary.md`. There is no server, so nothing is balanced, divided or scaled.

## More Rules (NFR1.4)

- The rules of each tool stand in a file of their own. U4 and U6 add files and change no code.
- A catalogue is an ordinary value. Building it sorts the rules once by name. Finding a rule goes through the rules of one tool.
- The completeness check does not run when the program starts. It belongs to the tests (W9).
- The test makes 100 tries. Each try builds a new catalogue of 500 made-up rules and asks it once, for the rule that is found last. Both steps are inside the measured time. At least 95 tries have to take 20 ms or less.
- The test belongs to the timing job on the Linux runner (`performance-design.md`). If it ever fails, an index by tool is the next step.

## Several Runs at Once (NFR6.3)

- A run shares nothing with another one: no file, no lock, no port.
- Inside a run there is one thread of our own code and no state that changes after the start. The catalogue is only read.
- The test starts the built program 20 times at once and compares each output with that of a single run.

## Limits

| What | Limit | What happens there |
| --- | --- | --- |
| Command text | 65536 bytes | Wrong usage |
| Rules | None | The test above shows when it gets slow |
| Things in one command | One until U3 | `DON'T KNOW` |
