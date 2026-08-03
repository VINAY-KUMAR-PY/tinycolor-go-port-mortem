# Differential summary: seed 20260803

- Result: **PASS**
- Mode: `fragile`
- Completed: 4096 (0 curated, 4096 generated)
- Intended input classes: 2816 valid, 1280 invalid
- Mismatches: 0; timeouts: 0; crashes: 0; malformed responses: 0
- Duration: 3.093 seconds
- Float tolerance: 1e-12 absolute/relative
- Reference: `https://github.com/bgrins/TinyColor` at `b49018c9f2dbca313d80d7a4dad25e26143cfe01` (`26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`)
- Go commit: `1b72a3d5123ea904f542bdc9eb317d51e9c9c01d`

## Operation counts

| Operation | Cases |
|---|---:|
| `analogous` | 1536 |
| `brighten` | 205 |
| `darken` | 205 |
| `desaturate` | 972 |
| `inspect` | 768 |
| `lighten` | 205 |
| `saturate` | 205 |

## Fragile-region counts

| Region | Cases |
|---|---:|
| `exponent-notation-residue` | 1024 |
| `invalid-modification-reset` | 1024 |
| `near-half-rounding` | 1024 |
| `object-percentage-truncation` | 1024 |
