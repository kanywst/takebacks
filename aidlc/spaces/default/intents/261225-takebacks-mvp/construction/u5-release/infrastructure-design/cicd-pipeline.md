# Pipeline: `u5-release`

Two new workflows, two scripts and a longer job in `checks.yml`. Built on `security-design.md`, on `components.md` and on C6 and C7 in `contract-summary.md`.

## The First Workflow: `release.yml`

```yaml
# Makes the draft of a release. Nothing is public after it, and there is no tag.
# docs/releasing.md has the steps before and after.
name: release

on:
  workflow_dispatch:
    inputs:
      version:
        description: The new version, such as v0.1.0
        type: string
        required: true

permissions:
  contents: read

concurrency:
  group: release
  cancel-in-progress: false

defaults:
  run:
    shell: bash

jobs:
  version:
    runs-on: ubuntu-26.04
    timeout-minutes: 5
    permissions:
      contents: write
    steps:
      - name: A new version, on main
        env:
          GH_TOKEN: ${{ github.token }}
          GH_REPO: ${{ github.repository }}
          BRANCH: ${{ github.ref }}
          VERSION: ${{ inputs.version }}
        run: |
          stop() { echo "$1"; exit 1; }
          [[ "$BRANCH" == refs/heads/main ]] || stop "this has to be started on main"
          pattern='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$'
          [[ "$VERSION" =~ $pattern ]] || stop "the version has to look like v0.1.0"
          tags=$(gh api --paginate "repos/$GH_REPO/git/matching-refs/tags/$VERSION" --jq '.[].ref')
          ! grep -Fqx "refs/tags/$VERSION" <<< "$tags" || stop "there is a tag $VERSION already"
          releases=$(gh api --paginate "repos/$GH_REPO/releases" --jq '.[].tag_name')
          ! grep -Fqx "$VERSION" <<< "$releases" || stop "there is a release or a draft $VERSION already"

  checks:
    needs: version
    uses: ./.github/workflows/checks.yml

  quotes:
    needs: version
    uses: ./.github/workflows/quote-check.yml

  build:
    needs: version
    runs-on: ubuntu-26.04
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache: false
      - name: Build twice, with the same result
        env:
          VERSION: ${{ inputs.version }}
        run: |
          .github/scripts/build-release.sh "$VERSION" files
          sleep 2
          .github/scripts/build-release.sh "$VERSION" again
          diff --recursive files again
          cat files/checksums.txt
      - name: The notes for this version
        env:
          VERSION: ${{ inputs.version }}
        run: |
          mkdir notes
          test -s "docs/releases/$VERSION.md"
          cp "docs/releases/$VERSION.md" notes/notes.md
      - uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
        with:
          name: files
          path: files/
          if-no-files-found: error
      - uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
        with:
          name: notes
          path: notes/
          if-no-files-found: error

  trial:
    needs: build
    strategy:
      fail-fast: false
      matrix:
        include:
          - os: ubuntu-26.04
            target: linux_amd64
          - os: ubuntu-26.04-arm
            target: linux_arm64
          - os: macos-26-intel
            target: darwin_amd64
          - os: macos-26
            target: darwin_arm64
    runs-on: ${{ matrix.os }}
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: files
          path: files
      - name: Try the program on its own system
        env:
          VERSION: ${{ inputs.version }}
          TARGET: ${{ matrix.target }}
        run: |
          mkdir unpacked
          tar -xzf "files/takebacks_${VERSION#v}_$TARGET.tar.gz" -C unpacked
          .github/scripts/try-release.sh unpacked/takebacks "$VERSION"

  draft:
    needs: [checks, quotes, trial]
    runs-on: ubuntu-26.04
    timeout-minutes: 5
    permissions:
      contents: write
    steps:
      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: files
          path: files
      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: notes
          path: notes
      - name: Make the draft
        env:
          GH_TOKEN: ${{ github.token }}
          GH_REPO: ${{ github.repository }}
          VERSION: ${{ inputs.version }}
          COMMIT: ${{ github.sha }}
        run: |
          kind=()
          if [[ "$VERSION" == *-* ]]; then kind=(--prerelease); fi
          gh release create "$VERSION" --draft "${kind[@]}" --target "$COMMIT" --title "$VERSION" --notes-file notes/notes.md files/*
```

## The Second Workflow: `publish.yml`

