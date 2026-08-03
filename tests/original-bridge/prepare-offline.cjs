#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const path = require('node:path');
const { expectedTestHash, rawTestURL, sha256 } = require('./runner.cjs');
const { verifyVendor } = require('./verify-deno-vendor.cjs');

const repository = path.resolve(__dirname, '..', '..');

async function main() {
  verifyVendor();
  const expected = expectedTestHash();
  const destinationDirectory = path.join(repository, '.cache', 'original-bridge');
  const destination = path.join(destinationDirectory, 'test.js');
  const explicitOriginal = process.argv[2] ? path.resolve(process.argv[2], 'test.js') : '';
  const siblingOriginal = path.resolve(repository, '..', 'original-tinycolor', 'test.js');

  let bytes;
  let source;
  for (const candidate of [explicitOriginal, siblingOriginal, destination].filter(Boolean)) {
    if (!fs.existsSync(candidate)) continue;
    const candidateBytes = fs.readFileSync(candidate);
    const actual = sha256(candidateBytes);
    if (actual !== expected) throw new Error(`original test.js hash mismatch: expected=${expected} actual=${actual} source=${candidate}`);
    bytes = candidateBytes;
    source = candidate;
    break;
  }
  if (!bytes) {
    const response = await fetch(rawTestURL);
    if (!response.ok) throw new Error(`failed to download pinned test.js: HTTP ${response.status}`);
    bytes = Buffer.from(await response.arrayBuffer());
    source = rawTestURL;
    const actual = sha256(bytes);
    if (actual !== expected) throw new Error(`downloaded test.js hash mismatch: expected=${expected} actual=${actual}`);
  }

  fs.mkdirSync(destinationDirectory, { recursive: true });
  const temporary = path.join(destinationDirectory, `test-${process.pid}.tmp`);
  try {
    fs.writeFileSync(temporary, bytes);
    if (sha256(fs.readFileSync(temporary)) !== expected) throw new Error('cached test.js failed post-write verification');
    fs.rmSync(destination, { force: true });
    fs.renameSync(temporary, destination);
  } finally {
    fs.rmSync(temporary, { force: true });
  }
  process.stdout.write(`offline_bridge_cache=${destination}\noriginal_test_source=${source}\noriginal_test_sha256=${expected}\n`);
}

main().catch((error) => {
  process.stderr.write(`${error.stack || error.message}\n`);
  process.exitCode = 1;
});
