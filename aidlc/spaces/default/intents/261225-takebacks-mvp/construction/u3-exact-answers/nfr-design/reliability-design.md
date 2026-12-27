# Reliability Design: `u3-exact-answers`

How `reliability-requirements.md` is met. Built also on `functional-spec.md`, `rules.md`, `tech-stack-decisions.md` and C1, C2 and C4 in `contract-summary.md`. The one way out of `u1-first-answers` stays: one function, one place that catches crashes, one write.

## The Same Answer Twice, in Two Forms

```mermaid
flowchart LR
    Q[Command and time] --> E[Engine: the answer]
    E --> F[First line]
    E --> T[Text]
    E --> J[JSON]
    F --> T
    F --> J
```

In words: the engine gives one answer, and both forms are written from it. The first line is made once and used by both. Neither form decides anything.

| Point | Design |
| --- | --- |
| Same bytes each time (NFR6.6) | The fields have the order of a Go type, and the entries that of a list. Nothing is written in the order of a Go map |
| No drift (NFR6.7) | A check takes the answer in both forms and looks for every line of the text in the JSON. It joins broken lines first, and it knows for each row which field it comes from. It runs on every answer that the tests make. A text line that has no field fails it, so a new line cannot be forgotten in the JSON |
| Fixed texts | The words around a fact, such as `before you run it:`, are a list in that check. The JSON says the same with `before` and `after` |
| Several results (NFR7.4) | The heading and the first line are lines like all others and go through the same function for the width. A name is cut before it is broken |
| A failure while writing the JSON | It is a crash like any other: code 1, nothing on standard output |

## The Schema

- The file is `docs/answer.schema.json`. A person who writes a program for the output finds it there.
- The check stands in `internal/present/presenttest`, which only tests may use (`logical-components.md`). It reads the file, goes through the schema and the object side by side, and gives the place of the first difference.
- Before that, it goes through the schema once and refuses a word it does not know, and a `$ref` that leads nowhere. So nothing in the file is skipped in silence.
- It runs on every JSON that any test makes.
- For the nine objects of "What Must Not Fit", it has to give the right place.
- `reason` and `format` are compared with C2 in tests of their own, because the schema only says that `reason` is a text.

The hand check of T11 needs every JSON as a file. A test writes them into a folder when a variable names one, and does nothing otherwise. It is no test for the runner, so it does not use the variable of the timing tests.

## The Test Rules

U1 has test rules in the test files of two packages. This unit needs test rules in the tests of three more: output, call and the rules themselves. So they get a package of their own, `internal/demo`.

- It is not a test file, because Go lets no other package use those. No package of the program may import it. The test that knows who may use whom gets a line for it, and the test for the packages of the built program refuses it (BR8.3). A sample that imports it has to be found.
- It gives two catalogues, because each has a rule called `demo delete`: `demo.First` has the two rules that the tests of the engine have today, and `demo.Second` the six of `functional-spec.md`. Tests over "all rules" go through three catalogues: the shipped one and these two.
- `fullRule` in the tests of `internal/rules` stays where it is. Those tests belong to the package itself, and Go does not let them use a package that imports `rules`. It shows no answer. It is there to be broken in one place at a time, and the new constraints of BR18.1 are tested the same way. It gets the new parts of the form that a broken rule needs.
- Whether the rules in `internal/demo` are complete is asked in the tests of `internal/demo`. There a test also goes through both catalogues with Go's own reflection and notes each field that is set and each choice that is used. A field or choice that no rule uses fails it, with its name (NFR9.11).

## The Answers of U1

NFR9.12 is kept in steps that can be seen in the history of the pull request.

1. The two rules of the engine move first. In `internal/engine/demo_test.go`, `demoDelete` and `demoDeleteAll` keep their names and take the rules from `internal/demo`. No other test file changes, and no expected answer.
2. A rule gets a new field only when the form asks for it, such as `VendorName` or the wording for several names. That changes no answer either.
3. Then each group of business rules gets its tests and its code. A test of U1 that changes stands in the same commit as the rule that changes it.

## Platforms and Coverage

As in U1. The tests with `sh` use the one of each system. The new code has no part that differs between systems.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Making the text from the JSON | The JSON would have to carry how things are worded and in which order they are shown |
| Making the schema from the Go type | Both would then have the same mistake. The file is the promise, and the code has to keep it |
| Copying the test rules into each package | The copies would drift apart |
| Turning the tests of `rules` into tests from outside | They could then use `internal/demo`, but three test files of U1 would change for no new check |
