#!/usr/bin/env bash
# Runs a command in a Linux container, for a machine that is not Linux.
# Without a command it packages the program for Linux into dist/.
#
#   tools/in-linux.sh                  the package for Linux
#   tools/in-linux.sh go test ./...    the tests on Linux
#
# Needs Docker. The container is the Linux image of fyne-cross (about 4 GB
# at the first use), for an x86-64 machine. It gets the folder above the
# repository, because the Go workspace joins calibrationViewer and
# ../calibrationReader, and the module cache of this machine: nothing is
# downloaded during the build. What Go compiled stays in the volume
# calibrationviewer-gocache for the next run.
#
# The release workflow does not use this: it builds on an older Ubuntu, so
# that the program starts on older systems too.
set -euo pipefail
cd "$(dirname "$0")/.."
[ $# -gt 0 ] || set -- tools/package.sh linux

# Docker for Windows wants Windows paths, and Git Bash must leave the paths
# inside the container alone.
native() {
	if command -v cygpath >/dev/null; then cygpath -m "$1"; else printf '%s' "$1"; fi
}
export MSYS_NO_PATHCONV=1

# The image compiles C with zig, which links against the C library version
# its target names. The libraries of the image need the version of the
# image itself, so that one is asked for; an older default does not link.
# shellcheck disable=SC2016 # the script is for the shell in the container
docker run --rm \
	-v "$(native "$(cd .. && pwd)"):/work" \
	-v "$(native "$(go env GOMODCACHE)"):/go/pkg/mod" \
	-v calibrationviewer-gocache:/root/.cache/go-build \
	-w "/work/$(basename "$PWD")" \
	-e GOPROXY=off -e GOFLAGS=-buildvcs=false -e CGO_ENABLED=1 \
	fyneio/fyne-cross-images:linux sh -c '
		libc=$(ldd --version | sed -n "1s/.* //p")
		libraries="-isystem /usr/include -L/usr/lib/x86_64-linux-gnu"
		export CC="zig cc -target x86_64-linux-gnu.$libc $libraries"
		export CXX="zig c++ -target x86_64-linux-gnu.$libc $libraries"
		exec "$@"' sh "$@"
