// Test-only TinyColor API facade. Every color result below is obtained from
// the native Go JSONL CLI; this module contains protocol and object adaptation
// only and is never imported by production Go code.
import { spawnSync } from "node:child_process";
import { appendFileSync, readFileSync } from "node:fs";
import process from "node:process";
import { fileURLToPath } from "node:url";

function environment(name) {
  return process.env[name];
}

function invocationConfiguration() {
  const executable = environment("TINYCOLOR_GO_CLI");
  if (!executable) throw new Error("TINYCOLOR_GO_CLI is required");
  let args = [];
  const encodedArgs = environment("TINYCOLOR_GO_CLI_ARGS");
  if (encodedArgs) {
    args = JSON.parse(encodedArgs);
    if (!Array.isArray(args) || args.some((arg) => typeof arg !== "string")) {
      throw new Error("TINYCOLOR_GO_CLI_ARGS must be a JSON string array");
    }
  }
  return { executable, args };
}

function invoke(request) {
  const { executable, args } = invocationConfiguration();
  const fakeMode = environment("TINYCOLOR_FAKE_MODE");
  const encodedRequest = JSON.stringify(request);
  let status;
  let stdout;
  let stderr;
  if (typeof globalThis.Deno === "object") {
    const result = new globalThis.Deno.Command(executable, {
      args: [...args, "--request", encodedRequest],
      clearEnv: true,
      env: fakeMode ? { TINYCOLOR_FAKE_MODE: fakeMode } : {},
      stdout: "piped",
      stderr: "piped",
    }).outputSync();
    status = result.code;
    stdout = new TextDecoder().decode(result.stdout);
    stderr = new TextDecoder().decode(result.stderr);
  } else {
    const result = spawnSync(executable, args, {
      input: encodedRequest + "\n",
      encoding: "utf8",
      env: fakeMode ? { TINYCOLOR_FAKE_MODE: fakeMode } : {},
      maxBuffer: 4 * 1024 * 1024,
      windowsHide: true,
    });
    if (result.error) throw new Error(`Go CLI process error: ${result.error.message}`);
    status = result.status;
    stdout = result.stdout;
    stderr = result.stderr;
  }
  if (status !== 0) {
    throw new Error(`Go CLI exited ${status}: ${(stderr || "").trim()}`);
  }
  const lines = (stdout || "").trim().split(/\r?\n/).filter(Boolean);
  if (lines.length !== 1) throw new Error(`Go CLI returned ${lines.length} response lines`);
  let response;
  try {
    response = JSON.parse(lines[0]);
  } catch (error) {
    throw new Error(`Go CLI returned malformed JSON: ${error.message}`);
  }
  if (!response || typeof response !== "object") throw new Error("Go CLI response is not an object");
  if (response.error) throw new Error(`Go CLI error ${response.error.code}: ${response.error.message}`);
  const trace = environment("TINYCOLOR_BRIDGE_TRACE");
  if (trace) appendFileSync(trace, `${request.op}\n`, "utf8");
  return response;
}

function has(object, key) {
  return Object.prototype.hasOwnProperty.call(object, key);
}

function ratioComponent(value) {
  const numeric = typeof value === "number" || (typeof value === "string" && value.trim() !== "" && !value.includes("%")) ? Number(value) : Number.NaN;
  return Number.isFinite(numeric) && numeric <= 1 ? `${numeric * 100}%` : String(value);
}

function serializeModel(name, object, component) {
  const values = [String(object.h), ratioComponent(object.s), ratioComponent(object[component])];
  if (has(object, "a")) values.push(typeof object.a === "number" && object.a >= 0 && object.a <= 1 ? object.a : 1);
  return `${name}${has(object, "a") ? "a" : ""}(${values.join(", ")})`;
}

function serializeInput(input, ratioRGB = false) {
  if (input instanceof BridgeColor) return input._currentInput;
  if (input === null || input === undefined || input === false) return "";
  if (typeof input === "string" || typeof input === "number") return String(input);
  if (typeof input !== "object") return "";
  if (has(input, "r") && has(input, "g") && has(input, "b")) {
    const values = ["r", "g", "b"].map((key) => ratioRGB ? ratioComponent(input[key]) : String(input[key]));
    if (has(input, "a")) values.push(typeof input.a === "number" && input.a >= 0 && input.a <= 1 ? input.a : 1);
    return `${has(input, "a") ? "rgba" : "rgb"}(${values.join(", ")})`;
  }
  if (has(input, "h") && has(input, "s") && has(input, "l")) return serializeModel("hsl", input, "l");
  if (has(input, "h") && has(input, "s") && has(input, "v")) return serializeModel("hsv", input, "v");
  return "";
}

function responseInput(response) {
  return response.rgbString;
}

function formatResponse(response, format) {
  if (!format) return response.hexString;
  if (format === "hex6") return response.formats.hex6;
  return response.formats[format] ?? response.hexString;
}

class BridgeColor {
  constructor(input, options = {}) {
    this._originalInput = input === null || input === undefined ? "" : input;
    this._options = options || {};
    this._currentInput = serializeInput(input);
    this._response = invoke({ op: "inspect", input: this._currentInput, format: this._options.format || "" });
    this._format = this._options.format || this._response.format;
  }

  static fromResponse(response) {
    const color = Object.create(BridgeColor.prototype);
    color._originalInput = responseInput(response);
    color._options = {};
    color._response = response;
    color._format = response.format;
    color._currentInput = responseInput(response);
    return color;
  }

