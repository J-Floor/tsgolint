#!/usr/bin/env node
// Generator of testdata/oracle.json, the differential corpus of the Go port of scslre.
//
// It runs the REAL libraries (scslre 0.3.0, refa 0.12.1, regexp-ast-analysis 0.7.1,
// parsed with the regexpp that scslre resolves) on a list of patterns and records:
//   - "analysis": for each literal and options the reports of `analyse(ast)` (type,
//     exponential, quantifier offsets, vulnerable character set) or the thrown error,
//   - "charsets": the character set refa builds for single elements under flags,
//   - "unicode": a checksum of every \p{...} value (General_Category, Script,
//     Script_Extensions, binary properties) with and without the i flag,
//   - "rules": the test cases of the SonarJS rule tests S8786 and S5852 (regex
//     literals found in the evaluated test code with their line and the expected
//     issue lines).
//
// The libraries are not installed by this script: it only reads an existing
// node_modules directory (npm install is never run).
//
// Usage:
//   node gen_oracle.mjs <node_modules dir> <scslre tests dir> <sonar rules dir> <out.json>
// <scslre tests dir> holds tests/analyse-cases/*.ts of scslre v0.3.0 (fetched with
// gh api), <sonar rules dir> is .../sonar/rules (S8786/unit.test.ts, S5852/unit.test.ts).

import { createRequire, stripTypeScriptTypes } from "node:module";
import { execFileSync } from "node:child_process";
import { readFileSync, writeFileSync, readdirSync } from "node:fs";
import { join } from "node:path";

const [nodeModules, scslreTests, rulesDir, outFile] = process.argv.slice(2);
const require = createRequire(join(nodeModules, "x.js"));
const scslre = require("scslre");
const refa = require("refa");
const regexpp = require("@eslint-community/regexpp");
const espree = require("espree");

const parser = new regexpp.RegExpParser();
const JS = refa.JS;

function fnv1a(ranges) {
	let h = 0xcbf29ce484222325n;
	const s = ranges.map(r => `${r.min}-${r.max};`).join("");
	for (const b of Buffer.from(s, "utf8")) {
		h ^= BigInt(b);
		h = (h * 0x100000001b3n) & 0xffffffffffffffffn;
	}
	return h.toString(16);
}

// setRef stores small sets as their ranges and large ones as a count and checksum.
function setRef(ranges) {
	const list = ranges.map(r => [r.min, r.max]);
	return list.length <= 24 ? { ranges: list } : { n: list.length, hash: fnv1a(ranges) };
}

function runAnalysis(literal, options) {
	let ast;
	try {
		ast = parser.parseLiteral(literal);
	} catch (e) {
		if (process.env.ORACLE_DEBUG) console.error("parse failed", literal, e.message);
		return null; // not a valid literal: not part of the corpus
	}
	try {
		const { reports } = scslre.analyse(ast, options);
		return {
			reports: reports.map(r => {
				const q = n => [n.start, n.end];
				const quants =
					r.type === "Trade" ? [q(r.startQuant), q(r.endQuant)] : r.type === "Self" ? [q(r.quant), q(r.parentQuant)] : [q(r.quant)];
				return {
					type: r.type,
					exponential: r.exponential,
					quants,
					set: setRef(r.character.set.ranges),
				};
			}),
		};
	} catch (e) {
		return { threw: String(e && e.message) };
	}
}

const analysis = new Map(); // key -> entry
function addAnalysis(literal, options, origin) {
	const key = JSON.stringify([literal, options ?? null]);
	if (analysis.has(key)) {
		analysis.get(key).origins.push(origin);
		return analysis.get(key);
	}
	const result = runAnalysis(literal, options);
	if (result === null) return null;
	const entry = { literal, options: options ?? undefined, origins: [origin], ...result };
	analysis.set(key, entry);
	return entry;
}

