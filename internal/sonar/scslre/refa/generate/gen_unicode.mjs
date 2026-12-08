#!/usr/bin/env node
// One-off generator for refa/unicode_data_gen.go.
//
// Fetches refa's generated Unicode data files at the pinned tag with `gh api`
// (never a clone, never npm) and writes the Go tables that the Go port cannot
// take from the standard library:
//   - Binary_Property ranges, Script_Extensions ranges,
//   - the property name/alias tables (alias.ts),
//   - the two case folding tables (Unicode simple case folding and the UTF-16
//     toUpperCase based one) as equivalence classes,
//   - the properties-of-strings alias names (only to reject them),
//   - FNV-1a checksums of every General_Category and Script value, used by
//     unicode_data_test.go to prove that Go's `unicode` package (Unicode 15.0.0)
//     yields exactly the sets refa 0.12.1 has.
//
// Usage (from this directory):
//   node gen_unicode.mjs ../unicode_data_gen.go
//
// refa is MIT licensed (Copyright (c) 2020 Michael Schmidt), see the header of
// the generated file.

import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";

const REPO = "RunDevelopment/refa";
const TAG = "v0.12.1";
const BASE = "src/js/unicode/";

function fetchSrc(file) {
	return execFileSync(
		"gh",
		["api", "-H", "Accept: application/vnd.github.raw", `repos/${REPO}/contents/${file}?ref=${TAG}`],
		{ encoding: "utf8", maxBuffer: 1 << 28 },
	);
}

function parseRangeData(text) {
	const out = new Map();
	const re = /^export const (\w+): readonly CharRange\[\] = JSON\.parse\('(.*)'\);$/gm;
	let m;
	while ((m = re.exec(text))) {
		out.set(m[1], JSON.parse(m[2]));
	}
	return out;
}

function parseAlias(text) {
	const out = new Map();
	const re = /^export const (\w+)(?::[^=]+)? = \{\n([\s\S]*?)\n\};$/gm;
	let m;
	while ((m = re.exec(text))) {
		const entries = [];
		for (const line of m[2].split("\n")) {
			const mm = /^\s*"([^"]+)": "([^"]+)",?$/.exec(line);
			if (!mm) throw new Error("bad alias line: " + line);
			entries.push([mm[1], mm[2]]);
		}
		out.set(m[1], entries);
	}
	return out;
}

function fnv1a(ranges) {
	let h = 0xcbf29ce484222325n;
	const s = ranges.map(r => `${r.min}-${r.max};`).join("");
	for (const b of Buffer.from(s, "utf8")) {
		h ^= BigInt(b);
		h = (h * 0x100000001b3n) & 0xffffffffffffffffn;
	}
	return h;
}

function flat(ranges) {
	const out = [];
	let prev = -2;
	for (const { min, max } of ranges) {
		if (min <= prev + 0 || max < min) throw new Error("unsorted/overlapping ranges");
		prev = max;
		out.push(min, max);
	}
	return out;
}

function goInts(values, perLine = 16) {
	const lines = [];
	for (let i = 0; i < values.length; i += perLine) {
		lines.push("\t\t" + values.slice(i, i + perLine).join(", ") + ",");
	}
	return lines.join("\n");
}

function goStringMap(name, entries) {
	let s = `var ${name} = map[string]string{\n`;
	for (const [k, v] of entries) s += `\t${JSON.stringify(k)}: ${JSON.stringify(v)},\n`;
	return s + "}\n";
}

function goRangeMap(name, map) {
	let s = `var ${name} = map[string][]int32{\n`;
	for (const key of [...map.keys()].sort()) {
		s += `\t${JSON.stringify(key)}: {\n${goInts(flat(map.get(key)))}\n\t},\n`;
	}
	return s + "}\n";
}

// foldingToClasses converts `{ "65": [65, 97], ... }` into sorted equivalence
// classes and verifies the invariants the Go code relies on.
function foldingToClasses(table, varying, maximum) {
	const classes = [];
	const seen = new Set();
	for (const key of Object.keys(table).map(Number).sort((a, b) => a - b)) {
		const cls = table[key];
		if (!cls.includes(key)) throw new Error("class does not contain its key " + key);
		if (cls.some(c => c > maximum)) throw new Error("char above maximum");
		for (const member of cls) {
			const other = table[member];
			if (!other || other.length !== cls.length || other.some((c, i) => c !== cls[i])) {
				throw new Error("case folding classes are not consistent at " + key + "/" + member);
			}
		}
		if (seen.has(key)) continue;
		for (const member of cls) seen.add(member);
		classes.push(cls);
	}
	// caseVarying must be exactly the set of keys
	const keys = new Set(Object.keys(table).map(Number));
	let count = 0;
	for (const { min, max } of varying) {
		for (let c = min; c <= max; c++) {
			if (!keys.has(c)) throw new Error("varying char without class " + c);
			count++;
		}
	}
	if (count !== keys.size) throw new Error("varying set differs from folding keys");
	return classes;
}

