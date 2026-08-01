#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const path = require('node:path');

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const results = path.resolve(argument('--results', 'bench/results'));
const output = path.resolve(argument('--output', 'BENCHMARKS.md'));
const go = JSON.parse(fs.readFileSync(path.join(results, 'go.json'), 'utf8'));
const reference = JSON.parse(fs.readFileSync(path.join(results, 'reference.json'), 'utf8'));
const cli = JSON.parse(fs.readFileSync(path.join(results, 'cli-throughput.json'), 'utf8'));
const goByName = new Map(go.results.map((item) => [item.name, item]));
const referenceByName = new Map(reference.results.map((item) => [item.name, item]));
const names = [...new Set([...goByName.keys(), ...referenceByName.keys()])].sort();

let markdown = '# Benchmarks\n\n';
markdown += `Generated ${go.generatedUtc} on ${go.platform} (${go.cpu}). Go runtime: \`${go.runtime}\`; JavaScript runtime: \`${reference.runtime}\`. The JavaScript reference was commit \`${reference.reference.commit}\` with SHA-256 \`${reference.reference.sha256}\`.\n\n`;
markdown += 'Microbenchmarks use the same fixed color strings and equivalent public operations. Each workload receives a warm-up in Node; Go uses the testing benchmark framework. Five measured repetitions report minimum, median, maximum, and population standard deviation. Reference download and process startup are excluded. Results are not parity evidence, and cross-runtime ratios are directional because object and optimization models differ.\n\n';
markdown += '| Workload | Go min / median / max ns | Go stddev | JS min / median / max ns | JS stddev | Go B/op | Go allocs/op |\n|---|---:|---:|---:|---:|---:|---:|\n';
for (const name of names) {
  const goItem = goByName.get(name);
  const jsItem = referenceByName.get(name);
  const medianSample = goItem ? [...goItem.samples].sort((a, b) => a.nsPerOp - b.nsPerOp)[Math.floor(goItem.samples.length / 2)] : null;
  const goRange = goItem ? `${goItem.minNsPerOp.toFixed(2)} / ${goItem.medianNsPerOp.toFixed(2)} / ${goItem.maxNsPerOp.toFixed(2)}` : '—';
  const jsRange = jsItem ? `${jsItem.minNsPerOp.toFixed(2)} / ${jsItem.medianNsPerOp.toFixed(2)} / ${jsItem.maxNsPerOp.toFixed(2)}` : '—';
  markdown += `| ${name} | ${goRange} | ${goItem ? goItem.standardDeviationNsPerOp.toFixed(2) : '—'} | ${jsRange} | ${jsItem ? jsItem.standardDeviationNsPerOp.toFixed(2) : '—'} | ${medianSample ? medianSample.bytesPerOp : '—'} | ${medianSample ? medianSample.allocsPerOp : '—'} |\n`;
}
markdown += '\n## Persistent JSONL throughput\n\n';
markdown += `The same ${cli.workloadRequests}-request mix was repeated ${cli.iterations.toLocaleString('en-US')} times per sample for ${cli.repetitions} samples after ${cli.warmup.toLocaleString('en-US')} warm-up requests. The pinned JavaScript adapter measured ${cli.referenceResult.minRequestsPerSecond.toFixed(0)} / ${cli.referenceResult.medianRequestsPerSecond.toFixed(0)} / ${cli.referenceResult.maxRequestsPerSecond.toFixed(0)} requests/s (stddev ${cli.referenceResult.standardDeviationRequestsPerSecond.toFixed(0)}); the native Go adapter measured ${cli.goResult.minRequestsPerSecond.toFixed(0)} / ${cli.goResult.medianRequestsPerSecond.toFixed(0)} / ${cli.goResult.maxRequestsPerSecond.toFixed(0)} requests/s (stddev ${cli.goResult.standardDeviationRequestsPerSecond.toFixed(0)}). This includes JSON serialization, pipes, and protocol handling, but excludes process startup.\n\n`;
markdown += '## Commands and artifacts\n\n```sh\ngo test ./bench -run "^$" -bench . -benchmem -count 5\nnode bench/reference_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --output bench/results/reference.json\nnode bench/cli_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --output bench/results/cli-throughput.json\n```\n\n';
markdown += `Machine-readable evidence is committed under [bench/results](bench/results). The ignored raw Go benchmark text had size ${go.rawEvidence.size.toLocaleString('en-US')} bytes and SHA-256 \`${go.rawEvidence.sha256}\`; parsed JSON retains every sample, iteration count, allocation result, and summary statistic.\n\n`;
markdown += 'Limitations: measurements were taken inside Docker Desktop on one laptop CPU; scheduler load, thermal state, runtime JIT behavior, garbage collection, and container virtualization affect results. In-process and persistent-CLI boundaries are reported separately and no universal speedup is claimed.\n';
fs.writeFileSync(output, markdown);
process.stdout.write(`benchmark report -> ${output}\n`);
