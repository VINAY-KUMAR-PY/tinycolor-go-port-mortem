#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const mode = process.env.TINYCOLOR_FAKE_MODE || 'success';
if (mode === 'failure') {
  process.stderr.write('intentional fake Go process failure\n');
  process.exit(7);
}
if (mode === 'malformed') {
  process.stdout.write('not-json\n');
  process.exit(0);
}
JSON.parse(fs.readFileSync(0, 'utf8'));
process.stdout.write(JSON.stringify({
  valid: true, format: 'name', alpha: 1,
  rgb: { r: 255, g: 0, b: 0, a: 1 },
  percentageRgb: { r: '100%', g: '0%', b: '0%', a: 1 },
  hsl: { h: 0, s: 1, l: 0.5, a: 1 }, hsv: { h: 0, s: 1, v: 1, a: 1 },
  hex: 'ff0000', hex3: 'f00', hex4: 'f00f', hex8: 'ff0000ff',
  hexString: '#ff0000', hex3String: '#f00', hex4String: '#f00f', hex8String: '#ff0000ff',
  rgbString: 'rgb(255, 0, 0)', percentageRgbString: 'rgb(100%, 0%, 0%)',
  hslString: 'hsl(0, 100%, 50%)', hsvString: 'hsv(0, 100%, 100%)', name: 'red', string: 'red',
  formats: { rgb: 'rgb(255, 0, 0)', prgb: 'rgb(100%, 0%, 0%)', hex: '#ff0000', hex3: '#f00', hex4: '#f00f', hex6: '#ff0000', hex8: '#ff0000ff', name: 'red', hsl: 'hsl(0, 100%, 50%)', hsv: 'hsv(0, 100%, 100%)' },
  brightness: 76.245, luminance: 0.2126, dark: true, light: false,
}) + '\n');