function parseFolding(text) {
	const varying = JSON.parse(/CharSet\.empty\(\d+\)\.union\(JSON\.parse\('(.*)'\)\);/.exec(text)[1]);
	const table = JSON.parse(/CaseFolding: [^=]+ = JSON\.parse\('(.*)'\);/.exec(text)[1]);
	return { varying, table };
}

function goClasses(name, classes) {
	let s = `var ${name} = [][]int32{\n`;
	for (const cls of classes) s += `\t{${cls.join(", ")}},\n`;
	return s + "}\n";
}

const alias = parseAlias(fetchSrc(BASE + "alias.ts"));
const binary = parseRangeData(fetchSrc(BASE + "binary-property-data.ts"));
const scx = parseRangeData(fetchSrc(BASE + "script-extensions-data.ts"));
const script = parseRangeData(fetchSrc(BASE + "script-data.ts"));
const gc = parseRangeData(fetchSrc(BASE + "general-category-data.ts"));
const uniFold = parseFolding(fetchSrc(BASE + "case-folding.ts"));
const utf16Fold = parseFolding(fetchSrc("src/js/utf16-case-folding.ts"));

const uniClasses = foldingToClasses(uniFold.table, uniFold.varying, 0x10ffff);
const utf16Classes = foldingToClasses(utf16Fold.table, utf16Fold.varying, 0xffff);

// GC canonical long name -> Go `unicode.Categories` key, taken from the aliases.
const gcShort = new Map();
for (const [a, canonical] of alias.get("General_Category")) {
	if (/^[A-Z][A-Za-z]?$/.test(a) && a.length <= 2) gcShort.set(canonical, a);
}

let out = `// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Code generated by generate/gen_unicode.mjs from refa ${TAG} (${REPO}, commit f5f918c1914e4a854ffcccd95f7b718e20de2124); DO NOT EDIT.
//
// Unicode data of refa 0.12.1 (Unicode 15.0.0), see generate/gen_unicode.mjs.
// refa is distributed under the MIT License:
//
//	Copyright (c) 2020 Michael Schmidt
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy
//	of this software and associated documentation files (the "Software"), to deal
//	in the Software without restriction, including without limitation the rights
//	to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
//	copies of the Software, and to permit persons to whom the Software is
//	furnished to do so, subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
//	FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
//	AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
//	LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
//	OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
//	SOFTWARE.

package refa

`;
out += "// Aliases of refa's src/js/unicode/alias.ts.\n";
out += goStringMap("aliasNonBinaryProperty", alias.get("NonBinaryProperty"));
out += goStringMap("aliasBinaryProperty", alias.get("Binary_Property"));
out += goStringMap("aliasBinaryPropertyOfString", alias.get("Binary_Property_Of_String"));
out += goStringMap("aliasGeneralCategory", alias.get("General_Category"));
out += goStringMap("aliasScriptAndScriptExtensions", alias.get("ScriptAndScript_Extensions"));
out += "\n// Canonical General_Category name to the key of Go's unicode.Categories (where it has one).\n";
out += goStringMap("generalCategoryShortName", [...gcShort.entries()].sort());
out += "\n// Binary_Property data of refa (binary-property-data.ts), flat pairs min, max.\n";
out += goRangeMap("binaryPropertyData", binary);
out += "\n// Script_Extensions data of refa (script-extensions-data.ts), flat pairs min, max.\n";
out += goRangeMap("scriptExtensionsData", scx);
out += "\n// FNV-1a 64 checksums of refa's General_Category and Script data, see unicode_data_test.go.\n";
const hashMap = (name, m) => {
	let s = `var ${name} = map[string]uint64{\n`;
	for (const key of [...m.keys()].sort()) s += `\t${JSON.stringify(key)}: 0x${fnv1a(m.get(key)).toString(16)},\n`;
	return s + "}\n";
};
out += hashMap("refaGeneralCategoryChecksum", gc);
out += hashMap("refaScriptChecksum", script);
out += "\n// Case folding equivalence classes (every member of a class maps to the whole class).\n";
out += "// unicodeCaseFoldingClasses is refa's UnicodeCaseFolding (the u and v flags).\n";
out += goClasses("unicodeCaseFoldingClasses", uniClasses);
out += "\n// utf16CaseFoldingClasses is refa's UTF16CaseFolding (no u or v flag).\n";
out += goClasses("utf16CaseFoldingClasses", utf16Classes);

writeFileSync(process.argv[2], out);
console.error(
	`binary=${binary.size} scx=${scx.size} script=${script.size} gc=${gc.size} uniClasses=${uniClasses.length} utf16Classes=${utf16Classes.length}`,
);
