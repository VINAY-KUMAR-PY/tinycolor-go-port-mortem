# Differential summary: seed 2026080301

- Result: **PASS**
- Mode: `fragile`
- Completed: 65536 (0 curated, 65536 generated)
- Intended input classes: 45056 valid, 20480 invalid
- Mismatches: 0; timeouts: 0; crashes: 0; malformed responses: 0
- Duration: 63.774 seconds
- Float tolerance: 1e-12 absolute/relative
- Reference: `https://github.com/bgrins/TinyColor` at `b49018c9f2dbca313d80d7a4dad25e26143cfe01` (`26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`)
- Go commit: `634b9d9497e3530d3d08d20602f9971ca4b62dd5`

## Operation counts

| Operation | Cases |
|---|---:|
| `analogous` | 24576 |
| `brighten` | 3277 |
| `darken` | 3277 |
| `desaturate` | 15564 |
| `inspect` | 12288 |
| `lighten` | 3277 |
| `saturate` | 3277 |

## Fragile-region counts

| Region | Cases |
|---|---:|
| `exponent-notation-residue` | 16384 |
| `invalid-modification-reset` | 16384 |
| `near-half-rounding` | 16384 |
| `object-percentage-truncation` | 16384 |