// ---- 1. the scslre analysis cases (the library's own tests) ----------------------
function evalModule(text, extra = {}) {
	const body = stripTypeScriptTypes(text.replace(/^import .*$/gm, "")).replace(/^export const (\w+)\s*=/gm, "exports.$1 =");
	const exports = {};
	new Function("exports", "String", ...Object.keys(extra), body)(exports, String, ...Object.values(extra));
	return exports;
}
const caseDir = join(scslreTests, "tests", "analyse-cases");
let libTestMismatches = 0;
for (const file of readdirSync(caseDir).sort()) {
	if (!file.endsWith(".ts")) continue;
	const { cases } = evalModule(readFileSync(join(caseDir, file), "utf8"));
	for (const c of cases) {
		const literal = c.literal instanceof RegExp ? String(c.literal) : "/" + c.literal.source + "/" + c.literal.flags;
		const entry = addAnalysis(literal, c.options, "scslre:" + file);
		// sanity: the real library agrees with its own expectations (type, exponential)
		const expected = (c.expected ?? []).map(e => e.type + ":" + e.expo).sort().join(",");
		const actual = (entry.reports ?? []).map(r => r.type + ":" + r.exponential).sort().join(",");
		if (expected !== actual) {
			libTestMismatches++;
			console.error("scslre test expectation differs from real run", file, literal, expected, actual);
		}
	}
}

// ---- 2. the SonarJS rule tests ------------------------------------------------------
function loadRuleCases(rule) {
	const text = readFileSync(join(rulesDir, rule, "unit.test.ts"), "utf8").replace(/^import .*$/gm, "");
	const captured = [];
	class NoTypeCheckingRuleTester {
		run(_name, _rule, cases) {
			captured.push(cases);
		}
	}
	new Function("NoTypeCheckingRuleTester", "describe", "it", "rule", text)(NoTypeCheckingRuleTester, (_n, f) => f(), (_n, f) => f(), {});
	return captured.flatMap(c => [
		...c.valid.map(v => ({ code: v.code, lines: [] })),
		...c.invalid.map(v => ({ code: v.code, lines: v.errors.map(e => e.line) })),
	]);
}

function regexesOf(code) {
	const ast = espree.parse(code, { ecmaVersion: "latest", loc: true, range: true });
	const found = [];
	const visit = node => {
		if (!node || typeof node.type !== "string") return;
		if (node.type === "Literal" && node.regex) {
			found.push({ literal: node.raw, line: node.loc.start.line });
		} else if (
			(node.type === "NewExpression" || node.type === "CallExpression") &&
			node.callee.type === "Identifier" &&
			node.callee.name === "RegExp" &&
			node.arguments.length > 0 &&
			node.arguments[0].type === "Literal" &&
			typeof node.arguments[0].value === "string"
		) {
			const flags = node.arguments[1]?.value ?? "";
			found.push({ literal: String(new RegExp(node.arguments[0].value, flags)), line: node.loc.start.line });
		}
		for (const key of Object.keys(node)) {
			const v = node[key];
			if (Array.isArray(v)) v.forEach(visit);
			else if (v && typeof v === "object") visit(v);
		}
	};
	visit(ast);
	return found;
}

const rules = [];
for (const rule of ["S8786", "S5852"]) {
	loadRuleCases(rule).forEach((c, index) => {
		const regexes = regexesOf(c.code).map(r => {
			addAnalysis(r.literal, undefined, `${rule}#${index}`);
			return r;
		});
		rules.push({ rule, index, expectedLines: c.lines, regexes });
	});
}