```yaml
# Publishes the draft that release.yml has made. Starting it is the go.
# When it stops halfway, use "Re-run failed jobs". docs/releasing.md says more.
name: publish

on:
  workflow_dispatch:
    inputs:
      version:
        description: The version of the draft, such as v0.1.0
        type: string
        required: true

permissions:
  contents: read

concurrency:
  group: release
  cancel-in-progress: false

defaults:
  run:
    shell: bash

jobs:
  find:
    runs-on: ubuntu-26.04
    timeout-minutes: 5
    permissions:
      contents: write
    outputs:
      started: ${{ steps.find.outputs.started }}
      number: ${{ steps.find.outputs.number }}
      commit: ${{ steps.find.outputs.commit }}
    steps:
      - name: Find the draft and its commit
        id: find
        env:
          GH_TOKEN: ${{ github.token }}
          GH_REPO: ${{ github.repository }}
          BRANCH: ${{ github.ref }}
          VERSION: ${{ inputs.version }}
        run: |
          stop() { echo "$1"; exit 1; }
          started=$(date +%s)
          [[ "$BRANCH" == refs/heads/main ]] || stop "this has to be started on main"
          pattern='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z]+(\.[0-9A-Za-z]+)*)?$'
          [[ "$VERSION" =~ $pattern ]] || stop "the version has to look like v0.1.0"
          tags=$(gh api --paginate "repos/$GH_REPO/git/matching-refs/tags/$VERSION" --jq '.[].ref')
          ! grep -Fqx "refs/tags/$VERSION" <<< "$tags" || stop "there is a tag $VERSION already"
          found=$(gh api --paginate "repos/$GH_REPO/releases" --jq '.[] | select(.tag_name == env.VERSION) | "\(.id) \(.draft) \(.target_commitish)"')
          [[ "$found" =~ ^([0-9]+)\ true\ ([0-9a-f]{40})$ ]] || stop "there is not exactly one draft $VERSION for a full commit hash: $found"
          number=${BASH_REMATCH[1]} commit=${BASH_REMATCH[2]}
          state=$(gh api "repos/$GH_REPO/compare/$commit...main" --jq .status)
          [[ "$state" == ahead || "$state" == identical ]] || stop "$commit is not on main"
          printf '%s\n' "started=$started" "number=$number" "commit=$commit" | tee -a "$GITHUB_OUTPUT"

  quotes:
    needs: find
    uses: ./.github/workflows/quote-check.yml
    with:
      ref: ${{ needs.find.outputs.commit }}

  rebuild:
    needs: find
    runs-on: ubuntu-26.04
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          ref: ${{ needs.find.outputs.commit }}
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache: false
      - name: Build the files again from the commit of the draft
        env:
          VERSION: ${{ inputs.version }}
        run: |
          .github/scripts/build-release.sh "$VERSION" files
          cat files/checksums.txt
      - uses: actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2
        with:
          name: files
          path: files/
          if-no-files-found: error

  publish:
    needs: [find, quotes, rebuild]
    runs-on: ubuntu-26.04
    timeout-minutes: 5
    permissions:
      contents: write
    steps:
      - uses: actions/download-artifact@9000827ccba6bdab643e8b6fd33ac0654aef8333 # v8.0.2
        with:
          name: files
          path: rebuilt
      - name: Publish the draft
        env:
          GH_TOKEN: ${{ github.token }}
          GH_REPO: ${{ github.repository }}
          VERSION: ${{ inputs.version }}
          STARTED: ${{ needs.find.outputs.started }}
          NUMBER: ${{ needs.find.outputs.number }}
          COMMIT: ${{ needs.find.outputs.commit }}
        run: |
          stop() { echo "$1"; exit 1; }
          look() { gh api "repos/$GH_REPO/releases/$NUMBER" --jq '"\(.draft) \(.tag_name) \(.target_commitish)"'; }
          mkdir drafted
          gh api "repos/$GH_REPO/releases/$NUMBER/assets" --jq '.[] | "\(.id) \(.name)"' | while read -r asset name; do
            gh api -H "Accept: application/octet-stream" "repos/$GH_REPO/releases/assets/$asset" > "drafted/${name//\//_}"
          done
          diff --recursive rebuilt drafted || stop "the draft has other files"
          now=$(look)
          if [[ "$now" == "false $VERSION $COMMIT" ]]; then
            echo "$VERSION is public already"
            exit 0
          fi
          [[ "$now" == "true $VERSION $COMMIT" ]] || stop "the draft has changed"
          tags=$(gh api --paginate "repos/$GH_REPO/git/matching-refs/tags/$VERSION" --jq '.[].ref')
          ! grep -Fqx "refs/tags/$VERSION" <<< "$tags" || stop "there is a tag $VERSION already"
          age=$(($(date +%s) - STARTED))
          ((age <= 86400)) || stop "the quote check is more than 24 hours old"
          gh api --method PATCH "repos/$GH_REPO/releases/$NUMBER" -F draft=false --jq .html_url

  after:
    needs: [find, publish]
    runs-on: ubuntu-26.04
    timeout-minutes: 5
    steps:
      - name: The tag is on the commit, and nothing can be changed
        env:
          GH_TOKEN: ${{ github.token }}
          GH_REPO: ${{ github.repository }}
          VERSION: ${{ inputs.version }}
          NUMBER: ${{ needs.find.outputs.number }}
          COMMIT: ${{ needs.find.outputs.commit }}
        run: |
          stop() { echo "$1"; exit 1; }
          tag=$(gh api "repos/$GH_REPO/git/ref/tags/$VERSION" --jq '"\(.object.type) \(.object.sha)"')
          [[ "$tag" == "commit $COMMIT" ]] || stop "the tag is on $tag, and not on $COMMIT"
          release=$(gh api "repos/$GH_REPO/releases/tags/$VERSION" --jq '"\(.id) \(.draft) \(.immutable)"')
          [[ "$release" == "$NUMBER false true" ]] || stop "the release is not public or not locked: $release"

  installs:
    needs: after
    strategy:
      fail-fast: false
      matrix:
        include:
          - os: ubuntu-26.04
            target: linux_amd64
          - os: macos-26
            target: darwin_arm64
    runs-on: ${{ matrix.os }}
    timeout-minutes: 10
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
          cache: false
      - name: Install both ways and compare
        env:
          VERSION: ${{ inputs.version }}
          TARGET: ${{ matrix.target }}
          ADDRESS: ${{ github.server_url }}/${{ github.repository }}/releases/download
        run: |
          mkdir download built
          archive="takebacks_${VERSION#v}_$TARGET.tar.gz"
          (
            cd download
            curl --fail --silent --show-error --location --remote-name-all "$ADDRESS/$VERSION/$archive" "$ADDRESS/$VERSION/checksums.txt"
            grep -F "  $archive" checksums.txt | shasum --algorithm 256 --check
            tar -xzf "$archive"
          )
          GOBIN="$PWD/built" go install "github.com/kanywst/takebacks/cmd/takebacks@$VERSION"
          .github/scripts/try-release.sh download/takebacks "$VERSION" | tee download.txt
          .github/scripts/try-release.sh built/takebacks "$VERSION" | tee built.txt
          diff download.txt built.txt
```

