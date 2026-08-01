#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const readline = require('node:readline');
const { spawn, spawnSync } = require('node:child_process');

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const manifest = require('../differential/reference_manifest.json');
const reference = path.resolve(argument('--reference', path.join(__dirname, '..', '.cache', 'reference', `tinycolor-${manifest.commit}.js`)));
const target = path.resolve(argument('--target', path.join(__dirname, '..', 'bin', 'tinycolor')));
const output = path.resolve(argument('--output', path.join(__dirname, 'results', 'operational.json')));
const startupRepetitions = Number(argument('--startup-repetitions', '20'));
const repetitions = Number(argument('--repetitions', '5'));
const warmup = Number(argument('--warmup', '1000'));
const measuredRequests = Number(argument('--requests', '5000'));
const imageSizeValue = Number(argument('--image-size-bytes', '0'));

for (const [name, value, minimum] of [
  ['startup-repetitions', startupRepetitions, 5],
  ['repetitions', repetitions, 5],
  ['warmup', warmup, 1],
  ['requests', measuredRequests, 100],
]) {
  if (!Number.isInteger(value) || value < minimum) throw new Error(`${name} must be an integer >= ${minimum}`);
}
if (!Number.isFinite(imageSizeValue) || imageSizeValue < 0) throw new Error('image-size-bytes must be non-negative');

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
    this.stderr = '';
    this.process = spawn(executable, args, { stdio: ['pipe', 'pipe', 'pipe'] });
    this.process.stderr.on('data', (chunk) => { this.stderr += chunk; });
    this.exitPromise = new Promise((resolve, reject) => {
      this.process.once('error', reject);
      this.process.once('exit', (code, signal) => {
        const error = new Error(`adapter exited code=${code} signal=${signal}: ${this.stderr}`);
        for (const callback of this.pending.splice(0)) callback.reject(error);
        if (code === 0) resolve();
        else reject(error);
      });
    });
    readline.createInterface({ input: this.process.stdout, crlfDelay: Infinity }).on('line', (line) => {
      const callback = this.pending.shift();
      if (!callback) {
        this.process.kill();
        return;
      }
      callback.resolve(line);
    });
  }

  request(line) {
    return new Promise((resolve, reject) => {
      this.pending.push({ resolve, reject });
      this.process.stdin.write(`${line}\n`, (error) => {
        if (error) {
          const index = this.pending.findIndex((item) => item.resolve === resolve);
          if (index !== -1) this.pending.splice(index, 1);
          reject(error);
        }
      });
    });
  }

  async close() {
    this.process.stdin.end();
    await this.exitPromise;
  }
}

function percentile(sorted, quantile) {
  return sorted[Math.max(0, Math.min(sorted.length - 1, Math.ceil(sorted.length * quantile) - 1))];
}

function statistics(values) {
  const sorted = [...values].sort((a, b) => a - b);
  const mean = values.reduce((sum, value) => sum + value, 0) / values.length;
  const variance = values.reduce((sum, value) => sum + (value - mean) ** 2, 0) / values.length;
  return {
    min: sorted[0],
    median: percentile(sorted, 0.5),
    p90: percentile(sorted, 0.9),
    p95: percentile(sorted, 0.95),
    p99: percentile(sorted, 0.99),
    max: sorted[sorted.length - 1],
    mean,
    standardDeviation: Math.sqrt(variance),
  };
}

function readLinuxMemory(pid) {
  if (process.platform !== 'linux') return null;
  const status = fs.readFileSync(`/proc/${pid}/status`, 'utf8');
  const value = (name) => {
    const match = new RegExp(`^${name}:\\s+(\\d+)\\s+kB$`, 'm').exec(status);
    return match ? Number(match[1]) * 1024 : null;
  };
  return { rssBytes: value('VmRSS'), peakRssBytes: value('VmHWM') };
}

async function measureStartup(executable, args) {
  const samplesMilliseconds = [];
  for (let repetition = 0; repetition < startupRepetitions; repetition += 1) {
    const started = process.hrtime.bigint();
    const endpoint = new Endpoint(executable, args);
    const response = await endpoint.request(requests[repetition % requests.length]);
    const elapsed = Number(process.hrtime.bigint() - started) / 1e6;
    JSON.parse(response);
    samplesMilliseconds.push(Number(elapsed.toFixed(6)));
    await endpoint.close();
  }
  return { repetitions: startupRepetitions, samplesMilliseconds, summaryMilliseconds: statistics(samplesMilliseconds) };
}

