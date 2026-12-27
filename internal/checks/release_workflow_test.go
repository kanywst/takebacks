package checks

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// releaseWorkflow and publishWorkflow are the whole workflows of a release,
// without their comments and without the versions of the actions. So no step,
// right or condition can change without a change here.
const releaseWorkflow = `name: release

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
      - uses: actions/checkout
        with:
          persist-credentials: false
      - uses: actions/setup-go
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
      - uses: actions/upload-artifact
        with:
          name: files
          path: files/
          if-no-files-found: error
      - uses: actions/upload-artifact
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
      - uses: actions/checkout
        with:
          persist-credentials: false
      - uses: actions/download-artifact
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
      - uses: actions/download-artifact
        with:
          name: files
          path: files
      - uses: actions/download-artifact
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
`

const publishWorkflow = `name: publish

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
      - uses: actions/checkout
        with:
          ref: ${{ needs.find.outputs.commit }}
          persist-credentials: false
      - uses: actions/setup-go
        with:
          go-version-file: go.mod
          cache: false
      - name: Build the files again from the commit of the draft
        env:
          VERSION: ${{ inputs.version }}
        run: |
          .github/scripts/build-release.sh "$VERSION" files
          cat files/checksums.txt
      - uses: actions/upload-artifact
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
      - uses: actions/download-artifact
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
    needs: [find, after]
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
      - uses: actions/checkout
        with:
          ref: ${{ needs.find.outputs.commit }}
          persist-credentials: false
      - uses: actions/setup-go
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
`

const (
	releaseFile = "release.yml"
	publishFile = "publish.yml"
)

// releaseFiles are the two workflows and the one with the checks, by name.
func releaseFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, name := range []string{"checks.yml", releaseFile, publishFile} {
		files[name] = read(t, ".github/workflows/"+name)
	}
	return files
}

func releaseWorkflowProblems(files map[string]string, name string) []string {
	want, other := releaseWorkflow, publishFile
	if name == publishFile {
		want, other = publishWorkflow, releaseFile
	}
	found := append(problemsOfEveryWorkflow(name, files[name]), otherText(files[name], want)...)
	// What checks.yml does not use has to be the same in the other of the two.
	inChecks := countActions(files["checks.yml"])
	for line := range strings.Lines(files[name]) {
		_, action, isAction := strings.Cut(line, "uses: ")
		action, _, _ = strings.Cut(action, "@")
		same := other
		if inChecks[action] > 0 {
			same = "checks.yml"
		}
		if isAction && !strings.HasPrefix(action, "./") && !strings.Contains(files[same], line) {
			found = append(found, "another version than in "+same+": "+strings.TrimSpace(line))
		}
	}
	return found
}

func TestTheWorkflowsOfARelease(t *testing.T) {
	files := releaseFiles(t)
	for _, name := range []string{releaseFile, publishFile} {
		for _, problem := range releaseWorkflowProblems(files, name) {
			t.Errorf("%s: %s", name, problem)
		}
	}
}

