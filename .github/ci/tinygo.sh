#!/usr/bin/env bash
set -Eeuo pipefail -x

# needs "tinygo" on PATH, as in the "tianon/tinygo" image

cd "$(dirname "$(readlink -f "$BASH_SOURCE")")/../.."

# only the packages which the firmware will be built from
tinygo test ./protocol/ ./wsconn/

# one board for each kind of chip which TinyGo has Wi-Fi for; nothing is run, but it all has to compile and link
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
for target in m5stick-c xiao-esp32c3 xiao-esp32c6 xiao-esp32s3; do
	for package in protocol wsconn; do
		tinygo test -c -target "$target" -o "$tmp/test.elf" "./$package/"
	done
done
