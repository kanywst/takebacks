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
[[ -n "$GOTOOLCHAIN" ]] || { echo "go.mod names no toolchain" >&2; exit 1; }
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