func TestABrokenReleaseIsFound(t *testing.T) {
	const (
		other    = "another text"
		noHash   = "an action without a full hash"
		upload   = "actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9 # v7.0.2"
		checkout = "actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1"
		login    = "\n        with:\n          persist-credentials: false\n"
		version  = "      - name: A new version, on main\n"
		draft    = "      - name: Make the draft\n"
		publish  = "      - name: Publish the draft\n"
		checks   = "    uses: ./.github/workflows/checks.yml\n"
		build    = "  build:\n    needs: version\n"
		start    = "  workflow_dispatch:\n"
		rebuild  = "  rebuild:\n    needs: find\n    runs-on: ubuntu-26.04\n    timeout-minutes: 10\n    steps:\n      - uses: "
		drafted  = "\n        with:\n          ref: ${{ needs.find.outputs.commit }}\n"
	)
	files := releaseFiles(t)
	for _, test := range []struct{ requirement, what, file, old, new, want string }{
		{"NFR10.8", "a start with a tag", releaseFile, start, "  push:\n    tags: [\"v*\"]\n" + start, other},
		{"NFR10.8", "publishing by the clock", publishFile, start, "  schedule:\n    - cron: \"17 4 * * 1\"\n" + start, other},
		{"NFR10.8", "a start on any branch", releaseFile, `          [[ "$BRANCH" == refs/heads/main ]] || stop "this has to be started on main"` + "\n", "", other},
		{"NFR10.8", "public at once", releaseFile, " --draft ", " ", other},
		{"NFR10.8", "a tag from the first workflow", releaseFile, draft, "      - run: gh api --method POST \"repos/$GH_REPO/git/refs\"\n" + draft, other},
		{"NFR10.8", "a call that publishes", publishFile, start, "  workflow_call:\n" + start, other},

		{"NFR10.9", "publishing without the quote check", publishFile, "needs: [find, quotes, rebuild]", "needs: [find, rebuild]", other},
		{"NFR10.9", "publishing after a failed quote check", publishFile, "    needs: [find, quotes, rebuild]\n", "    needs: [find, quotes, rebuild]\n    if: always()\n", other},
		{"NFR10.9", "a longer limit", publishFile, "86400", "864000", other},
		{"NFR10.9", "a time that is not noted before the check", publishFile, "STARTED: ${{ needs.find.outputs.started }}", "STARTED: 0", other},
		{"NFR10.9", "a quote check of another commit", publishFile, "    uses: ./.github/workflows/quote-check.yml\n    with:\n      ref: ${{ needs.find.outputs.commit }}\n", "    uses: ./.github/workflows/quote-check.yml\n", other},

		{"NFR10.10", "a draft without the checks", releaseFile, "needs: [checks, quotes, trial]", "needs: [quotes, trial]", other},
		{"NFR10.10", "a draft without the quote check", releaseFile, "needs: [checks, quotes, trial]", "needs: [checks, trial]", other},
		{"NFR10.10", "a draft without a trial", releaseFile, "needs: [checks, quotes, trial]", "needs: [checks, quotes, build]", other},
		{"NFR10.10", "a trial on fewer systems", releaseFile, "          - os: macos-26-intel\n            target: darwin_amd64\n", "", other},
		{"NFR10.10", "a trial that may fail", releaseFile, "    runs-on: ${{ matrix.os }}\n", "    runs-on: ${{ matrix.os }}\n    continue-on-error: true\n", "the word continue-on-error"},

		{"NFR10.13", "the right to write for all jobs", releaseFile, "permissions:\n  contents: read\n", "permissions:\n  contents: write\n", "other permissions"},
		{"NFR10.13", "the right to write for a job that runs our code", releaseFile, build, build + "    permissions:\n      contents: write\n", "other permissions"},
		{"NFR10.13", "one more right", publishFile, "      contents: write\n    outputs:\n", "      contents: write\n      packages: write\n    outputs:\n", "other permissions"},
		{"NFR10.13", "our code next to the right to write", releaseFile, version, "      - uses: " + checkout + login + version, "version may write and uses actions/checkout"},
		{"NFR10.13", "one more action next to the right to write", publishFile, publish, "      - uses: " + upload + "\n" + publish, "publish may write and uses actions/upload-artifact"},
		{"NFR10.13", "our script next to the right to write", publishFile, publish, "      - run: .github/scripts/try-release.sh\n" + publish, "publish may write and runs our code"},
		{"NFR10.13", "a secret", releaseFile, "          COMMIT: ${{ github.sha }}\n", "          COMMIT: ${{ github.sha }}\n          KEY: ${{ secrets.KEY }}\n", "the word secrets"},
		{"NFR10.13", "secrets for the checks", releaseFile, checks, checks + "    secrets: inherit\n", "the word secrets"},

		{"NFR10.14", "the version inside a command", releaseFile, `          test -s "docs/releases/$VERSION.md"`, `          test -s "docs/releases/${{ inputs.version }}.md"`, "a value inside a command"},
		{"NFR10.14", "the version inside a command of one line", publishFile, publish, "      - run: echo ${{ inputs.version }}\n" + publish, "a value inside a command"},
		{"NFR10.14", "a version that nobody looks at", publishFile, `          [[ "$VERSION" =~ $pattern ]] || stop "the version has to look like v0.1.0"` + "\n", "", other},
		{"NFR10.14", "jobs that do not wait for the look at the version", releaseFile, build, "  build:\n", other},

		{"NFR10.15", "a version instead of a hash", publishFile, upload, "actions/upload-artifact@v7.0.2", noHash},
		{"NFR10.15", "another hash than in checks.yml", publishFile, rebuild + checkout, rebuild + "actions/checkout@0000000000000000000000000000000000000000 # v7.0.1", "another version than in checks.yml"},
		{"NFR10.15", "another hash than in the other workflow", publishFile, upload, "actions/upload-artifact@0000000000000000000000000000000000000000 # v7.0.2", "another version than in release.yml"},
		{"NFR10.15", "the checks of another commit", releaseFile, checks, "    uses: kanywst/takebacks/.github/workflows/checks.yml@main\n", noHash},
		{"NFR10.15", "another workflow of our own", releaseFile, checks, "    uses: ./.github/workflows/publish.yml\n", noHash},

		{"NFR10.17", "a branch as the target", releaseFile, `--target "$COMMIT"`, "--target main", other},
		{"NFR10.17", "a commit that nobody looks for on main", publishFile, `          [[ "$state" == ahead || "$state" == identical ]] || stop "$commit is not on main"` + "\n", "", other},
		{"NFR10.17", "a second build of another commit", publishFile, rebuild + checkout + drafted, rebuild + checkout + "\n        with:\n", other},
		{"NFR10.17", "a tag that nobody reads back", publishFile, "    needs: [find, after]\n", "    needs: [find, publish]\n", other},

		{"", "a job without a time limit", publishFile, "    needs: [find, publish]\n    runs-on: ubuntu-26.04\n    timeout-minutes: 5\n", "    needs: [find, publish]\n    runs-on: ubuntu-26.04\n", "after has no time limit"},
		{"", "a login that stays", releaseFile, checkout + login + "      - uses: actions/download-artifact", checkout + "\n      - uses: actions/download-artifact", "a checkout that keeps its login"},
	} {
		if strings.Count(files[test.file], test.old) != 1 {
			t.Errorf("%s %s: %q is not once in the file", test.requirement, test.what, test.old)
			continue
		}
		broken := releaseFiles(t)
		broken[test.file] = strings.Replace(broken[test.file], test.old, test.new, 1)
		found := releaseWorkflowProblems(broken, test.file)
		if !slices.ContainsFunc(found, func(problem string) bool { return strings.Contains(problem, test.want) }) {
			t.Errorf("%s %s: got %q, want %q", test.requirement, test.what, found, test.want)
		}
	}
}

