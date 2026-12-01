#!/bin/sh
# Builds the release binaries and their SHA256SUMS into dist/ (design §3).
set -eu
cd "$(git -C "$(dirname -- "$0")" rev-parse --show-toplevel)" # an absolute path: CDPATH does not apply
if [ -e dist ]; then
	echo "release-build: dist/ already exists; remove it to build again" >&2
	exit 1
fi
mkdir dist
for target in darwin/amd64 darwin/arm64 linux/amd64 linux/arm64; do
	os=${target%/*} arch=${target#*/}
	GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -o "dist/assay-harness_${os}_${arch}" ./cmd/assay-harness
done
cd dist && sha256sum assay-harness_* >SHA256SUMS && cat SHA256SUMS