## The Scripts

`.github/scripts/build-release.sh`:

```bash
#!/usr/bin/env bash
# build-release.sh VERSION FOLDER: builds the files of a release from the commit
# that is checked out. The same commit gives the same bytes.
set -euo pipefail

[[ "$(uname)" == Linux ]] || { echo "this needs the tar of Linux" >&2; exit 1; }
version=$1
mkdir -p "$2"
result=$(cd "$2" && pwd)

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The tag exists only in this copy. Go takes the version from it.
git clone --quiet --no-tags . "$work/source"
cd "$work/source"
git tag "$version"
commit=$(git rev-parse HEAD)
time=$(git log -1 --format=%ct)

export GOENV=off CGO_ENABLED=0 GOFLAGS='' GOAMD64=v1 GOARM64=v8.0 GOEXPERIMENT='' GOWORK=off
GOTOOLCHAIN=$(sed -n 's/^toolchain //p' go.mod)
export GOTOOLCHAIN

cp LICENSE "$work/LICENSE"
cp "$(go env GOROOT)/LICENSE" "$work/LICENSE-go"

for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; do
  GOOS=${target%/*} GOARCH=${target#*/} go build -trimpath -o "$work/takebacks" ./cmd/takebacks

  facts=$(go version -m "$work/takebacks")
  for fact in $'mod\tgithub.com/kanywst/takebacks\t'"$version" "vcs.revision=$commit" "vcs.modified=false" "GOOS=${target%/*}" "GOARCH=${target#*/}"; do
    grep -qF -- "$fact" <<<"$facts" || { echo "$target does not say $fact" >&2; exit 1; }
  done

  chmod 755 "$work/takebacks"
  chmod 644 "$work/LICENSE" "$work/LICENSE-go"
  tar --create --format=ustar --mtime="@$time" --owner=0 --group=0 --numeric-owner \
    --directory="$work" takebacks LICENSE LICENSE-go |
    gzip -n -9 >"$result/takebacks_${version#v}_${target/\//_}.tar.gz"
done

cd "$result"
sha256sum -- *.tar.gz >checksums.txt
```

`.github/scripts/try-release.sh`:

