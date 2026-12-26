# Architecture Decisions

These decisions belong to `components.md` and rest on `requirements.md`, `stories.md` and `team-practices.md`. All were accepted on 2026-12-27 as Q1 to Q5 in `domain-design-questions.md`, except ADR-006, which follows from them.

## ADR-001: Six Components in One Line

**Context.** One maintainer builds a small tool. The rules change often and the rest rarely. The promise never to answer better than what is certain (NFR5) has to hold for every rule, and the input can be any text (NFR4).

**Decision.** Six components: CommandLine, CommandReader, RuleCatalogue, AnswerEngine, Presenter and QuoteChecker. Calls go one way, without a cycle.

**Consequences.**

- Adding a command touches only RuleCatalogue.
- Each part can be tested with plain values. Only CommandLine needs a real shell.
- Six parts are more structure than a tool of this size strictly needs, and a new kind of fact touches up to three of them.
- Security: untrusted text is read in one place and printed in one place, so both can be checked there.

**Alternatives Rejected.**

- Three larger parts: less structure, but splitting text and deciding what is certain could not be tested apart.
- One part for each vendor: each could follow its vendor closely, but each would have to keep the promise by itself.

## ADR-002: A Rule Is Data

**Context.** At least 25 rules are needed for the first release (FR7.3). People other than the maintainer should be able to report and correct them. A rule that lacks evidence must not ship (FR7.1).

**Decision.** A rule is a Go value without functions of its own, in one file per command. RuleCatalogue checks that each rule is complete, and that check runs in the tests.

**Consequences.**

- The compiler finds a wrong field name, and every rule can be checked in the same way.
- Nothing has to be loaded or parsed at the start, which helps with 200 ms (NFR1).
- Security: a contributed rule cannot run code, so reviewing it means comparing it with the documentation.
- Someone who corrects a rule has to edit a Go file.
- The form has to say more than a function would: where the things are, how a value is split, when a loss applies. It has 13 kinds of data, so the first rules take longer than the later ones.
- A command that does not fit the form needs a new field that all rules can use. Until then it gives `DON'T KNOW`.

**Alternatives Rejected.**

- JSON files built into the binary: easier to edit without Go, but a mistake shows only when the tests run, and a second description of the form has to be kept.
- A Go function for each command: fits every special case, but each function could promise too much in its own way, and QuoteChecker could not read its quotes.

## ADR-003: Only AnswerEngine Lowers an Answer

**Context.** Variables, unknown options, repeated options and unknown periods can appear with every command (FR2). Forgetting one of them once is enough for an answer that promises too much, the worst outcome.

**Decision.** A rule states what is true when all facts are known. AnswerEngine alone compares that with the command and lowers the answer. It never raises one, and a case it does not know ends in `DON'T KNOW`.

**Consequences.**

- The promise is written once and tested against every rule by the same test.
- A mistake there affects every rule at once. The tests for NFR5 and a review of this part matter more than anywhere else.
- A rule must say more about its options, including whether any could make the answer worse.
- Security: text that is made to mislead the tool, such as an option hidden in a variable, meets one gate instead of one for each rule.

**Alternatives Rejected.**

- Each rule lowers its own answer: closer to each command, but the same care would be needed 25 times or more.

## ADR-004: The Quote Check Is a Separate Program

**Context.** The released tool opens no network connection (NFR2). The quote check has to fetch pages every week (FR8.1). Both need the same quotes.

**Decision.** QuoteChecker is a second program in the same repository. It shares RuleCatalogue with the tool and is not released.

**Consequences.**

- The released tool holds no network code, and a test can prove that from its list of packages.
- The quotes exist once, so what is checked is what is shipped (FR8.5).
- Security: the program that reads pages from the internet runs only on GitHub Actions or on the maintainer's machine, never on a user's.
- There are two programs to build.

**Alternatives Rejected.**

- A hidden option of takebacks: one program, but it would carry network code to every user, and "it calls nothing" would rest on trust.

## ADR-005: One Result for Each Thing

**Context.** A command can name several things with different answers. The worst one decides (FR2.6). The review of the mockups found that the way back for the others could be hidden (R-03).

**Decision.** An Answer holds one ThingResult for each thing. The first line and the exit code come from the worst one. The other rows are shown for each thing under its name. AnswerEngine alone merges and orders the results:

- Results are merged only when every row is equal apart from the names. The commands of each thing are kept.
- The order is `NO`, `DON'T KNOW`, `IF`, `UNTIL`, `YES`. With the same answer, one with a limit comes before one without, then the shorter limit, then the order in the command.

**Consequences.**

- Someone who deleted three things sees how to save the two that can be saved.
- Nothing changes for a command with one thing.
- Two things with the same answer but another check or loss are shown apart, so nothing is hidden.
- The output gets longer, and the JSON has to hold a list. That has to be decided before the format is promised.
- Under a first line with `NO` there can be `undo` steps for another thing. They have to be clearly marked with its name.
- Security: more names from the input are printed. Presenter makes every one of them safe, and only plain names get into commands.

**Alternatives Rejected.**

- Merging whenever the answer word is the same: shorter, but it could hide a different undo step.
- Keeping only the worst one, with a line that says to ask again: shorter, but it costs time while the clock runs.

## ADR-006: Time and Rules Are Handed In

**Context.** The same input, time, time zone and version must give the same output (NFR6). Time limits are tested just before, at and just after their end. Test rules must never ship.

**Decision.** CommandLine reads the clock and the time zone once and hands them to AnswerEngine, together with the catalogue to use. No other part reads a clock or holds rules in a shared place.

**Consequences.**

- Tests use a fixed time and a catalogue of their own, without special switches in the tool.
- Test rules live next to the tests and are not compiled into the release.
- CommandLine has to pass more values along.
- Security: no option, file or variable can swap the rules. The clock and the time zone come from the computer, and the variable `TZ` can change the zone. A wrong clock gives a wrong time left, which `requirements.md` accepts. A wrong zone moves a `--ran` time that has no offset by some hours. That is accepted too, because the end is always shown with its offset, so the person can notice it. `2h` and times with an offset are not affected.

**Alternatives Rejected.**

- Each part reads the clock when it needs it: fewer values to pass, but two parts could see different times, and a limit could end between them.
- A shared list where rules register themselves: less to write for each rule, but a test rule could slip into the release.
