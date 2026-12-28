# Build Instructions

## Needed

| Tool | Version | For |
| --- | --- | --- |
| Go | 1.27.5, as `go.mod` names it | Everything. The program uses only the standard library, so nothing is downloaded for it |
| `bash`, `jq` | Any current one | The tests of the release steps |
| `strace`, on Linux | 6.19 on GitHub | `TestTouchesNothing` |
| `golangci-lint` | 2.16.0 | Linters |
| Node.js | 26 on GitHub | `markdownlint-cli2` 0.25.0 |

There are no settings, no services and no credentials to prepare.

## Build

```bash
CGO_ENABLED=0 go build -o takebacks ./cmd/takebacks
CGO_ENABLED=0 go build -o quotecheck ./cmd/quotecheck
```

For the four systems of a release:

```bash
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go build -o /dev/null ./cmd/takebacks
done
```

The files of a release, on Linux. The script takes the last commit, not changed files:

```bash
.github/scripts/build-release.sh v0.0.0 files
```

## Check the Build

```bash
gofmt -l .
go vet ./...
golangci-lint run ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
npx --yes markdownlint-cli2@0.25.0
./takebacks 'rm -rf build'
```

`gofmt` prints nothing, and the others report nothing. The last command prints `NO dependable way back, only a chance to recover some of it` first and ends with exit code 4. It does not delete anything.

The unpacked files of a release are checked with `.github/scripts/try-release.sh PROGRAM v0.0.0`.

## When Something Fails

| What is seen | Reason |
| --- | --- |
| `these tests need jq` | Install `jq` |
| `go: download go1.27.5` fails | An older Go has to load the version of `go.mod` once, with network |
| `build-release.sh` fails on a Mac | It needs the `tar` of Linux. Use a container with `golang:1.27.5` |
| Slow tests are skipped | They run only on Linux with `TAKEBACKS_RUNNER_TESTS=1` |

## Based On

The `code-generation-plan.md`, `unit-test-instructions.md` and `code-summary.md` of all six Units, each in `<unit>/code-generation/`.