// The steps that ask GitHub or change something there.
const (
	versionStep = "A new version, on main"
	draftStep   = "Make the draft"
	findStep    = "Find the draft and its commit"
	publishStep = "Publish the draft"
	afterStep   = "The tag is on the commit, and nothing can be changed"
)

var fileOfStep = map[string]string{
	versionStep: releaseFile, draftStep: releaseFile,
	findStep: publishFile, publishStep: publishFile, afterStep: publishFile,
}

// commandsOf takes the shell text of a step out of the file.
func commandsOf(t *testing.T, step string) string {
	t.Helper()
	_, rest, found := strings.Cut(read(t, ".github/workflows/"+fileOfStep[step]), "      - name: "+step+"\n")
	if !found {
		t.Fatalf("there is no step %q", step)
	}
	lines := block(rest, "        run: |")
	for i, line := range lines {
		lines[i] = strings.TrimPrefix(line, "          ")
	}
	return strings.Join(lines, "\n") + "\n"
}

const (
	noAnswerAtAll = "(no answer)"
	started       = "1000000000"
	tagsFile      = "GET git_matching-refs_tags_v0.1.0"
	assetsFile    = "GET releases_7_assets"
)

var (
	commit      = strings.Repeat("a", 40)
	otherCommit = strings.Repeat("b", 40)
	compareFile = "GET compare_" + commit + "...main"
	twoAssets   = `[{"id":1,"name":"a.tar.gz"},{"id":2,"name":"checksums.txt"}]`
)

func release(draft, target, locked string) string {
	return `{"id":7,"tag_name":"v0.1.0","draft":` + draft + `,"target_commitish":"` + target + `","immutable":` + locked + `}`
}

