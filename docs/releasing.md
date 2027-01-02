# Releasing

What the maintainer does by hand for a release, in order. The commands run in a clone of this repository, on an up-to-date `main`. Each step says what has to be seen before the next one.

Never push a tag by hand, and never publish a draft on GitHub's web page. Both would go around the last quote check. `publish.yml` makes the tag.

A trial release has a suffix, such as `v0.1.0-rc.1`. It goes the same way, and GitHub does not offer it as the newest one. The very first release is `v0.1.0-rc.1`.

## Once, Before the First Release

Switch on release immutability. After that, nobody can change the files or the tag of a version that is published later, and nobody can unlock one.

```bash
gh api --method PUT repos/kanywst/takebacks/immutable-releases
gh api repos/kanywst/takebacks/immutable-releases --jq .enabled
```

It has to print `true`.

## 1. Look at the Quotes

GitHub switches off a schedule after 60 days without activity in the repository. So look at it first:

```bash
gh workflow list --all
```

`quote-check` has to be `active`. If it is not, run `gh workflow enable quote-check.yml`. Then run the check:

```bash
go run ./cmd/quotecheck
```

It has to end with exit code 0, with every quote found. When a quote is missing, correct its rule first. A line that begins with `moved:` names a page with a new address. Put that address into the rule and into `docs/sources.md`.

## 2. Prepare the Pull Request

Name the version. It follows [semantic versioning](https://semver.org/). The commands below use this variable:

```bash
version=v0.1.0
```

The pull request holds:

1. **The dates of the quotes.** The check in step 1 has just found every quote, so give them its day. The dates stand in `internal/rules/shipped.go`, in the function `onDecember30`. Give it the new date and a name after the new day, in every rule that calls it. Do not change `december27()` below them. It is the day in `ReadOn`, on which a person read a page, and a passing check says nothing about that. The same holds for the days in `Tried`. The tests name the dates that they expect, and they have to be changed too.
2. **The notes**, in `docs/releases/$version.md`. They say what changes for the person who uses takebacks. They name every change that can break a script, such as a higher `format` in the JSON.
3. **Only for `v0.1.0`:** take out the paragraph that begins with "There is no finished version yet", in `README.md`. It stays for the trial releases before.

Merge it when its checks have passed.

## 3. Make the Draft

```bash
gh workflow run release.yml --ref main --raw-field version="$version"
gh run list --workflow release.yml --limit 1
gh run watch --exit-status NUMBER
```

`NUMBER` is the ID in the list. All jobs have to be green. The run has then checked the commit and the quotes, built the files twice, tried each on its own system and made the draft. Nothing is public yet.

## 4. Read the Draft

```bash
gh release view "$version" --json isDraft,isPrerelease,targetCommitish,assets --jq '.isDraft, .isPrerelease, .targetCommitish, .assets[].name'
gh release view "$version"
git ls-remote --tags origin "$version"
```

What has to be seen:

- `true` for the draft. After it, `true` for a trial release and `false` for every other one.
- The full hash of the commit that you want to release.
- Four archives and `checksums.txt`, and nothing else.
- The notes, as you want people to read them.
- No tag. The last command prints nothing.

When something is wrong, delete the draft with `gh release delete "$version"`, correct it in a pull request and go back to step 3.

## 5. Publish

Starting this workflow is the go. Nothing asks again.

```bash
gh workflow run publish.yml --ref main --raw-field version="$version"
gh run list --workflow publish.yml --limit 1
gh run watch --exit-status NUMBER
```

All jobs have to be green. The run looks up every quote again, builds the files again, compares them with the draft and publishes it. After that it looks at the tag and the lock, and installs the version in both ways on Linux and macOS.

## 6. Look at the Result

```bash
gh release view "$version" --json isDraft,isImmutable,url --jq '.isDraft, .isImmutable, .url'
```

It prints `false`, `true` and the address. The page there has the notes and the five files. Follow the install steps in the README once on your own computer. `takebacks --version` has to show the new version.

## 7. Update the Homebrew Tap

Not for a trial release. In [kanywst/homebrew-tap](https://github.com/kanywst/homebrew-tap), change the version, the four addresses and the four hashes in `Formula/takebacks.rb`, and open a pull request. The hashes are in the release:

```bash
gh release download "$version" --pattern checksums.txt --output -
```

After the merge, `brew update && brew upgrade takebacks && takebacks --version` has to show the new version.

## When a Run Stops

"Repeat the failed jobs" means the button "Re-run failed jobs" on the page of the run, or `gh run rerun NUMBER --failed`.

| Where it stops | What is true | What to do |
| --- | --- | --- |
| `release.yml`, before `draft` | Nothing was made | Remove the reason and do step 3 again |
| `release.yml`, in `draft` | There may be a draft without all files | Do not repeat the job. Delete the draft if there is one, and do step 3 again |
| `publish.yml`, in `find` | The draft is as before | Read what the step says. Do step 5 again when the reason is gone |
| `publish.yml`, in `quotes`, a page was not read | The draft is as before | Do step 5 again later |
| `publish.yml`, in `quotes`, a quote is missing | The draft is as before | Delete the draft, correct the rule and begin at step 1 |
| `publish.yml`, in `rebuild`, or "the draft has other files" | The draft is as before, but its files are not what the commit gives now | Delete the draft and do step 3 again |
| `publish.yml`, in `publish`, GitHub refuses because a workflow file has changed | The draft is as before. `main` has another workflow file than the commit of the draft | Delete the draft and do step 3 again |
| `publish.yml`, in `publish`, for another reason | The draft is as before, or the version is public. Look with `gh release view "$version" --json isDraft` | Within 24 hours, repeat the failed jobs. When the version is public already, this publishes nothing and goes on with the next jobs. Later than that, do step 5 again if it is still a draft. If it is public, repeating works for 30 days after the start of the run. After that, do step 6 by hand |
| `publish.yml`, in `after` or `installs` | The version is public | Repeat the failed jobs. Go's module proxy may need some minutes to know a new version. When it stays red, replace the release as below |

## Replace a Bad Release

A rule that promises too much is fixed and released before any other work. The bad version is never deleted, and its tag is never moved or used again. Here `v0.1.0` is the bad one and `v0.1.1` the new one.

1. Make one pull request with the fix, the notes for the new version and this in `go.mod`:

   ```text
   // The answer for "aws s3 rm" promised too much.
   retract v0.1.0
   ```

2. Release the new version first, with steps 1 to 6. Go sees the `retract` line only when a higher version with it is out.
3. Mark the bad one. Its title and notes can still be changed. The new notes say at the top why nobody should use it, and name the new version:

   ```bash
   gh release edit v0.1.0 --title "Do not use: v0.1.0" --notes "Do not use this version. Its answer for aws s3 rm promised too much. Use v0.1.1."
   ```

4. Look at both places:

   ```bash
   gh release view v0.1.0
   go list -m -versions github.com/kanywst/takebacks
   ```

   The title begins with "Do not use". The list has the new version and not the bad one. It can take some minutes until the module proxy knows it.

`go install` with the exact number of the bad version still works and gives no warning. So the mark on GitHub is needed as well.
