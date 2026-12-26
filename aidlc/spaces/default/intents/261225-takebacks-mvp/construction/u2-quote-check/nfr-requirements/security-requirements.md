# Security Requirements: `u2-quote-check`

Built on NFR2 to NFR5 and NFR10 in `requirements.md`, on `functional-spec.md`, on `rules.md` and on C6 in `contract-summary.md`.

The quote check is the only part of the repository that uses the network. It reads pages that others write, and its result decides whether a release may go out. The sub-numbers go on after those of `u1-first-answers`, so that each ID stands for one requirement in the whole module.

## What Is Protected

| Asset | Threat | Answer |
| --- | --- | --- |
| The promise of a release | A failure of any kind looks like "all quotes found", in the program or on GitHub | NFR4.10, NFR4.11, NFR10.6, NFR10.7 |
| `takebacks`, which is offline | Network code gets into it by way of the quote check | NFR2.5 |
| The computer or runner that runs the check | A page makes it do something, or fills its memory | NFR2.6, NFR4.12, NFR4.9 |
| The log on GitHub | Text from a page is read as an order by GitHub or by a terminal | NFR4.13 |
| The person who starts it by hand | A site learns more than that somebody ran the check | NFR3.4 |
| The repository | The workflow is used to change it, or a named commit brings in an order for the shell | NFR10.4, NFR10.5 |

Not trusted: every site, everything it sends, and the addresses it moves to. Trusted: the code and rules of the commit that is checked, GitHub, and the certificates that the system accepts.

## Requirements

| ID | Requirement | Pass when | Checked by |
| --- | --- | --- | --- |
| NFR2.5 | `takebacks` stays offline | NFR2.1 of `u1-first-answers` still passes, and no package of `takebacks` imports one of the quote check | The tests of `internal/checks`, on Linux and macOS. A sample that breaks the new border has to be reported |
| NFR2.6 | The check only asks for pages | It starts no other program, listens for no connection and changes no file. Its own code uses only what a list allows: named packages, and from `net/http`, `net`, `os`, `syscall` and `log` only the named parts it needs. Everything else in these five fails, and so do `os/exec` and `unsafe` | The check of our own code by its types, as in U1, with samples that call `syscall.Exec`, `os.Remove`, `http.ListenAndServe` and `tls.Listen` |
| NFR3.4 | A site learns nothing about the person | A request has only these headers: `Host`, `User-Agent` with the text of BR2.8, `Accept`, `Accept-Encoding` and `Connection`. This also holds after a move and after a site has set a cookie. `Referer`, which Go adds on a move by itself, is not there | A test with a local site that writes down what it is sent |
| NFR4.10 | Exit code 0 is given for one case only | See "What Gives Exit Code 0" | One test for every row of the table |
| NFR4.11 | An encrypted connection with a valid certificate, or none | A site with a wrong name, an unknown issuer or an old certificate is not read. No option and no setting of our own switches this off. A move to an address without `https` is not asked | Tests with local sites. The local certificate is accepted only in the tests, by a value that the program itself never sets |
| NFR4.12 | No page makes it crash | No crash, and no random page of up to 1,000,000 bytes takes longer than 1 second. NFR4.8 sets the time for the largest pages. The text of every page is in the plain form of BR3.5 | Random input, 15 seconds for each part in every run of the checks. See "Random Input" |
| NFR4.13 | Nothing from outside steers the log | Every line starts with one of our own words. It is valid UTF-8 and has no control character, no character that changes the direction of text and none that breaks a line. At most 200 characters come from outside. Go's `net/http` writes some messages of its own with bytes from the site to the standard logger. These are thrown away | Tests with a site that moves to an address with such characters, with `::error::` and with 5,000 characters, and with one that sends more bytes after its answer |
| NFR10.4 | The workflow is fixed and may do little | As NFR10.1 and NFR10.2, for `quote-check.yml`: actions pinned to a full commit hash, `contents: read` and nothing more, no secret, no login left behind by the checkout, and no cache | The test that reads the workflow files. It covers every file in the folder and fails for one that it does not know |
| NFR10.5 | The named commit is a value, never code | No `run` step has `${{ inputs.ref }}` or any other `${{ }}` in it. The value goes only to the checkout action | The same test |
| NFR10.6 | A failed check is a red run | The step that runs the check, every step before it and their job have no `if`, no `continue-on-error` and nothing in the command that hides an exit code, such as `\|\| true`. The shell is `bash`, named as in `checks.yml`, so that a failure in front of a pipe counts | The same test, with one broken sample for each case |
| NFR10.7 | The run checks the commit it was asked for | The checkout action gets `ref` from the input. The hash in the log is read from what was checked out, with `git rev-parse HEAD`, and not from the event | The same test, with a sample without `ref` and one that prints the commit of the event |

NFR4.7 and NFR4.8 are in `performance-requirements.md`, NFR4.9 is in `scalability-requirements.md`, and NFR4.14 is in `reliability-requirements.md`.

## What Gives Exit Code 0

Only a run in which every quote is found and every page is read. All of these give another code. The cases that end with 2 are tested with the built program too, except the crash, because they need no site:

| Case | Exit code |
| --- | --- |
| One of many quotes is missing | 1 |
| One of many pages is not read, for each problem in the table of `functional-spec.md` | 1 |
| A page under "pages read" is at another address, while its quotes are found | 1 |
| The 20 minutes are over | 1 |
| No quote in the list | 2 |
| Any argument, `--help` included | 2 |
| Standard output cannot be written, also when all is found. The program ignores the signal for a pipe whose reader is gone (`SIGPIPE`), which would otherwise end it with another code | 2 |
| A crash, also in a part that runs beside the others | 2 |

## Random Input

| Part | What is random | What is checked |
| --- | --- | --- |
| A page | Any bytes, starting from pieces of HTML with comments, scripts, nested templates, open tags and broken references | It ends, does not crash, and the text is in its plain form |
| A sentence that a reader sees | The page `<p>` sentence `</p>`, with random plain words | The sentence is found |
| The same sentence out of sight | The sentence inside each of the seven things that BR3.1 leaves out: a comment, `script`, `style`, `template`, `noscript`, `svg` and `title`, also with a `</template>` written inside an inner comment or script | It is missing |

The last row also covers the open finding of the second review of `rules.md`, BR3.1: inside `template` and `svg`, inner comments, scripts and styles are left out by their own rules before closing tags are counted.

## Accepted Risks

| Risk | Why it is accepted |
| --- | --- |
| A site can move the check to any `https` address, also one inside the network of the person who runs it | The answer is never printed, and only a quote that we know is looked for in it. The runners of GitHub are thrown away after the run |
| A site could show the check another page than it shows people | Then the quote is missing or, if the site wants to mislead us, found. We quote only the makers of the tools |
| The proxy settings of the system are used, and they may hold a login for the proxy | Without them, the check does not run behind a proxy. The login goes to the proxy only, and the connection to the site stays encrypted through it |

## Does Not Apply

| Topic | Why |
| --- | --- |
| Accounts, login, encryption of stored data | It has no accounts and stores nothing |
| NFR5, no accidental promise | It judges no command. NFR4.10 is the matching requirement for its own result |
| Checksums and signing | It is never released |