// stepCase is one run of a step. Without changes, the step ends well.
type stepCase struct {
	what, step string
	set        map[string]string // variables
	answers    map[string]string // of GitHub, by the name of the file for the stand-in
	want       string            // what it says when it stops. Empty when it ends well
	asked      string            // a part of what it asks GitHub
	notAsked   string            // a part of what it does not ask
}

func (c stepCase) run(t *testing.T) {
	t.Helper()
	folder, answers := t.TempDir(), t.TempDir()
	write := func(name, content string) {
		if err := os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	given := map[string]string{
		tagsFile:                   "[]",
		"GET releases":             "[" + release("true", commit, "false") + "]",
		compareFile:                `{"status":"ahead"}`,
		"GET releases_7":           release("true", commit, "false"),
		assetsFile:                 twoAssets,
		"GET releases_assets_1":    "one",
		"GET releases_assets_2":    "sums",
		"PATCH releases_7":         `{"html_url":"https://example.com/v0.1.0"}`,
		"GET git_ref_tags_v0.1.0":  `{"object":{"type":"commit","sha":"` + commit + `"}}`,
		"GET releases_tags_v0.1.0": release("false", commit, "true"),
	}
	if c.step == versionStep {
		given["GET releases"] = "[]"
	}
	for name, content := range c.answers {
		given[name] = content
	}
	for name, content := range given {
		if content != noAnswerAtAll {
			write(filepath.Join(answers, name), content)
		}
	}
	for _, name := range []string{"rebuilt", "files"} {
		write(filepath.Join(folder, name, "a.tar.gz"), "one")
		write(filepath.Join(folder, name, "checksums.txt"), "sums")
	}

	variables := map[string]string{
		"BRANCH": "refs/heads/main", "VERSION": "v0.1.0", "NUMBER": "7", "COMMIT": commit, "STARTED": started, "NOW": started,
		"GH_REPO": "octo/demo", "GH_TOKEN": "none", "GITHUB_OUTPUT": filepath.Join(folder, "output"),
		"ANSWERS": answers, "PATH": searchPath(t),
	}
	for name, value := range c.set {
		variables[name] = value
	}
	// The clock stands still.
	script := filepath.Join(folder, "step.sh")
	write(script, "date() { echo \"$NOW\"; }\n"+commandsOf(t, c.step))
	command := exec.Command("/bin/bash", "--noprofile", "--norc", "-eo", "pipefail", script)
	command.Dir = folder
	for name, value := range variables {
		command.Env = append(command.Env, name+"="+value)
	}
	output, err := command.CombinedOutput()
	if (err == nil) != (c.want == "") || !strings.Contains(string(output), c.want) {
		t.Errorf("got %v %q, want %q", err, output, c.want)
	}

	asked, err := os.ReadFile(filepath.Join(answers, "asked"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if !strings.Contains(string(asked), c.asked) {
		t.Errorf("it did not ask for %q:\n%s", c.asked, asked)
	}
	changes := strings.Count(string(asked), "--method") + strings.Count(string(asked), "release create")
	if wanted := c.want == "" && c.notAsked == "" && (c.step == publishStep || c.step == draftStep); wanted != (changes == 1) || changes > 1 {
		t.Errorf("%d changes on GitHub:\n%s", changes, asked)
	}
	if c.notAsked != "" && strings.Contains(string(asked), c.notAsked) {
		t.Errorf("it asked for %q:\n%s", c.notAsked, asked)
	}
	if c.step == findStep && c.want == "" {
		passedOn, err := os.ReadFile(filepath.Join(folder, "output"))
		if want := "started=" + started + "\nnumber=7\ncommit=" + commit + "\n"; err != nil || string(passedOn) != want {
			t.Errorf("it passes on %q %v, want %q", passedOn, err, want)
		}
	}
}

// searchPath starts with the stand-in, so that no test can reach the real gh.
func searchPath(t *testing.T) string {
	t.Helper()
	standIn, err := filepath.Abs("testdata/gh")
	if err != nil {
		t.Fatal(err)
	}
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Fatalf("these tests need jq: %v", err)
	}
	return strings.Join([]string{standIn, filepath.Dir(jq), "/usr/bin", "/bin"}, ":")
}

func TestTheStepsOfARelease(t *testing.T) {
	cases := []stepCase{
		{what: "a new version", step: versionStep, asked: "releases"},
		{what: "a trial release next to it", step: versionStep, answers: map[string]string{tagsFile: `[{"ref":"refs/tags/v0.1.0-rc.1"}]`}},
		{what: "a trial release", step: versionStep, set: map[string]string{"VERSION": "v0.1.0-rc.1"}, answers: map[string]string{tagsFile + "-rc.1": "[]"}},
		{what: "a tag", step: versionStep, answers: map[string]string{tagsFile: `[{"ref":"refs/tags/v0.1.0"}]`}, want: "there is a tag v0.1.0 already"},
		{what: "a tag on the second page", step: versionStep, answers: map[string]string{tagsFile: `[{"ref":"refs/tags/v0.1.0-rc.1"}] [{"ref":"refs/tags/v0.1.0"}]`}, want: "there is a tag v0.1.0 already"},
		{what: "a draft", step: versionStep, answers: map[string]string{"GET releases": "[" + release("true", commit, "false") + "]"}, want: "there is a release or a draft v0.1.0 already"},
		{what: "no answer about tags", step: versionStep, answers: map[string]string{tagsFile: noAnswerAtAll}, want: "no answer for GET git/matching-refs"},
		{what: "no answer about releases", step: versionStep, answers: map[string]string{"GET releases": noAnswerAtAll}, want: "no answer for GET releases"},

		{what: "a draft", step: draftStep, asked: "release create v0.1.0 --draft --target " + commit + " --title v0.1.0 --notes-file notes/notes.md files/a.tar.gz files/checksums.txt"},
		{what: "a draft of a trial release", step: draftStep, set: map[string]string{"VERSION": "v0.1.0-rc.1"}, asked: "release create v0.1.0-rc.1 --draft --prerelease --target " + commit},

		{what: "one draft", step: findStep},
		{what: "a draft on the second page", step: findStep, answers: map[string]string{"GET releases": "[] [" + release("true", commit, "false") + "]"}},
		{what: "a draft of the newest commit", step: findStep, answers: map[string]string{compareFile: `{"status":"identical"}`}},
		{what: "no draft", step: findStep, answers: map[string]string{"GET releases": "[]"}, want: "there is not exactly one draft"},
		{what: "two drafts", step: findStep, answers: map[string]string{"GET releases": "[" + release("true", commit, "false") + "," + release("true", commit, "false") + "]"}, want: "there is not exactly one draft"},
		{what: "a branch as the target", step: findStep, answers: map[string]string{"GET releases": "[" + release("true", "main", "false") + "]"}, want: "there is not exactly one draft"},
		{what: "a public release", step: findStep, answers: map[string]string{"GET releases": "[" + release("false", commit, "true") + "]"}, want: "there is not exactly one draft"},
		{what: "a commit that is not on main", step: findStep, answers: map[string]string{compareFile: `{"status":"diverged"}`}, want: "is not on main"},
		{what: "a commit ahead of main", step: findStep, answers: map[string]string{compareFile: `{"status":"behind"}`}, want: "is not on main"},
		{what: "a tag", step: findStep, answers: map[string]string{tagsFile: `[{"ref":"refs/tags/v0.1.0"}]`}, want: "there is a tag v0.1.0 already"},
		{what: "no answer about tags", step: findStep, answers: map[string]string{tagsFile: noAnswerAtAll}, want: "no answer for GET git/matching-refs"},
		{what: "no answer about the commit", step: findStep, answers: map[string]string{compareFile: noAnswerAtAll}, want: "no answer for GET compare"},

		{what: "the draft", step: publishStep, asked: "api --method PATCH repos/octo/demo/releases/7 -F draft=false"},
		{what: "a missing file", step: publishStep, answers: map[string]string{assetsFile: `[{"id":1,"name":"a.tar.gz"}]`}, want: "the draft has other files"},
		{what: "one more file", step: publishStep, answers: map[string]string{assetsFile: strings.Replace(twoAssets, "]", `,{"id":2,"name":"more"}]`, 1)}, want: "the draft has other files"},
		{what: "a changed archive that would also replace the rebuilt one", step: publishStep, answers: map[string]string{assetsFile: strings.Replace(twoAssets, "]", `,{"id":1,"name":"../rebuilt/a.tar.gz"}]`, 1), "GET releases_assets_1": "two"}, want: "the draft has other files"},
		{what: "a changed byte", step: publishStep, answers: map[string]string{"GET releases_assets_1": "onE"}, want: "the draft has other files"},
		{what: "a changed archive with a list that fits", step: publishStep, answers: map[string]string{"GET releases_assets_1": "two", "GET releases_assets_2": "sums of two"}, want: "the draft has other files"},
		{what: "a file that does not come", step: publishStep, answers: map[string]string{"GET releases_assets_2": noAnswerAtAll}, want: "no answer for GET releases/assets/2"},
		{what: "a draft that does not come", step: publishStep, answers: map[string]string{"GET releases_7": noAnswerAtAll}, want: "no answer for GET releases/7"},
		{what: "another target since then", step: publishStep, answers: map[string]string{"GET releases_7": release("true", otherCommit, "false")}, want: "the draft has changed"},
		{what: "another version since then", step: publishStep, answers: map[string]string{"GET releases_7": strings.Replace(release("true", commit, "false"), "v0.1.0", "v0.2.0", 1)}, want: "the draft has changed"},
		{what: "a tag since then", step: publishStep, answers: map[string]string{tagsFile: `[{"ref":"refs/tags/v0.1.0"}]`}, want: "there is a tag v0.1.0 already"},
		{what: "no answer about tags", step: publishStep, answers: map[string]string{tagsFile: noAnswerAtAll}, want: "no answer for GET git/matching-refs"},
		{what: "23 hours 59 minutes", step: publishStep, set: map[string]string{"NOW": "1000086340"}},
		{what: "24 hours", step: publishStep, set: map[string]string{"NOW": "1000086400"}},
		{what: "24 hours and 1 second", step: publishStep, set: map[string]string{"NOW": "1000086401"}, want: "the quote check is more than 24 hours old"},
		{what: "public already, two days later", step: publishStep, set: map[string]string{"NOW": "1000172800"}, answers: map[string]string{"GET releases_7": release("false", commit, "true")}, notAsked: "PATCH"},
		{what: "public already, with other files", step: publishStep, answers: map[string]string{"GET releases_7": release("false", commit, "true"), "GET releases_assets_1": "two"}, want: "the draft has other files"},

		{what: "all in order", step: afterStep},
		{what: "a tag on another commit", step: afterStep, answers: map[string]string{"GET git_ref_tags_v0.1.0": `{"object":{"type":"commit","sha":"` + otherCommit + `"}}`}, want: "the tag is on commit " + otherCommit},
		{what: "a tag of another kind", step: afterStep, answers: map[string]string{"GET git_ref_tags_v0.1.0": `{"object":{"type":"tag","sha":"` + commit + `"}}`}, want: "the tag is on tag"},
		{what: "a release that is not locked", step: afterStep, answers: map[string]string{"GET releases_tags_v0.1.0": release("false", commit, "false")}, want: "not public or not locked"},
		{what: "another release", step: afterStep, answers: map[string]string{"GET releases_tags_v0.1.0": strings.Replace(release("false", commit, "true"), `"id":7`, `"id":8`, 1)}, want: "not public or not locked"},
		{what: "no answer about the tag", step: afterStep, answers: map[string]string{"GET git_ref_tags_v0.1.0": noAnswerAtAll}, want: "no answer for GET git/ref"},
	}
	for _, step := range []string{versionStep, findStep} {
		cases = append(cases, stepCase{what: "another branch", step: step, set: map[string]string{"BRANCH": "refs/heads/next"}, want: "this has to be started on main", notAsked: "api"})
		for _, version := range []string{"", "v1", "1.0.0", "v01.0.0", "v1.0.0;id", "v1.0.0+x", "v0.1.0\nx"} {
			cases = append(cases, stepCase{
				what: "the version " + version, step: step, set: map[string]string{"VERSION": version},
				want: "the version has to look like v0.1.0", notAsked: "api",
			})
		}
	}
	for _, test := range cases {
		t.Run(test.step+"/"+test.what, func(t *testing.T) {
			t.Parallel()
			test.run(t)
		})
	}
}
