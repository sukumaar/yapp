#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd -P)
# Load only the version check, without running the interactive installer.
source <(sed -n '/^version_satisfies() {$/,/^}$/p' "$ROOT/scripts/install.sh")
required_major=1 required_minor=27 required_patch=5

for version in 1.27.5 go1.27.5 go1.27.6 go1.28.0; do
	if ! version_satisfies "$version"; then
		printf 'Rejected supported Go version: %s\n' "$version" >&2
		exit 1
	fi
done
for version in go1.26.12 go1.27.0 go1.27.4 go1.27.5rc1 go1.28.0beta1 go1.28rc1 go1.27.5-custom devel ''; do
	if version_satisfies "$version"; then
		printf 'Accepted unsupported Go version: %s\n' "$version" >&2
		exit 1
	fi
done
printf 'Installer version checks passed.\n'
