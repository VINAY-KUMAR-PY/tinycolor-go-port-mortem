#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const crypto = require('node:crypto');
const os = require('node:os');
const path = require('node:path');

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const input = path.resolve(argument('--input', path.join(__dirname, 'results', 'raw', 'go-bench.txt')));
const output = path.resolve(argument('--output', path.join(__dirname, 'results', 'go.json')));
const lines = fs.readFileSync(input, 'utf8').split(/\r?\n/);
const version = lines.find((line) => line.startsWith('go version ')) || 'unknown';
const samples = [];
for (const line of lines) {
  const match = /^(Benchmark\S+?)(?:-\d+)?\s+(\d+)\s+([\d.]+) ns\/op(?:\s+([\d.]+) B\/op\s+([\d.]+) allocs\/op)?$/.exec(line.trim());
  if (!match) continue;
  samples.push({ name: match[1].replace(/^Benchmark/, ''), iterations: Number(match[2]), nsPerOp: Number(match[3]), bytesPerOp: Number(match[4] || 0), allocsPerOp: Number(match[5] || 0) });
}
if (samples.length === 0) throw new Error(`no Go benchmark samples found in ${input}`);
const grouped = {};
for (const sample of samples) (grouped[sample.name] ||= []).push(sample);
const results = Object.entries(grouped).sort(([a], [b]) => a.localeCompare(b)).map(([name, values]) => {
  const sorted = [...values].sort((a, b) => a.nsPerOp - b.nsPerOp);
  const numbers = values.map((value) => value.nsPerOp);
  const mean = numbers.reduce((sum, value) => sum + value, 0) / numbers.length;
  const standardDeviation = Math.sqrt(numbers.reduce((sum, value) => sum + (value - mean) ** 2, 0) / numbers.length);
  return { name, samples: values, medianNsPerOp: sorted[Math.floor(sorted.length / 2)].nsPerOp, minNsPerOp: sorted[0].nsPerOp, maxNsPerOp: sorted[sorted.length - 1].nsPerOp, meanNsPerOp: mean, standardDeviationNsPerOp: standardDeviation };
});
const raw = fs.readFileSync(input);
const document = { schemaVersion: 1, generatedUtc: new Date().toISOString(), runtime: version, platform: `${process.platform}/${process.arch}`, cpu: os.cpus()[0]?.model || 'unknown', rawEvidence: { localPath: 'bench/results/raw/go-bench.txt', committed: false, size: raw.length, sha256: crypto.createHash('sha256').update(raw).digest('hex') }, results };
fs.mkdirSync(path.dirname(output), { recursive: true });
fs.writeFileSync(output, `${JSON.stringify(document, null, 2)}\n`);
process.stdout.write(`parsed ${samples.length} Go samples across ${results.length} workloads -> ${output}\n`);