// ---- 3. handwritten patterns --------------------------------------------------------
const handwritten = String.raw`
/a+b/ /([^,]*,)*/ /x*$/ /\s*$/ /.*.*X/ /(a+)+$/ /(a*)*b/ /(a|a)*b/ /(?:a|b|c+)+$/ /^(?:a+\w?a+){0,2}$/
/a*a*/ /a*(?=a*)/ /(?=a*)a*/ /a+(?<!a*b)/ /(?<=a+)a+/ /(?!a+)a+/ /\ba+\b/ /\Ba+/ /\b\w+\b/ /\w+\s*\w+/
/(\w+)\s\1+/ /(a+)\1+/ /(?<x>a+)\k<x>*/ /(a*)b\1*/ /(a+|b+)*c/ /(a|ab)+c/ /(?:a+){2,}b/ /(?:a+){2}b/ /(?:a+){0,3}b/
/[^a]*[^b]*c/ /\d+\d+/ /\D+\W+/ /\S+\s+x/ /.+.+/s /.*\n.*/ /^.*x.*$/m /(.*)(.*)/ /(?:.*,)+/ /(?:\d+,?)+$/
/(a+)+/i /[a-z]+[A-Z]+/i /k+K+/i /k+K+/iu /s+ſ+/i /s+ſ+/iu /\w+K+/iu /\w+k+/i /[Ā-Ȁ]+[ā]+/i
/\p{L}+\p{Lu}+/u /\p{Lu}+\p{Ll}+/iu /\P{L}+\P{Lu}+/u /\p{Script=Greek}+\p{scx=Grek}+/u /\p{Alphabetic}+\p{L}+/u /\p{Any}+x+/u /\p{Emoji}+\p{Emoji_Presentation}+/u
/[\p{L}--[a-z]]+[a-z]+/v /[\w&&\d]+\d+/v /[\q{a|b}]+a+/v /[\q{ab|c}]+c+/v /\p{RGI_Emoji}+x/v /[^\p{L}]+x+/v /\p{L}+\p{Lu}+/iv
/😀+😀+/u /[😀-😎]+😀+/u /[\u{10000}-\u{10FFFF}]+\u{10400}+/u /(?:😀|\ud83d)+/u
/(?<=\d+)\d+/ /(?<!\d)\d+/ /(?=\d)\d+/ /(?!\d)\D+/ /(?:(?=a)a)+/ /(?:(?!a)b)+/ /^(?:a|b)+$/ /^a+a+$/ /a+a+$/y /^a+a+/m
/(?:a+b?)+c/ /(a+b?)+/ /(?:a+|b+)+/ /(?:a|b+)*/ /(?:x+x+)+y/ /((a+)+)+b/ /(?:(a+)b?)+/ /(?:a+(?:b|)*)+/ /a+(?:b|c+)*d/ /(a?){10}a{10}/
/(?<a>x)|(?<a>y)\k<a>/ /(?:(?<a>x+)|(?<a>y+))\k<a>*/ /\1(a+)/ /(a+)(?:\1)+/ /(?:(a+)|b)\1+/ /(?:(a+)|b)+\1/ /(?=(a+))\1+/ /(?<=(a+))\1+/
/[]+a*/ /[^]+[^]+/ /(?:)*a*/ /(?:){3}/ /a{0}b*/ /a{2,}a{2,}/ /a{1,5}a{1,5}/ /(?:a{1,5})+/ /(?:a{2,3}){2,}/
/(a+){20}$/ /(a+){21}$/ /(?:(a+){4}){5}$/ /(?:(a+){3}){7}$/ /(?:a+b?a+){21}$/ /(?:(?:a+)+){0}b/ /(?:a+){20,}b/ /(?:(a+){2}){10}$/ /(?:(a+){2}){11}$/
/(?:\s|\S)+x/ /(?:\s|a)+x/ /[\s\S]*[\s\S]*/ /\W*\w*\W*/ /^\s*|\s*$/ /^[\s‌]+|[\s‌]+$/
/(?:[a-z]+\.)+[a-z]+/ /(?:\w+@)+\w+/ /^(?:\d{1,3}\.){3}\d{1,3}$/ /("[^"]*"|'[^']*'|\S+)+x/
`;
for (const m of handwritten.matchAll(/\/(?:\\.|\[(?:\\.|[^\]\\])*\]|[^\/\\\n\[])+\/[dgimsuvy]*/gu)) {
	addAnalysis(m[0], undefined, "handwritten");
	if (/^\/(?:\\.|[^\/])+\/[a-z]*$/u.test(m[0])) addAnalysis(m[0], { assumeRejectingSuffix: true }, "handwritten-assume");
}

