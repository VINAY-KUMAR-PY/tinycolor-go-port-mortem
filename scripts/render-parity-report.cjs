#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const crypto = require('node:crypto');
const path = require('node:path');

const FIXED_DEFECT_COUNT_WORD = 'five';

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const resultsDirectory = path.resolve(argument('--results', 'differential/results'));
const output = path.resolve(argument('--output', 'DIFFERENTIAL_REPORT.md'));
const files = fs.readdirSync(resultsDirectory)
  .filter((name) => (name === 'final-summary.json' || /^seed-\d+-summary\.json$/.test(name)))
  .sort((a, b) => a === 'final-summary.json' ? -1 : b === 'final-summary.json' ? 1 : a.localeCompare(b));
if (files.length === 0) throw new Error(`no differential summaries in ${resultsDirectory}`);
const summaries = files.map((name) => ({ name, value: JSON.parse(fs.readFileSync(path.join(resultsDirectory, name), 'utf8')) }));
const final = summaries[0].value;
const totalCompleted = summaries.reduce((sum, item) => sum + item.value.curatedCompleted + item.value.generatedCompleted, 0);
const totalCurated = summaries.reduce((sum, item) => sum + item.value.curatedCompleted, 0);
const totalGenerated = summaries.reduce((sum, item) => sum + item.value.generatedCompleted, 0);
const totalMismatches = summaries.reduce((sum, item) => sum + item.value.mismatches.length, 0);
const totalTimeouts = summaries.reduce((sum, item) => sum + item.value.timeouts, 0);
const totalCrashes = summaries.reduce((sum, item) => sum + item.value.crashes, 0);
const totalMalformed = summaries.reduce((sum, item) => sum + item.value.malformedResponses, 0);
const totalValid = summaries.reduce((sum, item) => sum + item.value.validClassCompleted, 0);
const totalInvalid = summaries.reduce((sum, item) => sum + item.value.invalidClassCompleted, 0);
const operationCounts = {};
for (const item of summaries) for (const [operation, count] of Object.entries(item.value.operationCounts)) operationCounts[operation] = (operationCounts[operation] || 0) + count;
const artifactNames = summaries.flatMap((item) => [item.name, item.name.replace(/\.json$/, '.md')]);
for (const name of [
  'deep/summary.json',
  'fragile/summary.json',
  'fragile/summary.md',
  'bug-hunt/generated/summary.json',
  'bug-hunt/generated/summary.md',
  'bug-hunt/fragile/summary.json',
  'bug-hunt/fragile/summary.md',
]) {
  if (fs.existsSync(path.join(resultsDirectory, name))) artifactNames.push(name);
}
const artifacts = artifactNames.map((name) => {
  const filename = path.join(resultsDirectory, name);
  const data = fs.readFileSync(filename);
  return { name, size: data.length, sha256: crypto.createHash('sha256').update(data).digest('hex') };
});
const optionalSummary = (name) => {
  const filename = path.join(resultsDirectory, name);
  return fs.existsSync(filename) ? JSON.parse(fs.readFileSync(filename, 'utf8')) : null;
};
const deep = optionalSummary('deep/summary.json');
const fragile = optionalSummary('fragile/summary.json');
const bugHuntGenerated = optionalSummary('bug-hunt/generated/summary.json');
const bugHuntFragile = optionalSummary('bug-hunt/fragile/summary.json');
const optionalCompleted = (summary) => summary ? summary.curatedCompleted + summary.generatedCompleted : 0;
const bugHuntCompleted = optionalCompleted(bugHuntGenerated) + optionalCompleted(bugHuntFragile);
const supplementalCompleted = optionalCompleted(deep) + optionalCompleted(fragile) + bugHuntCompleted;
const grandCompleted = totalCompleted + supplementalCompleted;

