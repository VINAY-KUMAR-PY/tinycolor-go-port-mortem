#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const readline = require('node:readline');
const { spawn } = require('node:child_process');

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const manifest = require('../differential/reference_manifest.json');
const reference = path.resolve(argument('--reference', path.join(__dirname, '..', '.cache', 'reference', `tinycolor-${manifest.commit}.js`)));
const target = path.resolve(argument('--target', path.join(__dirname, '..', 'bin', 'tinycolor')));
const output = path.resolve(argument('--output', path.join(__dirname, 'results', 'cli-throughput.json')));
const iterations = Number(argument('--iterations', '20000'));
const warmup = Number(argument('--warmup', '2000'));
const repetitions = Number(argument('--repetitions', '5'));

const requests = [
  { op: 'inspect', input: '#1a2b3c80', format: 'hex8' },
  { op: 'inspect', input: 'rebeccapurple', format: 'name' },
  { op: 'lighten', input: '#1a2b3c', amount: 12.5 },
  { op: 'brighten', input: 'rgba(26,43,60,.5)', amount: 10 },
  { op: 'spin', input: 'hsl(210,40%,17%)', amount: 121 },
  { op: 'mix', input: '#1a2b3c', other: 'rgba(240,220,200,.75)', amount: 37.5 },
  { op: 'readability', input: '#1a2b3c', other: '#f0dcc8' },
  { op: 'isReadable', input: '#767676', other: 'white', level: 'AA', size: 'small' },
  { op: 'mostReadable', input: '#777', colors: ['#888', 'white', 'black'], includeFallbackColors: true },
  { op: 'filter', input: 'rgba(255,0,0,.5)', other: 'blue', gradientType: true },
  { op: 'complement', input: '#1a2b3c' },
  { op: 'analogous', input: '#1a2b3c', results: 6, slices: 30 },
  { op: 'monochromatic', input: '#1a2b3c', results: 6 },
  { op: 'triad', input: '#1a2b3c' },
  { op: 'tetrad', input: '#1a2b3c' },
  { op: 'inspect', input: 'not-a-color' },
].map(JSON.stringify);

class Endpoint {
  constructor(executable, args) {
    this.pending = [];
    this.process = spawn(executable, args, { stdio: ['pipe', 'pipe', 'pipe'] });
    this.stderr = '';
    this.process.stderr.on('data', (chunk) => { this.stderr += chunk; });
    readline.createInterface({ input: this.process.stdout, crlfDelay: Infinity }).on('line', (line) => {
      const callback = this.pending.shift();
      if (!callback) throw new Error(`unsolicited adapter output: ${line}`);
      callback.resolve(line);
    });
    this.process.on('exit', (code) => {
      const error = new Error(`adapter exited ${code}: ${this.stderr}`);
      for (const callback of this.pending.splice(0)) callback.reject(error);
    });
  }

  request(line) {
    return new Promise((resolve, reject) => {
      this.pending.push({ resolve, reject });
      this.process.stdin.write(`${line}\n`);
    });
  }

  async close() {
    this.process.stdin.end();
    await new Promise((resolve, reject) => {
      this.process.once('exit', (code) => code === 0 ? resolve() : reject(new Error(this.stderr)));
    });
  }
}

async function measure(label, executable, args) {
  const endpoint = new Endpoint(executable, args);
  for (let index = 0; index < warmup; index += 1) await endpoint.request(requests[index % requests.length]);
  const samples = [];
  for (let repetition = 0; repetition < repetitions; repetition += 1) {
    const started = process.hrtime.bigint();
    for (let index = 0; index < iterations; index += 1) await endpoint.request(requests[index % requests.length]);
    const seconds = Number(process.hrtime.bigint() - started) / 1e9;
    samples.push({ seconds, requestsPerSecond: iterations / seconds });
  }
  await endpoint.close();
  const values = samples.map((sample) => sample.requestsPerSecond);
  const sorted = [...values].sort((a, b) => a - b);
  const mean = values.reduce((sum, value) => sum + value, 0) / values.length;
  const standardDeviation = Math.sqrt(values.reduce((sum, value) => sum + (value - mean) ** 2, 0) / values.length);
  return { label, samples, medianRequestsPerSecond: sorted[Math.floor(sorted.length / 2)], minRequestsPerSecond: sorted[0], maxRequestsPerSecond: sorted[sorted.length - 1], meanRequestsPerSecond: mean, standardDeviationRequestsPerSecond: standardDeviation };
}

(async () => {
  const referenceResult = await measure('pinned JavaScript JSONL adapter', process.execPath, [path.join(__dirname, '..', 'differential', 'reference_adapter.cjs'), '--reference', reference]);
  const targetResult = await measure('native Go JSONL adapter', target, []);
  const document = {
    schemaVersion: 1,
    generatedUtc: new Date().toISOString(),
    runtime: process.version,
    platform: `${process.platform}/${process.arch}`,
    cpu: os.cpus()[0]?.model || 'unknown',
    reference: { commit: manifest.commit, sha256: manifest.sha256 },
    workloadRequests: requests.length,
    warmup,
    iterations,
    repetitions,
    referenceResult,
    goResult: targetResult,
  };
  fs.mkdirSync(path.dirname(output), { recursive: true });
  fs.writeFileSync(output, `${JSON.stringify(document, null, 2)}\n`);
  process.stdout.write(`CLI throughput benchmarks -> ${output}\n`);
})().catch((error) => {
  process.stderr.write(`${error.stack || error}\n`);
  process.exit(1);
});