// ---- 4. random patterns ---------------------------------------------------------------
function mulberry32(a) {
	return function () {
		a |= 0;
		a = (a + 0x6d2b79f5) | 0;
		let t = Math.imul(a ^ (a >>> 15), 1 | a);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}
const rnd = mulberry32(Number(process.env.ORACLE_SEED ?? 20261208));
const RANDOM_COUNT = Number(process.env.ORACLE_RANDOM ?? 1500);
const pick = a => a[Math.floor(rnd() * a.length)];
const chance = p => rnd() < p;
function genPattern(unicodeMode, vMode) {
	let groups = 0;
	const names = [];
	function atom(depth) {
		const r = rnd();
		if (r < 0.28) return pick(["a", "b", "c", "x", "k", "s", "A", "K", "-", "0"]);
		if (r < 0.38) return pick([".", "\\w", "\\d", "\\s", "\\W", "\\D", "\\S"]);
		if (r < 0.5) {
			const body = pick(["ab", "a-c", "a-z", "\\w", "\\d\\s", "xyz", "A-Z", "0-9a", "\\s\\S", "^a", "^\\w", "^\\d", "k", "^", "\\u212a", "\\u017fs"]);
			return "[" + (body === "^" ? "" : body) + "]";
		}
		if (r < 0.56) return pick(["\\b", "\\B", "^", "$"]);
		if (vMode && r < 0.58) return pick(["[\\w--\\d]", "[a-z&&[^k]]", "[[ab]c]", "[\\q{a|b}]", "[\\p{L}--[a-z]]", "[^[a-c]--b]", "[\\w&&[^\\d]]", "[\\q{k|s}\\d]"]);
		if (unicodeMode && r < 0.62) return pick(["\\p{L}", "\\p{Lu}", "\\P{Ll}", "\\p{Script=Latin}", "\\p{ASCII}", "\\p{Nd}"]);
		if (r < 0.7 && depth < 3) {
			const kind = pick(["(?=", "(?!", "(?<=", "(?<!"]);
			return kind + alt(depth + 1) + ")";
		}
		if (r < 0.78 && groups > 0) {
			return chance(0.7) || names.length === 0 ? "\\" + (1 + Math.floor(rnd() * groups)) : "\\k<" + pick(names) + ">";
		}
		if (depth < 3) {
			const kind = pick(["(", "(", "(?:", "(?:", "(?<n" + groups + ">"]);
			if (kind === "(") groups++;
			if (kind.startsWith("(?<n")) {
				names.push("n" + groups);
				groups++;
			}
			return kind + alt(depth + 1) + ")";
		}
		return pick(["a", "b", "c"]);
	}
	function quantified(depth) {
		const a = atom(depth);
		if (/^(\\b|\\B|\^|\$|\(\?[=!<])/.test(a) && !a.startsWith("(?:")) return chance(0.9) ? a : a;
		if (!chance(0.55)) return a;
		const q = pick(["*", "+", "?", "{2}", "{1,3}", "{2,}", "{0,2}", "*", "+", "*?", "+?"]);
		return a + q;
	}
	function seq(depth) {
		const n = 1 + Math.floor(rnd() * 4);
		let s = "";
		for (let i = 0; i < n; i++) s += quantified(depth);
		return s;
	}
	function alt(depth) {
		const n = chance(0.25) ? 2 + Math.floor(rnd() * 2) : 1;
		const parts = [];
		for (let i = 0; i < n; i++) parts.push(seq(depth));
		return parts.join("|");
	}
	return alt(0);
}
let randomCount = 0;
for (let i = 0; i < RANDOM_COUNT * 3 && randomCount < RANDOM_COUNT; i++) {
	const flags = pick(["", "", "", "i", "m", "s", "u", "iu", "y", "iy", "mu", "su", "v", "iv", "v", "iv", "sv"]);
	const unicodeMode = flags.includes("u") || flags.includes("v");
	const pattern = genPattern(unicodeMode, flags.includes("v"));
	if (pattern.length > 40) continue;
	const literal = "/" + pattern + "/" + flags;
	if (addAnalysis(literal, undefined, "random")) randomCount++;
}

// ---- 5. character sets --------------------------------------------------------------
const charsets = [];
const elements = String.raw`a A k K s S ſ K ı İ ǆ ǅ Σ ς σ µ μ 😀 \u{1F600} [a-z] [^a-z] [a-zA-Z] [Ā-Ȁ] [\w-] [\s\S] [^\s\S] \w \W \d \D \s \S . \b
\p{L} \P{L} \p{Lu} \P{Lu} \p{LC} \p{Cn} \p{C} \p{Other} \p{Zs} \p{Unassigned} \p{Script=Latin} \p{sc=Grek} \p{Script_Extensions=Hira} \p{scx=Hira}
\p{ASCII} \p{Alphabetic} \p{Emoji} \p{Any} \p{Assigned} \p{White_Space} \p{ID_Start} \p{EMod} \p{Lowercase} \p{gc=Nd} \p{Script=Zzzz} [^\p{L}] [\p{Lu}a] [\p{Lu}\d]
[\u{10000}-\u{10FFFF}] [^\u{10000}-\u{10FFFF}] [\p{L}--[a-z]] [\w&&\d] [\p{L}&&\p{ASCII}] [^[a-z]--[aeiou]] [\q{a|b|c}] [\q{k}\q{s}] [[a-z]--\q{k}]`.split(/\s+/);
for (const el of elements) {
	for (const flags of ["", "i", "u", "iu", "s", "v", "iv", "sv"]) {
		const literal = "/" + el + "/" + flags;
		let ast;
		try {
			ast = parser.parseLiteral(literal);
		} catch {
			continue;
		}
		const alt = ast.pattern.alternatives[0];
		const node = alt.elements[0];
		if (!node || alt.elements.length !== 1 || ast.pattern.alternatives.length !== 1) continue;
		if (node.type === "Assertion") continue;
		try {
			const f = { dotAll: ast.flags.dotAll, ignoreCase: ast.flags.ignoreCase, unicode: ast.flags.unicode, unicodeSets: ast.flags.unicodeSets, multiline: false };
			const set = JS.parseUnicodeSet(node, f);
			charsets.push({ literal, ...setRef(set.chars.ranges), strings: !set.accept.isEmpty });
		} catch (e) {
			charsets.push({ literal, threw: String(e.message) });
		}
	}
}

const unicode = [];
{
	// property names: every key of refa's alias tables (fetched from the pinned tag)
	const aliasText = execFileSync(
		"gh",
		["api", "-H", "Accept: application/vnd.github.raw", "repos/RunDevelopment/refa/contents/src/js/unicode/alias.ts?ref=v0.12.1"],
		{ encoding: "utf8" },
	);
	const keysOf = name => {
		const m = new RegExp(`^export const ${name}(?::[^=]+)? = \\{\\n([\\s\\S]*?)\\n\\};$`, "m").exec(aliasText);
		return [...m[1].matchAll(/^\s*"([^"]+)":/gm)].map(x => x[1]);
	};
	const names = [];
	for (const n of keysOf("General_Category")) names.push(`\\p{${n}}`, `\\P{${n}}`, `\\p{gc=${n}}`);
	for (const n of keysOf("ScriptAndScript_Extensions")) names.push(`\\p{sc=${n}}`, `\\p{scx=${n}}`);
	for (const n of keysOf("Binary_Property")) names.push(`\\p{${n}}`);
	for (const el of names) {
		for (const flags of ["u", "iu", "iv"]) {
			const literal = "/" + el + "/" + flags;
			let ast;
			try {
				ast = parser.parseLiteral(literal);
			} catch {
				continue;
			}
			const node = ast.pattern.alternatives[0].elements[0];
			const f = { ignoreCase: ast.flags.ignoreCase, unicode: ast.flags.unicode, unicodeSets: ast.flags.unicodeSets };
			try {
				const set = JS.parseUnicodeSet(node, f);
				unicode.push({ literal, n: set.chars.ranges.length, size: set.chars.size, hash: fnv1a(set.chars.ranges) });
			} catch (e) {
				unicode.push({ literal, threw: String(e.message) });
			}
		}
	}
}

const out = {
	generatedBy: "testdata/gen_oracle.mjs",
	versions: { scslre: "0.3.0", refa: "0.12.1", "regexp-ast-analysis": "0.7.1", regexpp: require("@eslint-community/regexpp/package.json").version },
	analysis: [...analysis.values()].map(e => ({ ...e, origins: [...new Set(e.origins)].slice(0, 3) })),
	charsets,
	unicode,
	rules,
};
writeFileSync(outFile, JSON.stringify(out));
console.error(`analysis=${out.analysis.length} charsets=${charsets.length} unicode=${unicode.length} rules=${rules.length} libTestMismatches=${libTestMismatches}`);
