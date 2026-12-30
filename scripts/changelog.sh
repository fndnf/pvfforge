#!/usr/bin/env bash
# Prints the section of CHANGELOG.md for a version, without its heading.
set -euo pipefail

VERSION="${1:?usage: changelog.sh <version>}"
FILE="$(dirname "${BASH_SOURCE[0]}")/../CHANGELOG.md"

NOTES="$(awk -v v="$VERSION" '
  /^## / { on = ($2 == v); next }
  /^更早的版本见/ { on = 0 }
  on
' "$FILE")"
if [ -z "${NOTES//[[:space:]]/}" ]; then
  echo "CHANGELOG.md has no section for $VERSION" >&2
  exit 1
fi
printf '%s\n' "$NOTES"
