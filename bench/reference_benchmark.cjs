#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const manifest = require('../differential/reference_manifest.json');
const referencePath = path.resolve(argument('--reference', path.join(__dirname, '..', '.cache', 'reference', `tinycolor-${manifest.commit}.js`)));
const outputPath = path.resolve(argument('--output', path.join(__dirname, 'results', 'reference.json')));
const baseIterations = Number(argument('--iterations', '100000'));
const repetitions = Number(argument('--repetitions', '5'));
if (!Number.isInteger(baseIterations) || baseIterations < 100 || !Number.isInteger(repetitions) || repetitions < 1) {
  throw new Error('iterations must be >=100 and repetitions must be >=1');
}

const source = fs.readFileSync(referencePath);
const digest = crypto.createHash('sha256').update(source).digest('hex');
if (source.length !== manifest.size || digest !== manifest.sha256) {
  throw new Error(`reference verification failed: size=${source.length} sha256=${digest}`);
}
const tinycolor = require(referencePath);
const prepared = tinycolor('#1a2b3c80');
let sink;

const workloads = [
  ['ParseHex', 1, () => tinycolor('#1a2b3c80')],
  ['ParseRGB', 1, () => tinycolor('rgba(26, 43, 60, .5)')],
  ['ParseHSL', 1, () => tinycolor('hsla(210, 39.53%, 16.86%, .5)')],
  ['ParseName', 1, () => tinycolor('rebeccapurple')],
  ['ToRGB', 1, () => prepared.toRgb()],
  ['ToHSL', 1, () => prepared.toHsl()],
  ['ToHSV', 1, () => prepared.toHsv()],
  ['HexString', 1, () => prepared.toHex8String()],
  ['Lighten', 1, () => tinycolor('#1a2b3c').lighten(12.5)],
  ['Mix', 1, () => tinycolor.mix('#1a2b3c', 'rgba(240,220,200,.75)', 37.5)],
  ['Readability', 1, () => tinycolor.readability('#1a2b3c', '#f0dcc8')],
  ['Analogous', 0.1, () => tinycolor('#1a2b3c').analogous(6, 30)],
];

function run(functionUnderTest, iterations) {
  const started = process.hrtime.bigint();
  for (let index = 0; index < iterations; index += 1) sink = functionUnderTest();
  return Number(process.hrtime.bigint() - started) / iterations;
}

function statistics(samples) {
  const sorted = [...samples].sort((a, b) => a - b);
  const mean = samples.reduce((sum, value) => sum + value, 0) / samples.length;
  const variance = samples.reduce((sum, value) => sum + (value - mean) ** 2, 0) / samples.length;
  return { median: sorted[Math.floor(sorted.length / 2)], min: sorted[0], max: sorted[sorted.length - 1], mean, standardDeviation: Math.sqrt(variance) };
}

const results = [];
for (const [name, multiplier, functionUnderTest] of workloads) {
  const iterations = Math.max(100, Math.floor(baseIterations * multiplier));
  run(functionUnderTest, Math.min(iterations, 10000));
  const samples = [];
  for (let repetition = 0; repetition < repetitions; repetition += 1) samples.push(run(functionUnderTest, iterations));
  const stats = statistics(samples);
  results.push({ name, iterations, repetitions, nsPerOpSamples: samples, medianNsPerOp: stats.median, minNsPerOp: stats.min, maxNsPerOp: stats.max, meanNsPerOp: stats.mean, standardDeviationNsPerOp: stats.standardDeviation });
}

const document = {
  schemaVersion: 1,
  generatedUtc: new Date().toISOString(),
  runtime: process.version,
  platform: `${process.platform}/${process.arch}`,
  cpu: os.cpus()[0]?.model || 'unknown',
  reference: { commit: manifest.commit, sha256: manifest.sha256 },
  results,
};
fs.mkdirSync(path.dirname(outputPath), { recursive: true });
fs.writeFileSync(outputPath, `${JSON.stringify(document, null, 2)}\n`);
process.stdout.write(`reference benchmarks: ${results.length} workloads -> ${outputPath}\n`);
void sink;
