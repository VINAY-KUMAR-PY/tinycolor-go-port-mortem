#!/usr/bin/env sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
exec "${NODE:-node}" "$script_dir/runner.cjs" --deno "${DENO:-deno}" --go "${GO:-go}" --node "${NODE:-node}" "$@"
