#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const { verifyVendor } = require('./verify-deno-vendor.cjs');

const repository = path.resolve(__dirname, '..', '..');
const pinnedCommit = 'b49018c9f2dbca313d80d7a4dad25e26143cfe01';
const rawTestURL = `https://raw.githubusercontent.com/bgrins/TinyColor/${pinnedCommit}/test.js`;

function sha256(data) {
  return crypto.createHash('sha256').update(data).digest('hex');
}

function expectedTestHash() {
  const evidence = fs.readFileSync(path.join(repository, 'ORIGINAL_TEST_HASHES.sha256'), 'utf8');
  const line = evidence.split(/\r?\n/).find((entry) => entry.endsWith('  test.js'));
  const match = line && /^([0-9a-f]{64})  test\.js$/.exec(line);
  if (!match) throw new Error('test.js hash is missing from ORIGINAL_TEST_HASHES.sha256');
  return match[1];
}

async function withTemporaryWorkspace(action) {
  const temporary = fs.mkdtempSync(path.join(os.tmpdir(), 'tinycolor-original-bridge-'));
  try {
    return await action(temporary);
  } finally {
    fs.rmSync(temporary, { recursive: true, force: true });
  }
}

function parseArguments(argv) {
  const result = { deno: 'deno', go: 'go', node: process.execPath, original: '' };
  for (let index = 0; index < argv.length; index += 2) {
    const key = argv[index];
    if (!['--deno', '--go', '--node', '--original'].includes(key) || argv[index + 1] === undefined) {
      throw new Error(`usage: runner.cjs [--deno PATH] [--go PATH] [--node PATH] [--original DIRECTORY]`);
    }
    result[key.slice(2)] = argv[index + 1];
  }
  return result;
}

function run(command, args, options = {}) {
  const started = process.hrtime.bigint();
  process.stdout.write(`$ ${JSON.stringify(command)} ${args.map((arg) => JSON.stringify(arg)).join(' ')}\n`);
  const result = spawnSync(command, args, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024, ...options });
  const durationMs = Number(process.hrtime.bigint() - started) / 1e6;
  if (result.stdout) process.stdout.write(result.stdout);
  if (result.stderr) process.stderr.write(result.stderr);
  process.stdout.write(`exit=${result.status === null ? 'null' : result.status} duration_ms=${durationMs.toFixed(3)}\n`);
  if (result.error) throw new Error(`${command} could not start: ${result.error.message}`);
  return { ...result, durationMs };
}

async function obtainOriginalTest(originalDirectory) {
  const candidates = [];
  if (originalDirectory) candidates.push(path.resolve(originalDirectory, 'test.js'));
  candidates.push(path.resolve(repository, '..', 'original-tinycolor', 'test.js'));
  candidates.push(path.resolve(repository, '.cache', 'original-bridge', 'test.js'));
  for (const candidate of candidates) {
    if (fs.existsSync(candidate)) return { bytes: fs.readFileSync(candidate), source: candidate, localPath: candidate };
  }
  const response = await fetch(rawTestURL);
  if (!response.ok) throw new Error(`failed to download pinned test.js: HTTP ${response.status}`);
  return { bytes: Buffer.from(await response.arrayBuffer()), source: rawTestURL, localPath: '' };
}

async function main() {
  const options = parseArguments(process.argv.slice(2));
  const expected = expectedTestHash();
  const vendor = verifyVendor();
  await withTemporaryWorkspace(async (temporary) => {
    const original = await obtainOriginalTest(options.original);
    const sourceHash = sha256(original.bytes);
    if (sourceHash !== expected) throw new Error(`original test.js hash mismatch: expected=${expected} actual=${sourceHash}`);

    const copiedTest = path.join(temporary, 'test.js');
    const bridgeModule = path.join(temporary, 'mod.js');
    const namesFile = path.join(temporary, 'names.json');
    const traceFile = path.join(temporary, 'delegation.trace');
    const binary = path.join(temporary, process.platform === 'win32' ? 'tinycolor.exe' : 'tinycolor');
    fs.writeFileSync(copiedTest, original.bytes);
    fs.copyFileSync(path.join(__dirname, 'bridge.mjs'), bridgeModule);
    fs.copyFileSync(path.join(repository, 'differential', 'corpus', 'css_names.json'), namesFile);

    process.stdout.write(`original_test_source=${original.source}\noriginal_test_sha256=${sourceHash}\ntemporary_workspace=${temporary}\n`);
    let result = run(options.go, ['build', '-buildvcs=false', '-trimpath', '-o', binary, './cmd/tinycolor'], { cwd: repository });
    if (result.status !== 0) throw new Error('native Go CLI build failed');

    result = run(options.node, ['--test', path.join(__dirname, 'bridge.test.cjs')], {
      cwd: repository,
      env: { ...process.env, TINYCOLOR_REAL_GO_CLI: binary },
    });
    if (result.status !== 0) throw new Error('bridge regression tests failed');

    const denoArgs = [
      'test', '--no-lock', '--no-check', '--cached-only',
      `--import-map=${vendor.importMapPath}`,
      `--allow-run=${binary}`,
      '--allow-env',
      '--allow-read',
      `--allow-write=${traceFile}`,
      copiedTest,
    ];
    result = run(options.deno, denoArgs, {
      cwd: temporary,
      env: {
        ...process.env,
        TINYCOLOR_GO_CLI: binary,
        TINYCOLOR_BRIDGE_TRACE: traceFile,
        TINYCOLOR_NAMES_FILE: namesFile,
      },
    });

    const copiedHash = sha256(fs.readFileSync(copiedTest));
    const sourceHashAfter = sha256(original.localPath ? fs.readFileSync(original.localPath) : original.bytes);
    const traceCalls = fs.existsSync(traceFile) ? fs.readFileSync(traceFile, 'utf8').trim().split(/\r?\n/).filter(Boolean).length : 0;
    const output = `${result.stdout || ''}\n${result.stderr || ''}`.replace(/\x1b\[[0-9;]*m/g, '');
    const expectedTotals = /running 46 tests/.test(output) && /45 passed/.test(output) && /0 failed/.test(output) && /1 ignored/.test(output);
    process.stdout.write(`copied_test_sha256_after=${copiedHash}\nsource_test_sha256_after=${sourceHashAfter}\ndelegated_cli_calls=${traceCalls}\n`);
    if (copiedHash !== expected || sourceHashAfter !== expected) throw new Error('test.js changed during bridge execution');
    if (result.status !== 0) throw new Error(`unchanged original Deno suite failed with exit ${result.status}`);
    if (!expectedTotals) throw new Error('Deno output did not contain the required 46 discovered / 45 passed / 0 failed / 1 ignored totals');
    if (traceCalls === 0) throw new Error('no native Go CLI delegation calls were recorded');
    process.stdout.write('original_bridge_result=PASS discovered=46 passed=45 failed=0 ignored=1\n');
  });
  process.stdout.write('temporary_workspace_cleanup=PASS\n');
}

module.exports = { expectedTestHash, rawTestURL, sha256, withTemporaryWorkspace };

if (require.main === module) {
  main().catch((error) => {
    process.stderr.write(`${error.stack || error.message}\n`);
    process.exitCode = 1;
  });
}
