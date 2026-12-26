# Security Design: `u2-quote-check`

How `security-requirements.md` is met. Built also on `tech-stack-decisions.md`, `functional-spec.md` and C5 and C6 in `contract-summary.md`. Points that the earlier reviews left open are settled here and marked "settled here".

## Where the Network Is

```mermaid
flowchart LR
    T[takebacks] --> R[RuleCatalogue]
    Q[quotecheck] --> C[Check]
    Q --> R
    C --> R
    C --> F[Fetch]
    C --> X[Text]
    F --> N((Sites))
```

In words: only Fetch asks the network. `takebacks` and `quotecheck` share RuleCatalogue and the small package for safe text, and neither of the two knows the network. Text, which reads what the sites sent, can do nothing but turn text into text.

## What Our Own Code May Use (NFR2.5, NFR2.6)

The check of our own code gets a list for each program. The one for `takebacks` stays as it is. The one for `quotecheck` has the same freely usable packages, and these:

| Package | What it may use | Where |
| --- | --- | --- |
| `os` | The arguments, standard output, standard error, `Exit`, writing to a stream | Start |
| `os/signal`, `syscall` | Ignoring one signal, and its name `SIGPIPE` | Start |
| `log` | `SetOutput` | Start |
| `net/http` | A client, a transport, a request with a context, the answer and its headers, the proxy settings of the system | Fetch. Start and Check may name the types |
| `net` | The type of a connection | Fetch |
| `crypto/tls`, `crypto/x509` | The settings type and its list of issuers, and the type for a list of certificates | Fetch |
| `net/url` | Reading an address | Fetch, and Check for the host name and the part after `#` |
| `mime` | The kind of an answer | Fetch |
| `html` | Character references | Text |
| `context`, `sync` | Everything | Fetch and Check |
| `internal/rules`, `internal/safe` | Everything | Start and Check |
| Any other | Nothing | |

- The column "Where" is part of the check: each of our packages has its own list. So a request made outside Fetch is found too.
- The arrows between our packages are checked in the same way as those of `takebacks`. One more test makes sure that nothing in the built `takebacks`, direct or indirect, is a package of the quote check.
- The rule that only the start of a program may ask for the time holds for `takebacks` alone. Fetch and Check need waits and deadlines, and no time gets into the report.
- `InsecureSkipVerify` is a field, and the check of our code does not look at fields. So this one name is refused wherever it stands in the code of the quote check.
- Samples that the check has to report:

| Sample | Shows that |
| --- | --- |
| `syscall.Exec`, `os.Remove`, `http.ListenAndServe`, `tls.Listen`, `InsecureSkipVerify` | what nobody may use is found |
| A client request in a package that stands for Check | the column "Where" works |
| A program that stands for `takebacks` and reaches `internal/quotecheck` through another package | the border works (NFR2.5) |

## Asking a Site (NFR3.4, NFR4.11)

| Point | Design |
| --- | --- |
| Headers | `User-Agent` and `Accept: text/html` are set by us. Go adds `Host` and `Accept-Encoding: gzip`, and unpacks the answer by itself |
| `Referer` | Go adds it before it asks our function whether a move is allowed. That function removes it |
| Cookies | The client has no store for them, so none is sent back |
| A login inside the address of a move, such as `https://name:word@site/` | Go would send it as a login. The same function removes it from the address before the request goes out |
| Certificates | The transport gets the issuers of the system. There is one value for another list, which only tests set. It is a value in the code and no option, no variable and no file |
| `https` only | The first address and each move are looked at before anything is sent. Another scheme ends the try |

Read in the source of Go 1.27.5 on 2026-12-27, `net/http/client.go`: the `Referer` is set before the function for moves is asked, and a login in an address becomes a header only when the request is sent, after that.

## Reading What a Site Sent (NFR4.12, NFR4.13)

| Point | Design |
| --- | --- |
| Size | One byte more than the limit is asked for. When it arrives, the page is too large |
| Kind | `text/html` or `application/xhtml+xml`. Whatever the site says about its characters, the bytes have to be valid UTF-8 |
| Reading HTML | One pass, forwards only. No function calls itself. For `template` and `svg`, one number counts the open elements with the name of the outermost one. The other name does not count, so a stray `</svg>` closes no `template` |
| Inside `template` and `svg` (settled here, BR3.1) | Comments, `script`, `style`, `noscript` and `title` are jumped over by their own rules before a closing tag is looked for. A `</svg>` in a comment or a script closes nothing |
| Error texts of Go | Never printed, because they may hold text of the site. Each kind of failure is turned into one of the fixed problems of `functional-spec.md` |
| The one text from outside | The new address of a page that moved. The first 200 characters are kept, then the package for safe text of `u1-first-answers` replaces what must not be printed |
| Messages of `net/http` to the standard logger | Thrown away at the start of the program |

## The Workflow (NFR10.4 to NFR10.7)

The test of the workflow files gets two parts: rules that hold for every file in the folder, and rules for one file. A file without rules of its own fails.

| Holds for | Rule |
| --- | --- |
| Every file | Actions pinned to a full hash, `contents: read` once at the top, `bash` as the shell, the Go version from `go.mod`, no cache, no secret, no `continue-on-error`, no login left by the checkout, a time limit for each job |
| `quote-check.yml` | The three triggers of C6, one job with `timeout-minutes: 30`, and exactly the steps below. The test compares the whole file, line by line and without the comments, with a text of its own. Only the hashes of the actions are left to the rules for every file. So no key and no command can be added, such as an `if`, an `env` or another shell for one step |

| Step | Content |
| --- | --- |
| Check out | `ref: ${{ inputs.ref }}`. It is empty for the schedule and when nothing was named, and the action then takes the commit of the run |
| Set up Go | As in `checks.yml` |
| Name the commit | `git rev-parse HEAD` |
| Check the quotes | `go run ./cmd/quotecheck` would turn every exit code into 1. So two steps: `go build -o quotecheck ./cmd/quotecheck`, and then `./quotecheck` |

The schedule is `17 4 * * 1`: once a week, on Monday at 04:17 UTC, and so not at a full hour.

`${{ }}` stands only in the line with `ref`. The broken samples of NFR10.6 and NFR10.7 are made in the test from the real file, as for `checks.yml`: `continue-on-error`, an `if` on the step and on the job, `|| true`, a pipe, another shell for the file and for one step, another time limit, a schedule at a full hour, no `ref`, `${{ github.sha }}` in place of `git rev-parse HEAD`, and the input inside a command.

## Random Input (NFR4.12)

Three random input tests, one for each part in the requirements, 15 seconds each. Each one leaves out inputs above 1,000,000 bytes, takes the time of every single input and fails above 1 second, because Go itself does not mind a slow input. They join the list in the `random-input` job of `checks.yml`, which already prints an input that failed. That job then takes 105 seconds in place of 60.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| A module of its own for the quote check | It could not read the rules in `internal/` |
| Refusing moves to addresses inside a private network | The answer is never shown, so there is nothing to win for a site. The list of such addresses would be one more thing to keep right |
| A list of the sites that may be asked | The rules already are that list. Moves to other sites are allowed on purpose (BR2.3) and shown in the report |
