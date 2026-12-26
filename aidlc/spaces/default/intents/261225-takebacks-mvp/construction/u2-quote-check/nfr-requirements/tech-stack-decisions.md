# Tech Stack Decisions: `u2-quote-check`

Built on `requirements.md`, `functional-spec.md`, `rules.md` and the contracts C5 and C6 in `contract-summary.md`. T1 to T8 of `u1-first-answers` also hold here: Go 1.27, Go's own test tools, GitHub Actions and the same linters. The rest is settled here, so no question was left for the maintainer.

## Decisions

| # | Topic | Decision | Reason | Not chosen |
| --- | --- | --- | --- | --- |
| T9 | Place | `cmd/quotecheck` in the same module, with its parts under `internal/quotecheck` | It reads the rules straight from C5. Go keeps the network code out of `takebacks`, because `takebacks` does not import it | A module of its own: the rules are under `internal/` and could not be read from there |
| T10 | HTTP | `net/http` of the standard library | Encryption, unpacking and moves are there | A library with retries: BR2.1 is a few lines |
| T11 | HTML | Our own small reader (Q2 of the functional design) | The rules BR3.1 to BR3.4 are few, and they need no tree | `golang.org/x/net/html`: the first dependency of the module |
| T12 | Tests with sites | `net/http/httptest` with sites on the same computer, and connections in memory where the clock matters (T13) | No network needed (NFR9.7) | Saved copies of real pages: they are other people's text and do not belong in the repository |
| T13 | Tests with waits | `testing/synctest` of the standard library, with connections in memory (`net.Pipe`) | 5 and 20 seconds, 30 seconds and 20 minutes pass at once in it. Its clock stands still while a real connection waits, so sites on the same computer cannot be used there | Real waits. Shorter waits set by the test: then the real numbers are never tested |
| T14 | Workflow | `.github/workflows/quote-check.yml`, on the same Linux runner as the other checks | Set in C6 | None |

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR9.9 | It follows the same rules as the rest | NFR9.4 and NFR9.5 of `u1-first-answers` hold for the quote check too: no dependency, and all linters pass | The checks of every pull request |

## When to Look Again

- If a site shows its text only after a script has run, this reader cannot check it. Then the rule needs another page. A browser is not added.
