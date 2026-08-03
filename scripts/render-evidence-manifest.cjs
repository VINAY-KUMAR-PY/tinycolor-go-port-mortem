#!/usr/bin/env node
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');

const repository = path.resolve(__dirname, '..');
const output = path.join(repository, 'EVIDENCE_MANIFEST.json');
const groups = [
  ['differential-summary', path.join(repository, 'differential', 'results'), /^(final-summary|seed-\d+-summary)\.(json|md)$/],
  ['deep-differential-summary', path.join(repository, 'differential', 'results', 'deep'), /^summary\.json$/],
  ['fragile-differential-summary', path.join(repository, 'differential', 'results', 'fragile'), /^summary\.(json|md)$/],
  ['bug-hunt-generated-summary', path.join(repository, 'differential', 'results', 'bug-hunt', 'generated'), /^summary\.(json|md)$/],
  ['bug-hunt-fragile-summary', path.join(repository, 'differential', 'results', 'bug-hunt', 'fragile'), /^summary\.(json|md)$/],
  ['benchmark-result', path.join(repository, 'bench', 'results'), /^(go|reference|cli-throughput|operational)\.json$/],
  ['docker-image-metadata', path.join(repository, 'bench', 'results'), /^production-image-metadata\.json$/],
  ['bridge-vendor-manifest', path.join(repository, 'tests', 'original-bridge'), /^deno_vendor_manifest\.json$/],
  ['fuzz-output', path.join(repository, 'fuzz', 'results'), /\.txt$/],
];
const artifacts = [];
for (const [kind, directory, pattern] of groups) {
  for (const name of fs.readdirSync(directory).filter((item) => pattern.test(item)).sort()) {
    const filename = path.join(directory, name);
    const data = fs.readFileSync(filename);
    artifacts.push({
      kind,
      path: path.relative(repository, filename).split(path.sep).join('/'),
      size: data.length,
      sha256: crypto.createHash('sha256').update(data).digest('hex'),
    });
  }
}
const manifest = {
  schemaVersion: 1,
  generatedUtc: new Date().toISOString(),
  note: 'Hashes cover compact committed evidence. The ignored Go benchmark raw hash is recorded in bench/results/go.json.',
  artifacts,
};
fs.writeFileSync(output, `${JSON.stringify(manifest, null, 2)}\n`);
process.stdout.write(`evidence manifest: ${artifacts.length} artifacts -> ${output}\n`);
