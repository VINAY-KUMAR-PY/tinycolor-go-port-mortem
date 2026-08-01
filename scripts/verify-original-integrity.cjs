#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

const repository = path.resolve(__dirname, '..');
const original = path.resolve(repository, '..', 'original-tinycolor');
const expectedFingerprint = 'a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41';

function filesBelow(directory, prefix = '') {
  const files = [];
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const relative = prefix ? `${prefix}/${entry.name}` : entry.name;
    const absolute = path.join(directory, entry.name);
    if (entry.isDirectory()) files.push(...filesBelow(absolute, relative));
    else if (entry.isFile()) files.push({ relative, absolute });
    else throw new Error(`unsupported original entry type: ${relative}`);
  }
  return files;
}

// ORIGINAL_BASELINE.md used PowerShell's culture-aware Sort-Object ordering.
// Keep that exact 29-path order explicit so the recorded fingerprint remains
// reproducible on non-Windows hosts whose collation rules differ.
const orderedPaths = [
  '.github/workflows/deno.yml', '.gitignore', 'build.js', 'demo/demo.css', 'demo/server.jsx', 'deno.json', 'deno.lock',
  'dist/tinycolor-min.js', 'index.html', 'LICENSE', 'mod.js', 'npm/cjs/package.json', 'npm/cjs/test.js',
  'npm/cjs/test_template.js', 'npm/cjs/tinycolor.js', 'npm/deno_asserts@0.168.0.mjs', 'npm/dist/tinycolor-min.js',
  'npm/esm/package.json', 'npm/esm/test.js', 'npm/esm/test_template.js', 'npm/esm/tinycolor.js', 'npm/LICENSE',
  'npm/package.json', 'npm/package-lock.json', 'npm/README.md', 'npm/tinycolor.js', 'README.md', 'test.js', 'tinycolor.js',
];
const discovered = filesBelow(original);
const byPath = new Map(discovered.map((file) => [file.relative, file]));
if (discovered.length !== orderedPaths.length || orderedPaths.some((relative) => !byPath.has(relative))) {
  throw new Error(`protected original path set mismatch: files=${discovered.length}`);
}
const files = orderedPaths.map((relative) => byPath.get(relative));
const records = files.map((file) => {
  const data = fs.readFileSync(file.absolute);
  const digest = crypto.createHash('sha256').update(data).digest('hex');
  return `${file.relative}\0${data.length}\0${digest}`;
});
const fingerprint = crypto.createHash('sha256').update(records.join('\n')).digest('hex');
if (files.length !== 29 || fingerprint !== expectedFingerprint) {
  throw new Error(`protected original mismatch: files=${files.length} fingerprint=${fingerprint}`);
}

const expectedTests = fs.readFileSync(path.join(repository, 'ORIGINAL_TEST_HASHES.sha256'), 'utf8').trim().split(/\r?\n/).map((line) => {
  const match = /^([0-9a-f]{64})\s{2}(.+)$/.exec(line);
  if (!match) throw new Error(`invalid test-hash evidence line: ${line}`);
  return { digest: match[1], relative: match[2] };
});
for (const test of expectedTests) {
  const data = fs.readFileSync(path.join(original, ...test.relative.split('/')));
  const actual = crypto.createHash('sha256').update(data).digest('hex');
  if (actual !== test.digest) throw new Error(`original test hash mismatch: ${test.relative} ${actual}`);
}
process.stdout.write(`protected original verified: files=${files.length} fingerprint=${fingerprint} testHashes=${expectedTests.length}\n`);
