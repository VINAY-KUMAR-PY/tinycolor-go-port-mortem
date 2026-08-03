#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

function sha256(data) {
  return crypto.createHash('sha256').update(data).digest('hex');
}

function listFiles(directory, prefix = '') {
  const files = [];
  for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
    const relative = prefix ? `${prefix}/${entry.name}` : entry.name;
    const absolute = path.join(directory, entry.name);
    if (entry.isDirectory()) files.push(...listFiles(absolute, relative));
    else if (entry.isFile()) files.push(relative);
  }
  return files.sort();
}

function verifyVendor(bridgeDirectory = __dirname) {
  const manifestPath = path.join(bridgeDirectory, 'deno_vendor_manifest.json');
  const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
  if (manifest.schemaVersion !== 1 || !Array.isArray(manifest.files) || manifest.files.length === 0) {
    throw new Error('invalid Deno vendor manifest');
  }

  const expectedFiles = manifest.files.map((entry) => entry.path.replace(/^vendor\//, '')).sort();
  const actualFiles = listFiles(path.join(bridgeDirectory, 'vendor'));
  if (JSON.stringify(actualFiles) !== JSON.stringify(expectedFiles)) {
    throw new Error(`Deno vendor file set mismatch: expected=${expectedFiles.join(',')} actual=${actualFiles.join(',')}`);
  }

  for (const entry of manifest.files) {
    if (!/^vendor\/[A-Za-z0-9@._\/-]+$/.test(entry.path) || entry.path.includes('..')) {
      throw new Error(`unsafe Deno vendor path: ${entry.path}`);
    }
    const filename = path.resolve(bridgeDirectory, entry.path);
    const data = fs.readFileSync(filename);
    const actualHash = sha256(data);
    if (data.length !== entry.size || actualHash !== entry.sha256) {
      throw new Error(`Deno vendor hash/size mismatch for ${entry.path}: expected=${entry.size}/${entry.sha256} actual=${data.length}/${actualHash}`);
    }
  }

  const entrypoint = manifest.files.find((entry) => entry.path.endsWith('/testing/asserts.ts'));
  if (!entrypoint || entrypoint.sha256 !== manifest.entrypointSha256) {
    throw new Error('Deno vendor entrypoint hash is not pinned consistently');
  }
  const importMapPath = path.resolve(bridgeDirectory, manifest.importMap);
  process.stdout.write(`deno_vendor_verified=PASS files=${manifest.files.length} entrypoint_sha256=${manifest.entrypointSha256}\n`);
  return { manifest, importMapPath };
}

module.exports = { verifyVendor };

if (require.main === module) {
  try {
    verifyVendor();
  } catch (error) {
    process.stderr.write(`${error.stack || error.message}\n`);
    process.exitCode = 1;
  }
}
