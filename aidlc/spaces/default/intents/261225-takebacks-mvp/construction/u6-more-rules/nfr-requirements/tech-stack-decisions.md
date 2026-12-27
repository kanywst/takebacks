# Tech Stack Decisions: `u6-more-rules`

Built on `requirements.md`, `functional-spec.md`, `rules.md` and C5 in `contract-summary.md`. The decisions of the earlier units stay. There is no new library, service or workflow.

## Decisions

| # | Topic | Decision | Reason | Not chosen |
| --- | --- | --- | --- | --- |
| T30 | The two additions to the form | Two fields of the Go value of a rule, empty for every rule that exists | The rules on `main` stay as they are, and the check of the catalogue can refuse a wrong use (NFR6.11) | A function in the rule that decides by itself: a reviewer could no longer read a rule as data |
| T31 | The list | Written with the standard library from the catalogue in the program | It cannot differ from what the program answers (NFR9.20) | A file made at build time: it can be out of date |
| T32 | A remote with a password | The program looks for `://` and a later `@` in the first word, as text | It has to be true only in one direction: too often a placeholder is harmless (NFR3.8) | Reading it with `net/url`: this is a package of the network family, which the tests keep out of the program (NFR2.1) |
| T33 | The trial for `git push` | A shell script outside the repository with a bare repository in a new temporary folder as the remote, as T17 says | It is free and touches nothing real | A trial against GitHub: it would change something outside |
| T34 | Trials for the other ten rules | None. The rules say that they were not tried | They need an account | Free accounts: they need a person's data and can cost money |

## When to Look Again

- If a third rule needs something that the two fields cannot say, T30 is looked at again.
- If the quote check takes more than 10 minutes, `scalability-requirements.md` of `u2-quote-check` is looked at again (NFR4.24).
