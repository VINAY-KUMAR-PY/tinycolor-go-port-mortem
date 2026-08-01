#!/usr/bin/env node
'use strict';

const fs = require('node:fs');
const path = require('node:path');
const readline = require('node:readline');
const crypto = require('node:crypto');

function argument(name, fallback) {
  const index = process.argv.indexOf(name);
  return index === -1 ? fallback : process.argv[index + 1];
}

const manifestPath = path.resolve(argument('--manifest', path.join(__dirname, 'reference_manifest.json')));
const manifest = JSON.parse(fs.readFileSync(manifestPath, 'utf8'));
const referencePath = path.resolve(argument('--reference', path.join(__dirname, '..', '.cache', 'reference', `tinycolor-${manifest.commit}.js`)));

function verifyReference(filename) {
  const data = fs.readFileSync(filename);
  const digest = crypto.createHash('sha256').update(data).digest('hex');
  if (data.length !== manifest.size || digest !== manifest.sha256) {
    throw new Error(`reference verification failed: size=${data.length} sha256=${digest}`);
  }
  return digest;
}

const referenceHash = verifyReference(referencePath);
const tinycolor = require(referencePath);
process.stderr.write(`verified TinyColor ${manifest.commit} sha256=${referenceHash}\n`);

function requestError(message) {
  const error = new Error(message);
  error.requestError = true;
  return error;
}

function formatStrings(color) {
  return {
    rgb: color.toString('rgb'),
    prgb: color.toString('prgb'),
    hex: color.toString('hex'),
    hex3: color.toString('hex3'),
    hex4: color.toString('hex4'),
    hex6: color.toString('hex6'),
    hex8: color.toString('hex8'),
    name: color.toString('name'),
    hsl: color.toString('hsl'),
    hsv: color.toString('hsv'),
  };
}

function inspect(color, requestedFormat) {
  const name = color.toName();
  const response = {
    valid: color.isValid(),
    format: color.getFormat() || '',
    alpha: color.getAlpha(),
    rgb: color.toRgb(),
    percentageRgb: color.toPercentageRgb(),
    hsl: color.toHsl(),
    hsv: color.toHsv(),
    hex: color.toHex(false),
    hex3: color.toHex(true),
    hex4: color.toHex8(true),
    hex8: color.toHex8(false),
    hexString: color.toHexString(false),
    hex3String: color.toHexString(true),
    hex4String: color.toHex8String(true),
    hex8String: color.toHex8String(false),
    rgbString: color.toRgbString(),
    percentageRgbString: color.toPercentageRgbString(),
    hslString: color.toHslString(),
    hsvString: color.toHsvString(),
    name: name === false ? null : name,
    string: color.toString(),
    formats: formatStrings(color),
    brightness: color.getBrightness(),
    luminance: color.getLuminance(),
    dark: color.isDark(),
    light: color.isLight(),
  };
  if (requestedFormat) {
    response.requestedString = color.toString(requestedFormat);
  }
  return response;
}

function inspectColors(colors) {
  return { colors: colors.map((color) => inspect(color, '')) };
}

function execute(request) {
  if (!request || typeof request !== 'object' || Array.isArray(request)) {
    throw requestError('request must be an object');
  }
  if (!request.op) {
    throw requestError('op is required');
  }
  const input = typeof request.input === 'string' ? request.input : '';
  const options = { gradientType: Boolean(request.gradientType) };
  let color = tinycolor(input, options);
  const amount = (fallback) => request.amount === undefined ? fallback : request.amount;
  const repeat = request.repeat === undefined ? 1 : request.repeat;
  if (!Number.isInteger(repeat) || repeat < 1 || repeat > 10000) {
    throw requestError('repeat must be between 1 and 10000');
  }
  const modify = (operation) => {
    for (let index = 0; index < repeat; index += 1) {
      color = operation(color);
    }
    return inspect(color, request.format || '');
  };

  switch (request.op) {
    case 'inspect': return inspect(color, request.format || '');
    case 'lighten': return modify((value) => value.lighten(amount(10)));
    case 'brighten': return modify((value) => value.brighten(amount(10)));
    case 'darken': return modify((value) => value.darken(amount(10)));
    case 'saturate': return modify((value) => value.saturate(amount(10)));
    case 'desaturate': return modify((value) => value.desaturate(amount(10)));
    case 'greyscale': return modify((value) => value.greyscale());
    case 'spin': return modify((value) => value.spin(amount(0)));
    case 'mix':
      if (!request.other) throw requestError('other is required for mix');
      return modify((value) => tinycolor.mix(value, request.other, amount(50)));
    case 'readability':
      if (!request.other) throw requestError('other is required for readability');
      return { readability: tinycolor.readability(color, request.other) };
    case 'isReadable':
      if (!request.other) throw requestError('other is required for isReadable');
      return { readable: tinycolor.isReadable(color, request.other, { level: request.level, size: request.size }) };
    case 'mostReadable':
      return inspect(tinycolor.mostReadable(color, request.colors || [], {
        level: request.level,
        size: request.size,
        includeFallbackColors: Boolean(request.includeFallbackColors),
      }), request.format || '');
    case 'filter':
      return { filter: request.other ? color.toFilter(request.other) : color.toFilter() };
    case 'complement': return inspect(color.complement(), request.format || '');
    case 'analogous':
      if ((request.results || 0) < 0 || (request.slices || 0) < 0) throw requestError('results and slices cannot be negative');
      return inspectColors(color.analogous(request.results, request.slices));
    case 'monochromatic':
      if ((request.results || 0) < 0) throw requestError('results cannot be negative');
      return inspectColors(color.monochromatic(request.results));
    case 'splitComplement': return inspectColors(color.splitcomplement());
    case 'triad': return inspectColors(color.triad());
    case 'tetrad': return inspectColors(color.tetrad());
    case 'polyad':
      if (request.results === 3) return inspectColors(color.triad());
      if (request.results === 4) return inspectColors(color.tetrad());
      throw requestError('the pinned reference exposes triad and tetrad but not generic polyad');
    default: throw requestError(`unsupported op ${JSON.stringify(request.op)}`);
  }
}

function errorResponse(code, error) {
  return { error: { code, message: error instanceof Error ? error.message : String(error) } };
}

const lines = readline.createInterface({ input: process.stdin, crlfDelay: Infinity, terminal: false });
lines.on('line', (line) => {
  let response;
  if (line.trim() === '') {
    response = errorResponse('empty_request', 'request line is empty');
  } else {
    try {
      response = execute(JSON.parse(line));
    } catch (error) {
      response = errorResponse(error instanceof SyntaxError ? 'invalid_json' : 'invalid_request', error);
    }
  }
  process.stdout.write(`${JSON.stringify(response)}\n`);
});

lines.on('close', () => process.exit(0));
