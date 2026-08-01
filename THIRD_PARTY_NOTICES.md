# Third-party notices

## TinyColor

- Project: TinyColor
- Original author: Brian Grinstead; additional work by TinyColor contributors
- Upstream repository: https://github.com/bgrins/TinyColor
- Behavioral source commit: `b49018c9f2dbca313d80d7a4dad25e26143cfe01`
- License: MIT

The original TinyColor copyright and MIT permission text are preserved in [LICENSE](LICENSE). That file is the upstream license text and is not a claim that Brian Grinstead or upstream contributors authored this new Go implementation.

The Go implementation was independently written while behaviorally referencing the pinned upstream source. The CSS named-color table, behavioral test cases, API concepts, and compatibility semantics are derived from or validated against TinyColor. Historical source provenance and original test hashes are recorded in [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md), [ORIGINAL_COMMIT.txt](ORIGINAL_COMMIT.txt), and [ORIGINAL_TEST_HASHES.sha256](ORIGINAL_TEST_HASHES.sha256).

Differential tests may download the single pinned upstream `tinycolor.js` file from the immutable commit URL recorded in [differential/reference_manifest.json](differential/reference_manifest.json). Its size and SHA-256 must match before execution. That downloaded test-only reference copy is ignored and is not committed. It is not included in the Go module, Go CLI, or production Docker image.

This notice explains repository attribution and artifact boundaries; it does not offer a legal conclusion beyond the license text itself.