  _mutate(op, amount) {
    const request = { op, input: this._currentInput };
    if (amount !== undefined) request.amount = amount;
    this._response = invoke(request);
    this._currentInput = responseInput(this._response);
    return this;
  }

  isValid() { return this._response.valid; }
  getOriginalInput() { return this._originalInput; }
  getFormat() { return this._format; }
  getAlpha() { return this._response.alpha; }
  getBrightness() { return this._response.brightness; }
  getLuminance() { return this._response.luminance; }
  isDark() { return this._response.dark; }
  isLight() { return this._response.light; }
  toRgb() { return { ...this._response.rgb }; }
  toPercentageRgb() { return { ...this._response.percentageRgb }; }
  toHsl() { return { ...this._response.hsl }; }
  toHsv() { return { ...this._response.hsv }; }
  toHex(allow3Char = false) { return allow3Char ? this._response.hex3 : this._response.hex; }
  toHex8(allow4Char = false) { return allow4Char ? this._response.hex4 : this._response.hex8; }
  toHexString(allow3Char = false) { return allow3Char ? this._response.hex3String : this._response.hexString; }
  toHex8String(allow4Char = false) { return allow4Char ? this._response.hex4String : this._response.hex8String; }
  toRgbString() { return this._response.rgbString; }
  toPercentageRgbString() { return this._response.percentageRgbString; }
  toHslString() { return this._response.hslString; }
  toHsvString() { return this._response.hsvString; }
  toName() { return this._response.name ?? false; }

  toString(format) {
    if (format !== undefined) return formatResponse(this._response, format);
    const alphaFallback = ["hex", "hex3", "hex4", "hex6", "hex8", "name"].includes(this._format);
    if (this._response.alpha < 1 && alphaFallback) {
      if (this._format === "name" && this._response.alpha === 0 && this._response.name) return this._response.name;
      return this._response.rgbString;
    }
    return formatResponse(this._response, this._format);
  }

  setAlpha(value) {
    const request = { op: "setAlpha", input: this._currentInput };
    if (typeof value === "number") request.amount = value;
    this._response = invoke(request);
    this._currentInput = responseInput(this._response);
    return this;
  }

  clone() { return new BridgeColor(this.toString()); }
  lighten(amount) { return this._mutate("lighten", amount); }
  brighten(amount) { return this._mutate("brighten", amount); }
  darken(amount) { return this._mutate("darken", amount); }
  saturate(amount) { return this._mutate("saturate", amount); }
  desaturate(amount) { return this._mutate("desaturate", amount); }
  greyscale() { return this._mutate("greyscale"); }
  spin(amount) { return this._mutate("spin", amount); }

  toFilter(secondColor) {
    return invoke({
      op: "filter",
      input: this._currentInput,
      other: secondColor === undefined ? "" : serializeInput(secondColor),
      gradientType: Boolean(this._options.gradientType),
    }).filter;
  }

  complement() { return wrapResponse(invoke({ op: "complement", input: this._currentInput })); }
  analogous(results, slices) { return wrapColors(invoke({ op: "analogous", input: this._currentInput, results: results || 0, slices: slices || 0 })); }
  monochromatic(results) { return wrapColors(invoke({ op: "monochromatic", input: this._currentInput, results: results || 0 })); }
  splitcomplement() { return wrapColors(invoke({ op: "splitComplement", input: this._currentInput })); }
  triad() { return wrapColors(invoke({ op: "triad", input: this._currentInput })); }
  tetrad() { return wrapColors(invoke({ op: "tetrad", input: this._currentInput })); }
  polyad(results) { return wrapColors(invoke({ op: "polyad", input: this._currentInput, results })); }
}

function wrapResponse(response) {
  return BridgeColor.fromResponse(response);
}

function wrapColors(response) {
  return response.colors.map(wrapResponse);
}

function tinycolor(input, options) {
  if (input instanceof BridgeColor) return input;
  return new BridgeColor(input, options);
}

tinycolor.fromRatio = function (input, options) {
  return new BridgeColor(serializeInput(input, true), options);
};

tinycolor.random = function () {
  return new BridgeColor(`rgb(${Math.random() * 100}%, ${Math.random() * 100}%, ${Math.random() * 100}%)`);
};

tinycolor.equals = function (first, second) {
  if (!first || !second) return false;
  return invoke({ op: "equals", input: serializeInput(first), other: serializeInput(second) }).equal;
};

tinycolor.mix = function (first, second, amount) {
  const request = { op: "mix", input: serializeInput(first), other: serializeInput(second) };
  if (amount !== undefined) request.amount = amount;
  return wrapResponse(invoke(request));
};

tinycolor.readability = function (first, second) {
  return invoke({ op: "readability", input: serializeInput(first), other: serializeInput(second) }).readability;
};

tinycolor.isReadable = function (first, second, options = {}) {
  return invoke({
    op: "isReadable",
    input: serializeInput(first),
    other: serializeInput(second),
    level: options.level || "",
    size: options.size || "",
  }).readable;
};

tinycolor.mostReadable = function (base, colors, options = {}) {
  return wrapResponse(invoke({
    op: "mostReadable",
    input: serializeInput(base),
    colors: colors.map((color) => serializeInput(color)),
    level: options.level || "",
    size: options.size || "",
    includeFallbackColors: Boolean(options.includeFallbackColors),
  }));
};

const namesPath = environment("TINYCOLOR_NAMES_FILE") || fileURLToPath(new URL("../../differential/corpus/css_names.json", import.meta.url));
tinycolor.names = Object.fromEntries(JSON.parse(readFileSync(namesPath, "utf8")).map((name) => [name, true]));

export default tinycolor;
