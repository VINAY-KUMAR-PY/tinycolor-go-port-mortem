#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
manifest="${1:-$repo_root/differential/reference_manifest.json}"
destination_directory="${2:-$repo_root/.cache/reference}"

read_manifest() {
  node -e 'const m=require(process.argv[1]); process.stdout.write(String(m[process.argv[2]]));' "$manifest" "$1"
}

commit="$(read_manifest commit)"
expected_hash="$(read_manifest sha256)"
expected_size="$(read_manifest size)"
raw_url="$(read_manifest rawUrl)"
local_snapshot="$(read_manifest localSnapshot)"
source="$repo_root/$local_snapshot"
destination="$destination_directory/tinycolor-$commit.js"

is_pinned_reference() {
  local candidate="$1"
  [[ -f "$candidate" ]] || return 1
  [[ "$(wc -c < "$candidate" | tr -d ' ')" == "$expected_size" ]] || return 1
  [[ "$(sha256sum "$candidate" | awk '{print $1}')" == "$expected_hash" ]]
}

mkdir -p "$destination_directory"
if is_pinned_reference "$destination"; then
  printf '%s\n' "$destination"
  exit 0
fi

temporary="$(mktemp "$destination_directory/reference.XXXXXXXX.tmp")"
trap 'rm -f "$temporary"' EXIT
if is_pinned_reference "$source"; then
  cp "$source" "$temporary"
else
  curl --fail --location --silent --show-error "$raw_url" --output "$temporary"
fi

if ! is_pinned_reference "$temporary"; then
  printf '%s\n' 'Pinned TinyColor reference failed SHA-256 or size verification.' >&2
  exit 1
fi
mv "$temporary" "$destination"
trap - EXIT
printf '%s\n' "$destination"
