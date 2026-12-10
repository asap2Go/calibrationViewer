#!/usr/bin/env bash
# Packages calibrationViewer for one system with the fyne packager and puts
# the result into dist/. The release workflow calls it for every system; by
# hand it works for the systems the machine can build for.
#
#   tools/package.sh windows|linux|macos|android|ios-simulator [version]
#
# The version defaults to the one in FyneApp.toml, the build number to 1
# (BUILD_NUMBER overrides it). A desktop target is built for the processor
# of this machine unless GOARCH names another one.
#
# Needs: Go, a C compiler, and the packager:
#   go install fyne.io/tools/cmd/fyne@v1.7.5
# and for android the NDK (ANDROID_NDK_HOME), for macos and ios Xcode.
set -euo pipefail
cd "$(dirname "$0")/.."

target=${1:?usage: tools/package.sh windows|linux|macos|android|ios-simulator [version]}
version=${2:-$(sed -n 's/^ *Version *= *"\(.*\)" *$/\1/p' FyneApp.toml)}
build=${BUILD_NUMBER:-1}
arch=$(go env GOARCH)
name=calibrationViewer
out=dist/$name-$version

# The packager counts the build number in FyneApp.toml up at every run.
# The file is put back, so that packaging leaves the repository as it was.
metadata=$(cat FyneApp.toml)
trap 'printf "%s\n" "$metadata" > FyneApp.toml' EXIT

pack() {
	fyne package --app-version "$version" --app-build "$build" "$@"
}

mkdir -p dist
case $target in
windows)
	pack --os windows --release
	# The program is one file. It may only need libraries that are part of
	# Windows, never one that would have to be shipped next to it.
	for dll in $(objdump -p $name.exe | sed -n 's/^.*DLL Name: *//p' | tr -d '\r'); do
		case $dll in
		api-ms-win-* | ext-ms-win-*) continue ;; # names Windows resolves itself
		esac
		if [ ! -f "${SYSTEMROOT:-C:/Windows}/System32/$dll" ]; then
			echo "$name.exe needs $dll, which is not part of Windows" >&2
			exit 1
		fi
	done
	mv $name.exe "$out-windows-$arch.exe"
	;;
linux)
	pack --os linux --release
	mv $name.tar.xz "$out-linux-$arch.tar.xz"
	;;
macos)
	pack --os darwin --release
	ditto -c -k --keepParent $name.app "$out-macos-$arch.zip"
	rm -rf $name.app
	;;
android)
	# Without a key store of the owner the package is signed with the debug
	# key of the packager: it installs by hand, a store does not accept it.
	pack --os android/arm64
	mv $name.apk "$out-android-arm64.apk"
	;;
ios-simulator)
	# A package for a real device needs a certificate and a provisioning
	# profile of an Apple developer account. This one only shows that the
	# program builds for iOS; it runs in the simulator of Xcode.
	pack --os iossimulator
	ditto -c -k --keepParent $name.app "$out-ios-simulator.zip"
	rm -rf $name.app
	;;
*)
	echo "unknown target: $target" >&2
	exit 2
	;;
esac
ls -l dist
