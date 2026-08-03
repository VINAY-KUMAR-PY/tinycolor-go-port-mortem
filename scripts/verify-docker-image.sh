#!/usr/bin/env sh
set -eu

# This script is the single source of truth for CI and local production-image verification.
repository=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
image_reference=${TINYCOLOR_DOCKER_IMAGE:-tinycolor-production:evidence}
evidence_directory=${TINYCOLOR_DOCKER_EVIDENCE_DIR:-}
temporary_directory=$(mktemp -d "${TMPDIR:-/tmp}/tinycolor-docker-evidence.XXXXXX")
container=

cleanup() {
  if [ -n "$container" ]; then
    docker rm -f "$container" >/dev/null 2>&1 || true
  fi
  rm -rf -- "$temporary_directory"
}
trap cleanup EXIT HUP INT TERM

for command_name in awk cp docker git grep mkdir mktemp sha256sum tar tr wc; do
  if ! command -v "$command_name" >/dev/null 2>&1; then
    printf 'required command not found: %s\n' "$command_name" >&2
    exit 1
  fi
done

case "$image_reference" in
  *[!A-Za-z0-9._/:@-]*|'')
    printf 'unsafe Docker image reference: %s\n' "$image_reference" >&2
    exit 1
    ;;
esac

source_commit=$(git -C "$repository" rev-parse HEAD)
if ! printf '%s\n' "$source_commit" | grep -Eq '^[0-9a-f]{40}$'; then
  printf 'unexpected Git commit: %s\n' "$source_commit" >&2
  exit 1
fi

docker info >/dev/null
docker build --pull -t "$image_reference" "$repository" >&2

smoke_response=$(printf '%s\n' '{"op":"inspect","input":"#ff000080"}' | docker run --rm -i "$image_reference")
printf '%s\n' "$smoke_response" >&2
printf '%s\n' "$smoke_response" | grep -F '"valid":true' >/dev/null
printf '%s\n' "$smoke_response" | grep -F '"hex8":"ff000080"' >/dev/null

docker_inspect_size_bytes=$(docker image inspect "$image_reference" --format '{{.Size}}')
image_id=$(docker image inspect "$image_reference" --format '{{.Id}}')
image_sha256=${image_id#sha256:}
image_platform=$(docker image inspect "$image_reference" --format '{{.Os}}/{{.Architecture}}')

container=$(docker create "$image_reference")
docker export "$container" > "$temporary_directory/production-container.tar"
tar -tf "$temporary_directory/production-container.tar" > "$temporary_directory/production-container-contents.txt"
grep -Ev '^(\.dockerenv|dev(/.*)?|etc/|etc/(hostname|hosts|mtab|resolv\.conf)|proc(/.*)?|sys(/.*)?)$' \
  "$temporary_directory/production-container-contents.txt" > "$temporary_directory/production-image-contents.txt"
test "$(wc -l < "$temporary_directory/production-image-contents.txt")" -eq 1
grep -Fx 'tinycolor' "$temporary_directory/production-image-contents.txt" >/dev/null
image_size_bytes=$(tar -xOf "$temporary_directory/production-container.tar" tinycolor | wc -c | tr -d ' ')

for forbidden in /bin/sh /bin/node /usr/local/bin/node /deno /usr/local/bin/deno /sbin/apk /usr/bin/apt /usr/bin/apt-get /usr/bin/npm; do
  if MSYS_NO_PATHCONV=1 docker run --rm --entrypoint "$forbidden" "$image_reference" --version >/dev/null 2>&1; then
    printf 'forbidden runtime present: %s\n' "$forbidden" >&2
    exit 1
  fi
done
if grep -Ei '\.(js|mjs|cjs)$|tinycolor\.js|original-bridge' "$temporary_directory/production-image-contents.txt"; then
  printf 'JavaScript/reference test content found in production image\n' >&2
  exit 1
fi

docker image save "$image_reference" --output "$temporary_directory/production-image-archive.tar"
archive_size_bytes=$(wc -c < "$temporary_directory/production-image-archive.tar" | tr -d ' ')
archive_sha256=$(sha256sum "$temporary_directory/production-image-archive.tar" | awk '{print $1}')

if ! printf '%s\n' "$image_id" | grep -Eq '^sha256:[0-9a-f]{64}$'; then
  printf 'unexpected image ID: %s\n' "$image_id" >&2
  exit 1
fi
if ! printf '%s\n' "$image_sha256" | grep -Eq '^[0-9a-f]{64}$'; then
  printf 'unexpected image SHA-256: %s\n' "$image_sha256" >&2
  exit 1
fi
if ! printf '%s\n' "$archive_sha256" | grep -Eq '^[0-9a-f]{64}$'; then
  printf 'unexpected archive SHA-256: %s\n' "$archive_sha256" >&2
  exit 1
fi
case "$image_size_bytes" in *[!0-9]*|'') printf 'unexpected image size: %s\n' "$image_size_bytes" >&2; exit 1 ;; esac
case "$docker_inspect_size_bytes" in *[!0-9]*|'') printf 'unexpected Docker inspect size: %s\n' "$docker_inspect_size_bytes" >&2; exit 1 ;; esac
case "$archive_size_bytes" in *[!0-9]*|'') printf 'unexpected archive size: %s\n' "$archive_size_bytes" >&2; exit 1 ;; esac
if [ "$image_size_bytes" -eq 0 ] || [ "$docker_inspect_size_bytes" -eq 0 ] || [ "$archive_size_bytes" -eq 0 ]; then
  printf 'Docker payload, inspect, and archive sizes must be positive\n' >&2
  exit 1
fi

if [ -n "$evidence_directory" ]; then
  mkdir -p -- "$evidence_directory"
  cp "$temporary_directory/production-container-contents.txt" \
    "$evidence_directory/production-container-contents.txt"
  cp "$temporary_directory/production-image-contents.txt" \
    "$evidence_directory/production-image-contents.txt"
  {
    printf 'smoke_response=%s\n' "$smoke_response"
    printf 'image_size_bytes=%s\n' "$image_size_bytes"
    printf 'image_size_basis=uncompressed_/tinycolor_payload\n'
    printf 'docker_inspect_size_bytes=%s\n' "$docker_inspect_size_bytes"
    printf 'image_id=%s\n' "$image_id"
    printf 'image_sha256=%s\n' "$image_sha256"
    printf 'saved_archive_size_bytes=%s\n' "$archive_size_bytes"
    printf 'saved_archive_sha256=%s\n' "$archive_sha256"
    printf 'image_owned_files=tinycolor\n'
    printf 'filesystem_content_audit=PASS\n'
    printf 'forbidden_runtime_audit=PASS\n'
    printf 'metadata_validation=PASS\n'
  } > "$evidence_directory/docker-verification.txt"
fi

printf '{\n'
printf '  "schemaVersion": 1,\n'
printf '  "sourceCommit": "%s",\n' "$source_commit"
printf '  "image": {\n'
printf '    "reference": "%s",\n' "$image_reference"
printf '    "id": "%s",\n' "$image_id"
printf '    "sha256": "%s",\n' "$image_sha256"
printf '    "platform": "%s",\n' "$image_platform"
printf '    "sizeBasis": "uncompressed-/tinycolor-payload",\n'
printf '    "sizeBytes": %s\n' "$image_size_bytes"
printf '  },\n'
printf '  "savedArchive": {\n'
printf '    "format": "docker-image-save-tar",\n'
printf '    "sizeBytes": %s,\n' "$archive_size_bytes"
printf '    "sha256": "%s"\n' "$archive_sha256"
printf '  }\n'
printf '}\n'
