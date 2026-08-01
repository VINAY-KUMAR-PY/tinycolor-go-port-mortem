'use strict';

const assert = require('node:assert/strict');
const path = require('node:path');
const { spawnSync } = require('node:child_process');
const manifest = require('./reference_manifest.json');

const reference = process.env.TINYCOLOR_REFERENCE || path.join(__dirname, '..', '.cache', 'reference', `tinycolor-${manifest.commit}.js`);
const input = [
  { op: 'inspect', input: '#f008', format: 'hex4' },
  { op: 'filter', input: 'rgba(255, 0, 0, .5)', other: 'blue', gradientType: true },
  { op: 'polyad', input: 'red', results: 5 },
].map(JSON.stringify).join('\n') + '\n';

const result = spawnSync(process.execPath, [path.join(__dirname, 'reference_adapter.cjs'), '--reference', reference], {
  input,
  encoding: 'utf8',
});
assert.equal(result.status, 0, result.stderr);
const responses = result.stdout.trim().split('\n').map(JSON.parse);
assert.equal(responses.length, 3);
assert.equal(responses[0].valid, true);
assert.equal(responses[0].hex4, 'f008');
assert.equal(responses[0].requestedString, '#f008');
assert.equal(responses[1].filter, 'progid:DXImageTransform.Microsoft.gradient(GradientType = 1, startColorstr=#80ff0000,endColorstr=#ff0000ff)');
assert.equal(responses[2].error.code, 'invalid_request');
process.stdout.write('reference adapter tests passed (3 requests)\n');
