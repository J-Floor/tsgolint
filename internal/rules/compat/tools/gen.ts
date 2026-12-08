// Generates ../table.go: the rows of eslint-plugin-compat's rule set that can fail
// for a Chrome target, plus the browser global names its member lookup uses.
//
// Usage (from internal/rules/compat):
//   bun tools/gen.ts <dir of the installed eslint-plugin-compat package> > table.go
//   gofmt -w table.go
//
// Every input is read through the plugin's own module resolution, so the table
// matches what eslint-plugin-compat would load from that install. The rows mirror
// its providers: caniuse-provider.js (hand-kept list, caniuse-lite data) and
// mdn-provider.js (ast-metadata-inferer, derived from MDN browser-compat-data).
// Rows that cannot fail for any Chrome version are dropped, because the plugin
// drops them before it builds its lookup maps too.

import { createRequire } from "node:module";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const pkgDir = process.argv[2];
if (!pkgDir) {
	console.error("usage: bun tools/gen.ts <eslint-plugin-compat dir>");
	process.exit(1);
}

const req = createRequire(join(pkgDir, "package.json"));
const versionOf = (name: string): string => {
	const file = req.resolve(`${name}/package.json`);
	return JSON.parse(readFileSync(file, "utf8")).version as string;
};

type Api = {
	protoChain: string[];
	protoChainId: string;
	kind: string;
	astNodeTypes: string[];
	compat?: { support?: Record<string, unknown> };
};

const apis = req("ast-metadata-inferer") as Api[];
const caniuseRules = req(join(pkgDir, "lib/cjs/src/providers/caniuse-provider.js"))
	.default as {
	astNodeType: string;
	caniuseId: string;
	object: string;
	property?: string;
	name?: string;
	syntaxes?: string[];
}[];
const lite = createRequire(join(pkgDir, "package.json"))("caniuse-lite") as {
	feature: (f: unknown) => { stats: Record<string, Record<string, string>> } | undefined;
	features: Record<string, unknown>;
};
const browserGlobals = Object.keys((req("globals") as { browser: Record<string, boolean> }).browser);

// isSupportedByMDN reads the last record for a protoChainId (Map construction keeps the last).
const lastRecord = new Map<string, Api>(apis.map((api) => [api.protoChainId, api]));

type Status = { kind: "always" } | { kind: "never" } | { kind: "added"; v: [number, number, number] };

// Mirrors isSupportedByMDN for the chrome target. "always" means no Chrome version fails.
function chromeStatus(id: string): Status {
	const record = lastRecord.get(id);
	if (!record || !record.compat || !record.compat.support) return { kind: "always" };
	const raw = record.compat.support.chrome;
	if (!raw) return { kind: "always" };
	const entry = (Array.isArray(raw)
		? raw.find((e: object) => "version_added" in e)
		: raw) as { version_added?: unknown } | undefined;
	// The plugin destructures the found entry, so a support array without one throws there.
	if (Array.isArray(raw) && !entry) {
		throw new Error(`${id}: compat.support.chrome is an array with no version_added entry`);
	}
	if (!entry || !("version_added" in entry)) return { kind: "always" };
	const added = entry.version_added;
	if (typeof added === "boolean") return added ? { kind: "always" } : { kind: "never" };
	if (added === null || added === undefined || added === "") return { kind: "always" };
	// semver.coerce on customCoerce(version): the first run of digits, padded to x.y.z.
	// With no digits, coerce returns null and the plugin counts the API as unsupported.
	const match = String(added).match(/(\d+)(?:\.(\d+))?(?:\.(\d+))?/);
	if (!match) return { kind: "never" };
	return { kind: "added", v: [Number(match[1]), Number(match[2] ?? 0), Number(match[3] ?? 0)] };
}

type Row = {
	type: "Call" | "New" | "Member" | "Literal";
	id: string;
	name: string;
	object: string;
	property: string;
	es: boolean;
	status?: Status;
	caniuse?: string[];
	syntaxes?: string[];
};

const rows: Row[] = [];