async function measurePersistent(executable, args) {
  const measuredRepetitions = [];
  const allLatencies = [];
  for (let repetition = 0; repetition < repetitions; repetition += 1) {
    const endpoint = new Endpoint(executable, args);
    for (let index = 0; index < warmup; index += 1) {
      JSON.parse(await endpoint.request(requests[index % requests.length]));
    }
    const memoryAfterWarmup = readLinuxMemory(endpoint.process.pid);
    const latenciesMicroseconds = [];
    const started = process.hrtime.bigint();
    for (let index = 0; index < measuredRequests; index += 1) {
      const requestStarted = process.hrtime.bigint();
      JSON.parse(await endpoint.request(requests[index % requests.length]));
      const latency = Number(process.hrtime.bigint() - requestStarted) / 1e3;
      latenciesMicroseconds.push(Number(latency.toFixed(3)));
    }
    const elapsedSeconds = Number(process.hrtime.bigint() - started) / 1e9;
    const memoryAfterMeasurement = readLinuxMemory(endpoint.process.pid);
    await endpoint.close();
    allLatencies.push(...latenciesMicroseconds);
    measuredRepetitions.push({
      elapsedSeconds,
      requestsPerSecond: measuredRequests / elapsedSeconds,
      memoryAfterWarmup,
      memoryAfterMeasurement,
      latenciesMicroseconds,
    });
  }
  const throughput = measuredRepetitions.map((item) => item.requestsPerSecond);
  const rssValues = measuredRepetitions.flatMap((item) => [item.memoryAfterWarmup?.rssBytes, item.memoryAfterMeasurement?.rssBytes]).filter(Number.isFinite);
  const peakValues = measuredRepetitions.map((item) => item.memoryAfterMeasurement?.peakRssBytes).filter(Number.isFinite);
  return {
    repetitions,
    warmupRequestsPerRepetition: warmup,
    measuredRequestsPerRepetition: measuredRequests,
    latencyMethod: 'sequential write-to-complete-JSONL-response, excluding process startup and warm-up',
    percentileMethod: 'nearest-rank over every measured request latency',
    latencySummaryMicroseconds: statistics(allLatencies),
    throughputSummaryRequestsPerSecond: statistics(throughput),
    representativeRssBytes: rssValues.length ? Math.max(...rssValues) : null,
    peakRssBytes: peakValues.length ? Math.max(...peakValues) : null,
    measuredRepetitions,
  };
}

async function measureImplementation(label, executable, args) {
  return {
    label,
    startup: await measureStartup(executable, args),
    persistent: await measurePersistent(executable, args),
  };
}

(async () => {
  const referenceArgs = [path.join(__dirname, '..', 'differential', 'reference_adapter.cjs'), '--reference', reference];
  const referenceResult = await measureImplementation('pinned JavaScript JSONL adapter', process.execPath, referenceArgs);
  const goResult = await measureImplementation('native Go JSONL adapter', target, []);
  const goVersion = spawnSync('go', ['version'], { encoding: 'utf8' }).stdout.trim() || 'unavailable';
  const document = {
    schemaVersion: 1,
    generatedUtc: new Date().toISOString(),
    platform: `${process.platform}/${process.arch}`,
    cpu: os.cpus()[0]?.model || 'unknown',
    runtime: { node: process.version, go: goVersion },
    reference: { commit: manifest.commit, sha256: manifest.sha256 },
    workloadRequests: requests.length,
    startupDefinition: 'process spawn through receipt of the first complete response; process shutdown excluded',
    rssMethod: process.platform === 'linux' ? 'VmRSS and VmHWM from /proc/<pid>/status after warm-up and measurement' : 'unavailable outside Linux /proc',
    binary: { path: path.relative(path.join(__dirname, '..'), target).split(path.sep).join('/'), sizeBytes: fs.statSync(target).size },
    productionDockerImage: { sizeBytes: imageSizeValue || null, method: imageSizeValue ? 'docker image inspect .Size' : 'not supplied' },
    referenceResult,
    goResult,
  };
  fs.mkdirSync(path.dirname(output), { recursive: true });
  fs.writeFileSync(output, `${JSON.stringify(document)}\n`);
  process.stdout.write(`operational metrics -> ${output}\n`);
  process.stdout.write(`startup median ms: js=${referenceResult.startup.summaryMilliseconds.median.toFixed(3)} go=${goResult.startup.summaryMilliseconds.median.toFixed(3)}\n`);
  process.stdout.write(`persistent median req/s: js=${referenceResult.persistent.throughputSummaryRequestsPerSecond.median.toFixed(0)} go=${goResult.persistent.throughputSummaryRequestsPerSecond.median.toFixed(0)}\n`);
})().catch((error) => {
  process.stderr.write(`${error.stack || error}\n`);
  process.exit(1);
});
