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
const operationalPath = path.join(results, 'operational.json');
const operational = fs.existsSync(operationalPath) ? JSON.parse(fs.readFileSync(operationalPath, 'utf8')) : null;
const productionImagePath = path.join(results, 'production-image-metadata.json');
const productionImage = fs.existsSync(productionImagePath) ? JSON.parse(fs.readFileSync(productionImagePath, 'utf8')) : null;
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
if (operational) {
  const js = operational.referenceResult;
  const native = operational.goResult;
  const mib = (value) => value == null ? 'unavailable' : `${(value / (1024 * 1024)).toFixed(2)} MiB`;
  const startup = (item) => item.startup.summaryMilliseconds;
  const latency = (item) => item.persistent.latencySummaryMicroseconds;
  const throughput = (item) => item.persistent.throughputSummaryRequestsPerSecond;
  markdown += '## Operational metrics\n\n';
  markdown += `Operational measurements used the same ${operational.workloadRequests}-request mix for both adapters. Startup is measured separately from process spawn through the first complete JSONL response over ${js.startup.repetitions} repetitions. Persistent results use ${js.persistent.repetitions} fresh process repetitions, each with ${js.persistent.warmupRequestsPerRepetition.toLocaleString('en-US')} unmeasured warm-up requests and ${js.persistent.measuredRequestsPerRepetition.toLocaleString('en-US')} sequential measured requests. Request latency is write-to-complete-response and percentiles use nearest rank over all measured requests.\n\n`;
  markdown += '| Adapter | Startup min / median / p95 / max ms | Latency p50 / p90 / p95 / p99 / max us | Throughput min / median / max req/s | Representative / peak RSS |\n|---|---:|---:|---:|---:|\n';
  for (const item of [js, native]) {
    const start = startup(item);
    const delay = latency(item);
    const rate = throughput(item);
    markdown += `| ${item.label} | ${start.min.toFixed(3)} / ${start.median.toFixed(3)} / ${start.p95.toFixed(3)} / ${start.max.toFixed(3)} | ${delay.median.toFixed(3)} / ${delay.p90.toFixed(3)} / ${delay.p95.toFixed(3)} / ${delay.p99.toFixed(3)} / ${delay.max.toFixed(3)} | ${rate.min.toFixed(0)} / ${rate.median.toFixed(0)} / ${rate.max.toFixed(0)} | ${mib(item.persistent.representativeRssBytes)} / ${mib(item.persistent.peakRssBytes)} |\n`;
  }
  markdown += `\nThe measured native binary was ${operational.binary.sizeBytes.toLocaleString('en-US')} bytes in the historical ${operational.generatedUtc.slice(0, 10)} operational run. `;
  if (productionImage) {
    markdown += `At source commit \`${productionImage.sourceCommit}\`, the stripped production image's uncompressed \`/tinycolor\` payload was ${productionImage.image.sizeBytes.toLocaleString('en-US')} bytes; this payload definition is stable across Docker storage drivers, whose compressed \`docker image inspect .Size\` values can differ. `;
  }
  markdown += `RSS is ${operational.rssMethod}. Individual startup samples, per-request latencies, per-repetition throughput, and memory readings are retained in [bench/results/operational.json](bench/results/operational.json); current image metadata is retained in [bench/results/production-image-metadata.json](bench/results/production-image-metadata.json).\n\n`;
}
markdown += '## Commands and artifacts\n\n```sh\ngo test ./bench -run "^$" -bench . -benchmem -count 5\nnode bench/reference_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --output bench/results/reference.json\nnode bench/cli_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --output bench/results/cli-throughput.json\nmake operational-metrics\nnode scripts/verify-evidence-manifest.cjs\n```\n\n';
markdown += `Machine-readable evidence is committed under [bench/results](bench/results). The ignored raw Go benchmark text had size ${go.rawEvidence.size.toLocaleString('en-US')} bytes and SHA-256 \`${go.rawEvidence.sha256}\`; parsed JSON retains every sample, iteration count, allocation result, and summary statistic.\n\n`;
markdown += 'Limitations: measurements were taken inside Docker Desktop on one laptop CPU; scheduler load, thermal state, runtime JIT behavior, garbage collection, and container virtualization affect results. In-process and persistent-CLI boundaries are reported separately and no universal speedup is claimed.\n';
fs.writeFileSync(output, markdown);
process.stdout.write(`benchmark report -> ${output}\n`);