// Provider order: caniuse rows first, then MDN rows (nodes = [...caniuse, ...mdn]).
for (const rule of caniuseRules) {
	const property = rule.property ?? "";
	const id = property ? `${rule.object}.${property}` : rule.object;
	const data = lite.feature(lite.features[rule.caniuseId]);
	const chromeStats = data?.stats.chrome ?? {};
	// isSupportedByCanIUse: unsupported only when the version exists and has no "y".
	const unsupported = Object.entries(chromeStats)
		.filter(([, support]) => support && !support.includes("y"))
		.map(([version]) => version)
		.sort();
	if (unsupported.length === 0) continue;
	const name = rule.name ?? (property ? `${rule.object}.${property}()` : rule.object);
	const type = rule.astNodeType.replace("Expression", "") as Row["type"];
	rows.push({
		type,
		id,
		name,
		object: rule.object,
		property,
		es: false,
		caniuse: unsupported,
		syntaxes: rule.syntaxes,
	});
}

for (const api of apis) {
	const status = chromeStatus(api.protoChainId);
	if (status.kind === "always") continue;
	for (const astNodeType of api.astNodeTypes) {
		// getMetadataName: the bare name for a one-part chain, else "A.b.c()".
		const name = api.protoChain.length === 1 ? api.protoChain[0] : `${api.protoChain.join(".")}()`;
		rows.push({
			type: astNodeType.replace("Expression", "") as Row["type"],
			id: api.protoChainId,
			name,
			object: api.protoChain[0],
			property: api.protoChain[1] ?? "",
			es: api.kind === "es",
			status,
		});
	}
}

const quote = (s: string) => JSON.stringify(s);
const goStatus = (status: Status | undefined): string => {
	if (!status) return "";
	if (status.kind === "never") return "never: true,";
	if (status.kind === "added") return `added: [3]int{${status.v.join(", ")}},`;
	return "";
};

const lines: string[] = [];
lines.push("// Code generated by tools/gen.ts. DO NOT EDIT.");
lines.push("");
lines.push("// Data from eslint-plugin-compat's providers, as installed:");
lines.push(`//   eslint-plugin-compat ${versionOf("eslint-plugin-compat")}, ast-metadata-inferer ${versionOf("ast-metadata-inferer")},`);
lines.push(`//   caniuse-lite ${versionOf("caniuse-lite")}, globals ${versionOf("globals")}.`);
lines.push("//");
lines.push("// Browser compatibility: MDN browser-compat-data (via ast-metadata-inferer),");
lines.push("// licensed CC0 1.0 Universal, https://github.com/mdn/browser-compat-data.");
lines.push("// Browser support: caniuse-lite, \"Can I use\" data, licensed CC BY 4.0,");
lines.push("// https://github.com/browserslist/caniuse-lite (Can I Use, https://caniuse.com).");
lines.push("// Global names: the globals package, MIT, https://github.com/sindresorhus/globals.");
lines.push("");
lines.push("package compat");
lines.push("");
lines.push("var generatedRows = []row{");
for (const r of rows) {
	const fields = [
		`typ: ${quote(r.type)}`,
		`id: ${quote(r.id)}`,
		`name: ${quote(r.name)}`,
		`object: ${quote(r.object)}`,
	];
	if (r.property) fields.push(`property: ${quote(r.property)}`);
	if (r.es) fields.push("es: true");
	const status = goStatus(r.status);
	if (status) fields.push(status.replace(/,$/, ""));
	if (r.caniuse) fields.push(`caniuse: []string{${r.caniuse.map(quote).join(", ")}}`);
	if (r.syntaxes) fields.push(`syntaxes: []string{${r.syntaxes.map(quote).join(", ")}}`);
	lines.push(`\t{${fields.join(", ")}},`);
}
lines.push("}");
lines.push("");
lines.push("var browserGlobalNames = []string{");
lines.push(`\t${browserGlobals.map(quote).join(", ")},`);
lines.push("}");
lines.push("");
process.stdout.write(lines.join("\n"));
