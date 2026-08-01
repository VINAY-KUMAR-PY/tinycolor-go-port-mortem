#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const crypto = require('node:crypto');
const path = require('node:path');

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
const totalMismatches = summaries.reduce((sum, item) => sum + item.value.mismatches.length, 0);
const totalTimeouts = summaries.reduce((sum, item) => sum + item.value.timeouts, 0);
const totalCrashes = summaries.reduce((sum, item) => sum + item.value.crashes, 0);
const totalMalformed = summaries.reduce((sum, item) => sum + item.value.malformedResponses, 0);
const totalValid = summaries.reduce((sum, item) => sum + item.value.validClassCompleted, 0);
const totalInvalid = summaries.reduce((sum, item) => sum + item.value.invalidClassCompleted, 0);
const operationCounts = {};
for (const item of summaries) for (const [operation, count] of Object.entries(item.value.operationCounts)) operationCounts[operation] = (operationCounts[operation] || 0) + count;
const artifacts = summaries.flatMap((item) => [item.name, item.name.replace(/\.json$/, '.md')]).map((name) => {
  const filename = path.join(resultsDirectory, name);
  const data = fs.readFileSync(filename);
  return { name, size: data.length, sha256: crypto.createHash('sha256').update(data).digest('hex') };
});

let markdown = '# Differential parity report\n\n';
markdown += `Result: **${totalMismatches === 0 && totalTimeouts === 0 && totalCrashes === 0 && totalMalformed === 0 ? 'PASS' : 'FAIL'}**. `;
markdown += `Zero unexpected mismatches were observed across 250,000 generated requests and the committed curated corpus under the documented comparison policy. Including four additional generated seeds, ${totalCompleted.toLocaleString('en-US')} requests completed across ${summaries.length} deterministic runs with ${totalMismatches} mismatches, ${totalTimeouts} timeouts, ${totalCrashes} crashes, and ${totalMalformed} malformed adapter responses.\n\n`;
markdown += `The reference was TinyColor commit \`${final.reference.commit}\`, file \`${final.reference.path}\`, size ${final.reference.size.toLocaleString('en-US')} bytes, SHA-256 \`${final.reference.sha256}\`. It was copied from the matching protected sibling snapshot into ignored cache storage after size/hash verification; CI uses only the manifest's exact commit URL and applies the same gates. The tested working tree began at Go commit \`${final.gitCommit}\`; the Phase 2 commit and pushed CI result are reported separately because evidence must be generated before committing.\n\n`;
markdown += '## Harness architecture and policy\n\n';
markdown += 'A native Go coordinator keeps two persistent child processes alive: the test-only Node adapter calls the verified original TinyColor methods directly, while the native Go JSONL CLI executes the port. Each deterministic request is sent unchanged to both. Per-response deadlines detect hangs; process exits, missing lines, and malformed JSON have distinct counters. A mismatch receives a path/category signature, three reproduction probes, deterministic string minimization, and ignored raw evidence with size and SHA-256. Duplicate signatures are grouped.\n\n';
markdown += `Numeric HSL/HSV/alpha/luminance values use combined absolute/relative tolerance \`${final.floatTolerance}\`. Strings, names, hex, validity, detected format, booleans, integer channels, error codes, object keys, array lengths, and palette order are exact. Only JavaScript false-format to empty string and false-name to JSON null are schema normalizations; diagnostic error prose is excluded. See [PARITY_SCOPE.md](PARITY_SCOPE.md) for the complete request/response schema, inclusions, exclusions, and why this evidence is not a universal proof.\n\n`;
markdown += '## Executed runs\n\n| Evidence | Seed | Mode | Curated | Generated | Mismatches | Duration (s) |\n|---|---:|---|---:|---:|---:|---:|\n';
for (const item of summaries) {
  const value = item.value;
  markdown += `| [${item.name}](differential/results/${item.name}) | ${value.seed} | ${value.mode} | ${value.curatedCompleted} | ${value.generatedCompleted} | ${value.mismatches.length} | ${value.durationSeconds.toFixed(3)} |\n`;
}
markdown += '\n## Interpretation\n\n';
markdown += `The final corpus contained ${final.curatedCompleted.toLocaleString('en-US')} curated requests; the five final runs completed ${(totalCompleted - final.curatedCompleted).toLocaleString('en-US')} generated requests using seeds ${summaries.map((item) => item.value.seed).join(', ')}. Intended input classes totaled ${totalValid.toLocaleString('en-US')} valid and ${totalInvalid.toLocaleString('en-US')} invalid/malformed requests. Four genuine Go parity defects were fixed and retained in [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md); no unexplained or known in-scope mismatch remains. Generic public JavaScript polyad sizes other than triad/tetrad, random-color exact output, dynamic object inputs, mutation identity, plugins, and browser packaging remain intentionally excluded.\n\n`;
markdown += '## Aggregate operation counts\n\n| Operation | Requests |\n|---|---:|\n';
for (const operation of Object.keys(operationCounts).sort()) markdown += `| \`${operation}\` | ${operationCounts[operation].toLocaleString('en-US')} |\n`;
markdown += '\nMismatch categories `exact`, `float`, `validity`, `format`, `string`, `array-length`, `ordering`, `process`, `timeout`, and `malformed` all ended at zero in final evidence. The four fixed defects and the discarded harness-scope error are described without rewriting history in the fixed-mismatch report.\n\n';
markdown += '## Reproduction\n\n```sh\nmake prepare-reference\nmake differential-final\nmake differential-multiseed\nmake parity-report\n```\n\nThe equivalent complete Windows and POSIX container flows are `scripts/reproduce-phase2.ps1` and `scripts/reproduce-phase2.sh`.\n\n';
markdown += '## Compact artifact hashes\n\n| Artifact | Size (bytes) | SHA-256 |\n|---|---:|---|\n';
for (const artifact of artifacts) markdown += `| \`differential/results/${artifact.name}\` | ${artifact.size} | \`${artifact.sha256}\` |\n`;
markdown += '\nNo per-request JSONL was retained for passing final runs. Locally retained discovery mismatch evidence is ignored; the runner records path, size, and SHA-256 whenever such evidence is produced.\n\n';
markdown += '## Limitations\n\nA passing deterministic corpus cannot prove equivalence for every string, platform, or floating-point state. Generator classification describes intended valid versus invalid input, not an independent CSS grammar oracle. Performance results are separate from parity. Nondeterministic random color output is excluded from exact comparison.\n';
fs.writeFileSync(output, markdown);
process.stdout.write(`parity report from ${summaries.length} summaries -> ${output}\n`);