```bash
#!/usr/bin/env bash
# try-release.sh PROGRAM VERSION: one command for each of the five answers. It
# prints the JSON of each, so that two programs can be compared. takebacks only
# reads these commands and never runs them.
set -euo pipefail

program=$1
version=$2

said=$("$program" --version)
[[ "$said" == "takebacks ${version#v}" ]] || { echo "--version says: $said" >&2; exit 1; }

try() {
  local command=$1 line=$2 code=$3 got=0 text
  text=$("$program" "$command") || got=$?
  if [[ "${text%%$'\n'*}" != "$line" || "$got" != "$code" ]]; then
    echo "$command: got $got ${text%%$'\n'*}, want $code $line" >&2
    exit 1
  fi
  "$program" --json "$command" || [[ $? == "$code" ]]
}

try 'gh repo archive octo/demo' 'YES no fixed end' 0
try 'aws kms schedule-key-deletion --key-id 1234 --pending-window-in-days 7' 'UNTIL 7 days after you run it' 0
try 'git reset --hard HEAD~3' 'IF you had no uncommitted changes' 3
try 'rm -rf build' 'NO dependable way back, only a chance to recover some of it' 4
# shellcheck disable=SC2016 # the variable is meant to stay as it is
try 'aws rds delete-db-instance --db-instance-identifier $DB' "DON'T KNOW \$DB has no quotes and could add options" 5
```

The build script needs the `tar` and `sha256sum` of Linux. It says so and stops on another system.

## Stages and Gates

| Stage | Gate | When it fails |
| --- | --- | --- |
| Version | New, well formed, started on `main` | Nothing was made |
| Checks, quote check, build, trials | All succeed on the commit of the run | No draft |
| Draft | The maintainer reads the notes and the list of files | The maintainer deletes it |
| The go | The maintainer starts `publish.yml` | The draft waits |
| Quote check and second build | Both succeed for the commit of the draft | The draft stays a draft |
| Publish | Same files, same commit, no tag, not older than 24 hours | The draft stays a draft |
| After | Tag, lock, two ways to install on two systems | The steps for a bad release |

## What Changes in `checks.yml`

| Part | New |
| --- | --- |
| Triggers | `workflow_call:` in addition |
| Group of parallel runs | `github.run_id` in place of `github.run_number` |
| Job `build` | One more step on Linux: both scripts with `v0.0.0`, twice in two folders, a comparison of the bytes, and the trial of the file for `linux/amd64` |

The scripts read the version `v0.0.0`, and no tag of that name ever reaches GitHub, because the job may not write.

## What the Tests of the Workflows Look At

| Part | Rule |
| --- | --- |
| The folder | It has `checks.yml`, `publish.yml`, `quote-check.yml` and `release.yml` and no other file |
| `release.yml`, `publish.yml` | Equal, line by line, to the text in the test, without the comments. An action that `checks.yml` uses too has the same hash and version there |
| Every workflow | The rules of today, with the three exceptions of `security-design.md` |
| `checks.yml` | As before, with the new trigger |
| Steps of `version`, `find`, `publish` and `after` | Run with `bash` and a stand-in for `gh`. This was tried with these texts on 2026-12-28: 33 cases gave what the design asks for |

## Tried on 2026-12-28

| What | Result |
| --- | --- |
| The build script in a Linux container, twice, in two folders and two seconds apart, once with a file in the folder that does not belong there | The same bytes for all four archives. The program says `takebacks 0.1.0`. The repository that it was started in has no tag |
| The trial script with the program of today | All five answers. With another version it stops |
| Both workflow files with `actionlint` 1.7 | No finding, except that it does not know the names of the newest runners |

What cannot be tried before the first release: the real answers of GitHub to `gh release create` and to the publishing request, the lock, and `go install` of a published version. The first release starts with `v0.1.0-rc.1` for this reason. It is a pre-release, so nobody gets it who does not ask for it by name, and it goes the whole way once.

## What the Review of the Design Left Open

| Finding | Settled |
| --- | --- |
| An existing draft has no named sample (R-01) | The test of the step `version` has it: a draft with this version stops the run |
| An empty file with notes (R-06) | `build` asks with `test -s`, which refuses a missing file and an empty one |
| Other tags in the copy | The script copies without tags. So only the tag that it sets can name the version |
| Starting again does not help when a workflow file on `main` has changed since the draft | GitHub refuses the request of `publish`, and the draft stays a draft. The maintainer deletes it and makes a new one from the new `main`. `docs/releasing.md` says so |
| Where the `retract` line is tried | On 2026-12-28, with Go 1.27.5 and a throwaway module with two versions, served from a folder through `GOPROXY=file://`. After the second version, `go list -m -versions` leaves out the bad one, and `go install …@latest` takes the good one. `go install` with the exact number of the bad one still works and says nothing. So the warning in the notes on GitHub is needed as well |

## Rollback

A published version is never taken away. A bad one is replaced as `security-design.md` says under "By Hand". A bad change of a workflow is taken back with a pull request.

## Secrets

None. Each job uses the token that GitHub gives it, and the four jobs that write have `contents: write`.

## Considered and Not Chosen

| Idea | Why not |
| --- | --- |
| Starting `release.yml` with every merge | A release needs notes and the go of the maintainer |
| Trying the archives in `checks.yml` on all four systems | The tests of the code run on two systems for each pull request already. The four trials come with every release |
| Keeping both shell texts for the version in one script | The jobs that may write do not check out the repository |
