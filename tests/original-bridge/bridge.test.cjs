#!/usr/bin/env node
'use strict';

const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const test = require('node:test');
const { pathToFileURL } = require('node:url');
const { withTemporaryWorkspace } = require('./runner.cjs');
const { verifyVendor } = require('./verify-deno-vendor.cjs');

const directory = __dirname;
const bridgeURL = pathToFileURL(path.join(directory, 'bridge.mjs')).href;
const fake = path.join(directory, 'fake-cli.cjs');
const names = path.resolve(directory, '..', '..', 'differential', 'corpus', 'css_names.json');

async function loadBridge(mode, trace) {
  process.env.TINYCOLOR_GO_CLI = process.execPath;
  process.env.TINYCOLOR_GO_CLI_ARGS = JSON.stringify([fake]);
  process.env.TINYCOLOR_FAKE_MODE = mode;
  process.env.TINYCOLOR_NAMES_FILE = names;
  process.env.TINYCOLOR_BRIDGE_TRACE = trace;
  return (await import(`${bridgeURL}?case=${mode}-${Date.now()}-${Math.random()}`)).default;
}

test('successful shim call delegates synchronously and traces the Go protocol call', async () => {
  const trace = path.join(os.tmpdir(), `tinycolor-bridge-test-${process.pid}.log`);
  fs.rmSync(trace, { force: true });
  const tinycolor = await loadBridge('success', trace);
  assert.equal(tinycolor('red').toHex(), 'ff0000');
  assert.equal(fs.readFileSync(trace, 'utf8'), 'inspect\n');
  fs.rmSync(trace, { force: true });
});

test('malformed Go CLI output is rejected', async () => {
  const tinycolor = await loadBridge('malformed', '');
  assert.throws(() => tinycolor('red'), /malformed JSON/);
});

test('Go process failures include the exit status', async () => {
  const tinycolor = await loadBridge('failure', '');
  assert.throws(() => tinycolor('red'), /exited 7/);
});

test('temporary bridge workspaces are removed after success and failure', async () => {
  let successPath;
  await withTemporaryWorkspace(async (temporary) => { successPath = temporary; });
  assert.equal(fs.existsSync(successPath), false);
  let failurePath;
  await assert.rejects(withTemporaryWorkspace(async (temporary) => {
    failurePath = temporary;
    throw new Error('intentional');
  }), /intentional/);
  assert.equal(fs.existsSync(failurePath), false);
});

test('vendored Deno assertions pass exact file-set and SHA-256 gates', async () => {
  assert.equal(verifyVendor().manifest.files.length, 5);
  await withTemporaryWorkspace(async (temporary) => {
    fs.cpSync(path.join(directory, 'vendor'), path.join(temporary, 'vendor'), { recursive: true });
    fs.copyFileSync(path.join(directory, 'deno_vendor_manifest.json'), path.join(temporary, 'deno_vendor_manifest.json'));
    fs.appendFileSync(path.join(temporary, 'vendor', 'deno.land', 'std@0.168.0', 'testing', 'asserts.ts'), '\n');
    assert.throws(() => verifyVendor(temporary), /hash\/size mismatch/);
  });
});

test('shim source is limited to the reviewed adaptation allowlist', () => {
  const source = fs.readFileSync(path.join(directory, 'bridge.mjs'), 'utf8');
  const functions = [...source.matchAll(/^function\s+([A-Za-z0-9_]+)/gm)].map((match) => match[1]).sort();
  assert.deepEqual(functions, [
    'environment', 'formatResponse', 'has', 'invocationConfiguration', 'invoke',
    'ratioComponent', 'responseInput', 'serializeInput', 'serializeModel', 'tinycolor',
    'wrapColors', 'wrapResponse',
  ].sort());
  for (const prohibited of [/rgbTo/i, /hslTo/i, /hsvTo/i, /bound01/i, /Math\.(?:ceil|floor|max|min|pow|round)\s*\(/]) {
    assert.doesNotMatch(source, prohibited);
  }
  assert.match(source, /spawnSync\(/);
  assert.match(source, /JSON\.parse\(lines\[0\]\)/);
});

test('real native Go CLI delegation', { skip: !process.env.TINYCOLOR_REAL_GO_CLI }, async () => {
  process.env.TINYCOLOR_GO_CLI = process.env.TINYCOLOR_REAL_GO_CLI;
  delete process.env.TINYCOLOR_GO_CLI_ARGS;
  delete process.env.TINYCOLOR_FAKE_MODE;
  process.env.TINYCOLOR_NAMES_FILE = names;
  process.env.TINYCOLOR_BRIDGE_TRACE = '';
  const tinycolor = (await import(`${bridgeURL}?case=real-${Date.now()}`)).default;
  assert.equal(tinycolor('red').spin(120).toHex(), '00ff00');
  assert.equal(tinycolor.equals('#f00', 'rgb(255, 0, 0)'), true);
  assert.equal(tinycolor('red').setAlpha(0.5).toHex8(), 'ff000080');
  assert.equal(tinycolor({ h: 1, s: 0.02, l: 0.03 }).toHex(), '080807');
});
