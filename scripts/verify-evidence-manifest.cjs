#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

const repository = path.resolve(__dirname, '..');
const manifestPath = path.join(repository, 'EVIDENCE_MANIFEST.json');
const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));

if (manifest.schemaVersion !== 1 || !Array.isArray(manifest.artifacts)) {
  throw new Error('unsupported evidence manifest schema');
}

for (const artifact of manifest.artifacts) {
  if (!/^[a-z0-9][a-z0-9._/-]*$/i.test(artifact.path) || artifact.path.includes('..')) {
    throw new Error(`unsafe evidence path: ${artifact.path}`);
  }
  const filename = path.join(repository, ...artifact.path.split('/'));
  const data = fs.readFileSync(filename);
  const digest = crypto.createHash('sha256').update(data).digest('hex');
  if (data.length !== artifact.size || digest !== artifact.sha256) {
    throw new Error(
      `evidence mismatch: ${artifact.path} size=${data.length}/${artifact.size} sha256=${digest}/${artifact.sha256}`,
    );
  }
}

process.stdout.write(`evidence verified: ${manifest.artifacts.length} artifacts\n`);
