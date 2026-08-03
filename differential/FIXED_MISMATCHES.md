# Fixed differential mismatches

This file records mismatches actually reproduced against the hash-verified pinned JavaScript reference during Phase 2 and the later unchanged-suite bridge. Each behavior fix has a native regression test and a committed differential request.

## Invalid-color modifications were reset to black

- Status: fixed and passing final corpus.
- First detected: seed `20260801`, generated case `22`.
- Minimal request: `{"op":"brighten","input":"","amount":50}` (3/3 reproduction probes).
- Reference output: `valid=false`, RGB `127,127,127`, hex `7f7f7f`.
- Previous Go output: `valid=false`, RGB `0,0,0`, hex `000000`.
- Root cause: constructing the modified value with `valid=false` caused the constructor to reset all channels to black.
- Code fix: normalize updated channels through a valid temporary value, then restore the original validity flag in `tinycolor/modify.go`.
- Regression location: `TestInvalidColorModificationRetainsValidityAndUpdatesChannels` in `tinycolor/operations_test.go` and curated case `regression-invalid-brighten`.

## Object-model percentage conversion lost JavaScript intermediate rounding

- Status: fixed and passing final corpus.
- First detected: seed `20260801`, generated case `94`; a related formatting boundary appeared at case `185`.
- Minimized request: `{"op":"analogous","input":"hsl(8,7 6.91","results":12,"slices":12}` (3/3 reproduction probes). The readable original was `hsl(838, -2.07%, 6.91%)`.
- Reference output: `colors[1].hsl.l=0.069`; previous Go output: `colors[1].hsl.l=0.0691`. The related reference/Go HSL strings were `67%`/`68%`.
- Root cause: a single multiplication/division collapsed observable IEEE-754 intermediates from TinyColor's ratio-to-percentage-string conversion.
- Code fix: retain multiplication, shortest decimal conversion, percentage truncation, maximum check, and final division as distinct operations in `tinycolor/color.go`.
- Regression location: `TestAnalogousPreservesTinyColorObjectPercentageTruncation` and curated case `regression-analogous-object-truncation`.

## Near-half percentage formatting rounded up incorrectly

- Status: fixed and passing final corpus.
- First detected: seed `20260801`, generated case `7134`.
- Minimized request: `{"op":"analogous","input":"rgb(102.0%,0 -2","results":3,"slices":12}` (3/3 reproduction probes).
- Reference output: `colors[2].formats.prgb="rgb(2%, 0%, 0%)"`; previous Go output: `"rgb(2%, 1%, 0%)"`.
- Root cause: `floor(x+0.5)` introduced another float operation that rounded `0.49999999999999994 + 0.5` to exactly one.
- Code fix: compare the fractional component to `0.5` before selecting the adjacent integer in `tinycolor/color.go`.
- Regression location: `TestJavaScriptRoundingImmediatelyBelowHalf` and curated case `regression-analogous-prgb-rounding`.

## Repeated desaturation lost exponent-notation residue

- Status: fixed and passing restarted sustained corpus.
- First detected: seed `20260801`, generated case `140505` during the first 250,000-case attempt.
- Minimal request: `{"op":"desaturate","input":"DARKMAGENTA","amount":50,"repeat":2}` (3/3 reproduction probes).
- Reference output: HSL `h=300,s=0.0001,l=0.2725`, string `hsl(300, 0%, 27%)`; previous Go output: HSL `h=0,s=0,l=0.2725`, string `hsl(0, 0%, 27%)`.
- Root cause: TinyColor calls `parseInt` on a number represented as `1.110…e-12`; JavaScript consumes the leading `1`, while Go numeric truncation returned zero.
- Code fix: emulate number-to-string plus leading-decimal parsing for TinyColor's `parseInt(number, 10)` use, including exponent notation.
- Regression location: `TestRepeatedDesaturatePreservesTinyExponentResidue`, `TestJavaScriptParseIntNumberExponentNotation`, and curated case `regression-desaturate-exponent-residue`.

## Harness-scope correction

The first curated run mistakenly compared Go-only generic `polyad(5)` with a structured reference-adapter exclusion. The pinned public prototype exposes only `triad` and `tetrad`, so this was a corpus-scope defect, not an implementation mismatch. The out-of-scope request was removed from the parity corpus; the adapter error path remains tested, and `PARITY_SCOPE.md` records the exclusion.

## Decimal HSV/HSL components were not treated as ratios

- Status: fixed during internal self-audit, before the code-freeze deadline; unchanged assertions and expanded differential corpus pass.
- First detected: unchanged upstream `HSV Parsing` assertions through the native-Go bridge.
- Reproduction: `{"op":"inspect","input":"hsv 251.1 0.887 .918"}`.
- Reference output: `hsv(251, 89%, 92%)`; previous Go output normalized the decimal saturation and value as sub-one percentages.
- Root cause: TinyColor converts model saturation/value/lightness values at or below one into percentage strings before bounding, while the Go string parser sent them directly to the percentage-scale bound.
- Code fix: `boundModelUnit` performs TinyColor's ratio conversion for the second and third HSL/HSV components while leaving hue in degrees.
- Regression location: `TestParseModelDecimalTokensAsRatios` in `tinycolor/parse_test.go` and curated cases `regression-hsv-decimal-ratios` and `regression-hsl-hue-is-not-a-ratio`.