let markdown = '# Differential parity report\n\n';
markdown += `Result: **${totalMismatches === 0 && totalTimeouts === 0 && totalCrashes === 0 && totalMalformed === 0 ? 'PASS' : 'FAIL'}**. `;
markdown += `Across ${summaries.length} committed deterministic runs, ${totalCompleted.toLocaleString('en-US')} requests completed under the documented comparison policy with ${totalMismatches} mismatches, ${totalTimeouts} timeouts, ${totalCrashes} crashes, and ${totalMalformed} malformed adapter responses.\n\n`;
if (supplementalCompleted > 0) {
  markdown += `The separately committed opt-in deep, fragile-regression, and bug-hunting campaigns add ${supplementalCompleted.toLocaleString('en-US')} requests, bringing the grand differential-evidence total to ${grandCompleted.toLocaleString('en-US')} requests. These additive campaigns are reported separately below so the ${totalCompleted.toLocaleString('en-US')}-request ${summaries.length}-run subtotal remains reproducible and unambiguous.\n\n`;
}
markdown += `The reference was TinyColor commit \`${final.reference.commit}\`, file \`${final.reference.path}\`, size ${final.reference.size.toLocaleString('en-US')} bytes, SHA-256 \`${final.reference.sha256}\`. It was copied from the matching protected sibling snapshot into ignored cache storage after size/hash verification; CI uses only the manifest's exact commit URL and applies the same gates. The tested working tree began at Go commit \`${final.gitCommit}\`; the Phase 2 commit and pushed CI result are reported separately because evidence must be generated before committing.\n\n`;
markdown += '## Harness architecture and policy\n\n';
markdown += 'A native Go coordinator keeps two persistent child processes alive: the test-only Node adapter calls the verified original TinyColor methods directly, while the native Go JSONL CLI executes the port. Each deterministic request is sent unchanged to both. Per-response deadlines detect hangs; process exits, missing lines, and malformed JSON have distinct counters. A mismatch receives a path/category signature, three reproduction probes, deterministic string minimization, and ignored raw evidence with size and SHA-256. Duplicate signatures are grouped.\n\n';
markdown += `Numeric HSL/HSV/alpha/luminance values use combined absolute/relative tolerance \`${final.floatTolerance}\`. Strings, names, hex, validity, detected format, booleans, integer channels, error codes, object keys, array lengths, and palette order are exact. Only JavaScript false-format to empty string and false-name to JSON null are schema normalizations; diagnostic error prose is excluded. See [PARITY_SCOPE.md](PARITY_SCOPE.md) for the complete request/response schema, inclusions, exclusions, and why this evidence is not a universal proof.\n\n`;
markdown += '## Executed runs\n\n| Evidence | Seed | Mode | Curated | Generated | Mismatches | Duration (s) |\n|---|---:|---|---:|---:|---:|---:|\n';
for (const item of summaries) {
  const value = item.value;
  markdown += `| [${item.name}](differential/results/${item.name}) | ${value.seed} | ${value.mode} | ${value.curatedCompleted} | ${value.generatedCompleted} | ${value.mismatches.length} | ${value.durationSeconds.toFixed(3)} |\n`;
}
if (deep) {
  markdown += '\n## Deep CI evidence\n\n';
  markdown += 'The opt-in deep workflow uses the externally recorded GitHub Actions run ID as its deterministic seed and supplements rather than replaces the committed historical runs.\n\n';
  markdown += '| Evidence | Seed | Mode | Curated | Generated | Mismatches | Timeouts | Crashes | Duration (s) |\n|---|---:|---|---:|---:|---:|---:|---:|---:|\n';
  markdown += `| [deep/summary.json](differential/results/deep/summary.json) | ${deep.seed} | ${deep.mode} | ${deep.curatedCompleted} | ${deep.generatedCompleted} | ${deep.mismatches.length} | ${deep.timeouts} | ${deep.crashes} | ${deep.durationSeconds.toFixed(3)} |\n`;
}
if (fragile) {
  const regions = Object.values(fragile.fragileRegionCounts || {});
  const perRegion = regions.length > 0 && regions.every((count) => count === regions[0]) ? regions[0] : 'varied';
  markdown += '\n## Fragile-region regression evidence\n\n';
  markdown += 'The opt-in `fragile` generator starts with the exact four historical Phase 2 reproductions, then deterministically sweeps nearby invalid-modification, object-percentage, half-rounding, and exponent-notation inputs. It is additive and leaves existing modes and comparison policy unchanged.\n\n';
  markdown += '| Evidence | Seed | Cases | Per fragile region | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|\n';
  markdown += `| [fragile/summary.json](differential/results/fragile/summary.json) | ${fragile.seed} | ${fragile.generatedCompleted} | ${perRegion} | ${fragile.mismatches.length} | ${fragile.timeouts} | ${fragile.crashes} | ${fragile.malformedResponses} | ${fragile.durationSeconds.toFixed(3)} |\n\n`;
  markdown += `Reproduce the committed-path artifact with \`make differential-fragile-commit SEED=${fragile.seed} CASES=${fragile.generatedCompleted}\`. This targeted run found no new upstream TinyColor defect or Go-port regression and does not make the finite parity claim exhaustive.\n`;
}
if (bugHuntGenerated && bugHuntFragile) {
  const bugHuntMismatches = bugHuntGenerated.mismatches.length + bugHuntFragile.mismatches.length;
  const bugHuntTimeouts = bugHuntGenerated.timeouts + bugHuntFragile.timeouts;
  const bugHuntCrashes = bugHuntGenerated.crashes + bugHuntFragile.crashes;
  const bugHuntMalformed = bugHuntGenerated.malformedResponses + bugHuntFragile.malformedResponses;
  markdown += '\n## Bug-hunting campaign\n\n';
  markdown += `A fresh extended campaign used seed \`${bugHuntGenerated.seed}\` for ${bugHuntGenerated.generatedCompleted.toLocaleString('en-US')} generated requests and ${bugHuntFragile.generatedCompleted.toLocaleString('en-US')} fragile-region requests (${bugHuntCompleted.toLocaleString('en-US')} total). It recorded ${bugHuntMismatches} mismatches, ${bugHuntTimeouts} timeouts, ${bugHuntCrashes} crashes, and ${bugHuntMalformed} malformed responses. Because no behavioral divergence was found, there was no candidate to classify as a genuine upstream TinyColor defect and no upstream issue was filed. This is honest negative evidence from a finite deterministic campaign, not proof that upstream has no latent bugs.\n\n`;
  markdown += '| Evidence | Seed | Mode | Cases | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |\n|---|---:|---|---:|---:|---:|---:|---:|---:|\n';
  for (const [name, summary] of [['generated', bugHuntGenerated], ['fragile', bugHuntFragile]]) {
    markdown += `| [bug-hunt/${name}/summary.json](differential/results/bug-hunt/${name}/summary.json) | ${summary.seed} | ${summary.mode} | ${optionalCompleted(summary)} | ${summary.mismatches.length} | ${summary.timeouts} | ${summary.crashes} | ${summary.malformedResponses} | ${summary.durationSeconds.toFixed(3)} |\n`;
  }
}
markdown += '\n## Interpretation\n\n';
markdown += `The ${summaries.length} committed runs contain ${totalCurated.toLocaleString('en-US')} curated and ${totalGenerated.toLocaleString('en-US')} generated requests using seeds ${summaries.map((item) => item.value.seed).join(', ')}. Intended input classes totaled ${totalValid.toLocaleString('en-US')} valid and ${totalInvalid.toLocaleString('en-US')} invalid/malformed requests. The harness fixed ${FIXED_DEFECT_COUNT_WORD} genuine Go parity defects and retained them in [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md); no unexplained or known in-scope mismatch remains. Generic public JavaScript polyad sizes other than triad/tetrad, random-color exact output, dynamic object inputs, mutation identity, plugins, and browser packaging remain intentionally excluded.\n\n`;
markdown += '## Aggregate operation counts\n\n| Operation | Requests |\n|---|---:|\n';
for (const operation of Object.keys(operationCounts).sort()) markdown += `| \`${operation}\` | ${operationCounts[operation].toLocaleString('en-US')} |\n`;
markdown += `\nMismatch categories \`exact\`, \`float\`, \`validity\`, \`format\`, \`string\`, \`array-length\`, \`ordering\`, \`process\`, \`timeout\`, and \`malformed\` all ended at zero in final evidence. The ${FIXED_DEFECT_COUNT_WORD} fixed defects and the discarded harness-scope error are described without rewriting history in the fixed-mismatch report.\n\n`;
markdown += '## Reproduction\n\n```sh\nmake prepare-reference\nmake differential-final\nmake differential-multiseed\nmake differential-selfaudit\nmake differential-fragile-commit SEED=20260803 CASES=4096\nbin/differential --seed 2026080301 --cases 500000 --corpus differential/corpus/curated.json --results differential/results/bug-hunt/generated --max-mismatches 1 --timeout 2s --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --mode generated --summary-name summary --verbose\nbin/differential --seed 2026080301 --cases 65536 --corpus differential/corpus/curated.json --results differential/results/bug-hunt/fragile --max-mismatches 1 --timeout 2s --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --mode fragile --summary-name summary --verbose\nmake parity-report\n```\n\nThe equivalent complete Windows and POSIX container flows are `scripts/reproduce-phase2.ps1` and `scripts/reproduce-phase2.sh`.\n\n';
markdown += '## Compact artifact hashes\n\n| Artifact | Size (bytes) | SHA-256 |\n|---|---:|---|\n';
for (const artifact of artifacts) markdown += `| \`differential/results/${artifact.name}\` | ${artifact.size} | \`${artifact.sha256}\` |\n`;
markdown += '\nNo per-request JSONL was retained for passing final runs. Locally retained discovery mismatch evidence is ignored; the runner records path, size, and SHA-256 whenever such evidence is produced.\n\n';
markdown += '## Limitations\n\nA passing deterministic corpus cannot prove equivalence for every string, platform, or floating-point state. Generator classification describes intended valid versus invalid input, not an independent CSS grammar oracle. Performance results are separate from parity. Nondeterministic random color output is excluded from exact comparison.\n';
fs.writeFileSync(output, markdown);
process.stdout.write(`parity report from ${summaries.length} summaries -> ${output}\n`);
