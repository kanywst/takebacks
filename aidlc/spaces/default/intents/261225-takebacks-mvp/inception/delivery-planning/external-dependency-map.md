# External Dependencies

What the work needs from outside, and what happens when it does not come. A Bolt is one build pass over a piece of the work, ending in something that runs. The Bolts are in `bolt-plan.md`.

No other team is involved, nothing is bought, and no cloud account is needed.

## What Each Bolt Waits For

| ID | What | Owner | Bolt | How long it takes | If it does not come |
| --- | --- | --- | --- | --- | --- |
| E-1 | The go for a push or a pull request | Maintainer | All | Until the maintainer answers | Work goes on locally in the same Bolt |
| E-2 | The setting that requires the checks on `main` | Maintainer, on GitHub | 1 | Until the maintainer answers | It stays open, and a failed check is respected by hand |
| E-3 | The go for the first run of the quote check on GitHub | Maintainer | 2, and the start of 4 | Until the maintainer answers | Bolt 3 starts. Bolt 4 waits |
| E-4 | Documentation pages that answer GitHub's servers | Each documentation owner | 2, 4, 5, 6 | Known after the first run | See the next section |
| E-5 | Terms that allow a short quote with a link | Each documentation owner | 1, 4, 6 | Read when the first rule of a site is written | No rule quotes that site |
| E-6 | Runners for Linux and macOS, scheduled runs and releases, free for a public repository | GitHub | 1, 2, 5 | Available at once | Wait. There is no paid replacement (C-08) |
| E-7 | git, Docker, Helm, kubectl and Terraform for trying an undo | Maintainer's machine | 4 | Installed already (D-3) | The rule says that its undo was not tried |
| E-8 | The go for the tag and for publishing | Maintainer | 5 | Until the maintainer answers | The draft stays a draft. After 24 hours the quote check has to run again |

## When a Site Refuses GitHub

A page that cannot be read blocks a release (AC6.2.2), so it cannot be ignored.

1. The same statement is looked for on another official page of the same vendor that does answer. A copy by someone else does not count.
2. If there is one, the rule quotes that page, and its date starts again.
3. If there is none, the rule is left out of the release, and the command gives `DON'T KNOW`.
4. If this leaves one of the eleven tools without a rule, FR7.3 is not met. The maintainer then decides what to do.

The quote check is not run from another machine to get around a refusal, because FR8.1 and FR8.5 ask for the run on GitHub.

## What Can Change Later

- A page can move, change or start to refuse at any time. The weekly run turns red, and the next release waits until the quote is confirmed again.
- GitHub switches off scheduled runs in a public repository after 60 days without activity. The maintainer switches the schedule on again before the next release.
