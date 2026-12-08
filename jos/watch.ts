#!/usr/bin/env bun
// Monthly check that the Go ports in this fork track their upstream packages.
//
//   bun jos/watch.ts [--dry-run] [--apply --only <key>] [--out <dir>]
//
// Units (keys): one per npm package that is not data ("eslint-plugin-solid"),
// "data" (all data packages together), and "tsgolint" (the upstream tag).
//
// --dry-run  reports, writes nothing into the repo.
// --apply    with --only <key>: bumps jos/ports.json for that unit and, for
//            "data", regenerates internal/rules/compat/table.go. The workflow
//            runs this on a fresh branch per unit.
//
// Output goes to --out (default: a fresh temp dir): summary.json, summary.md,
// <key>.body.md for every unit with an update, and <key>.diff for agent-port
// units. owner-port units (SONAR Source-Available licence) never get a diff
// file: only file names and versions leave this script.

import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";

export const MIN_RELEASE_AGE_MS = 7 * 24 * 60 * 60 * 1000;
export const TSGOLINT_REPO = "https://github.com/oxc-project/tsgolint";
const ROOT = join(import.meta.dir, "..");
const PORTS_PATH = join(ROOT, "jos/ports.json");
const DATA_PACKAGES = ["ast-metadata-inferer", "@mdn/browser-compat-data", "caniuse-lite", "globals"] as const;

export type UpstreamKind = "agent-port" | "owner-port" | "data";
export interface UpstreamRef {
  package: string;
  version: string;
  kind: UpstreamKind;
  files: string[];
}
export interface PortRule {
  goRule: string;
  goPackage: string;
  kind: "agent-port" | "owner-port" | "jos";
  upstream: UpstreamRef[];
  sonarCode?: string;
}
export interface Ports {
  tsgolint: { upstream: string; base: string };
  sources?: Record<string, string>;
  rules: PortRule[];
}

export type UnitKind = UpstreamKind | "tsgolint";
export interface Unit {
  key: string;
  kind: UnitKind;
  // npm packages in the unit, with their pinned version and the listed files
  packages: { name: string; pinned: string; files: string[] }[];
  goPackages: string[];
}

// ---------- pure helpers (unit-tested) ----------

export function parseStable(version: string): [number, number, number] | null {
  const m = /^(\d+)\.(\d+)\.(\d+)$/.exec(version);
  return m ? [Number(m[1]), Number(m[2]), Number(m[3])] : null;
}

export function semverCompare(a: string, b: string): number {
  const pa = parseStable(a);
  const pb = parseStable(b);
  if (!pa || !pb) throw new Error(`not a stable x.y.z version: ${a} / ${b}`);
  for (let i = 0; i < 3; i++) {
    if (pa[i] !== pb[i]) return pa[i] - pb[i];
  }
  return 0;
}

// Newest stable version whose publish time is at least MIN_RELEASE_AGE_MS old.
// `time` is the output of `npm view <pkg> time --json`.
// `sameMajorAs` keeps the search inside one major version (data packages).
export function latestEligible(time: Record<string, string>, now: Date, minAgeMs = MIN_RELEASE_AGE_MS, sameMajorAs?: string): string | null {
  let best: string | null = null;
  const major = sameMajorAs === undefined ? undefined : parseStable(sameMajorAs)?.[0];
  for (const [version, published] of Object.entries(time)) {
    if (version === "created" || version === "modified") continue;
    const parsed = parseStable(version);
    if (!parsed) continue;
    if (major !== undefined && parsed[0] !== major) continue;
    const at = Date.parse(published);
    if (Number.isNaN(at) || now.getTime() - at < minAgeMs) continue;
    if (best === null || semverCompare(version, best) > 0) best = version;
  }
  return best;
}

export function isNewer(pinned: string, candidate: string | null): candidate is string {
  return candidate !== null && semverCompare(candidate, pinned) > 0;
}

export function newestTag(tags: string[]): string | null {
  let best: string | null = null;
  for (const tag of tags) {
    const m = /^v(\d+\.\d+\.\d+)$/.exec(tag);
    if (!m) continue;
    if (best === null || semverCompare(m[1], best.slice(1)) > 0) best = tag;
  }
  return best;
}

export function parseLsRemoteTags(output: string): string[] {
  return output
    .split("\n")
    .map((line) => line.split("\t")[1])
    .filter((ref): ref is string => Boolean(ref) && ref.startsWith("refs/tags/"))
    .map((ref) => ref.slice("refs/tags/".length));
}

export function slug(pkg: string): string {
  return pkg.replace(/^@/, "").replace(/\//g, "-");
}

export function branchFor(unit: Unit, to: string): string {
  if (unit.kind === "tsgolint") return `jos-watch/tsgolint-${to}`;
  if (unit.kind === "data") return `jos-watch/data-${to}`;
  return `jos-watch/${slug(unit.packages[0].name)}-${to}`;
}

export function prTitle(unit: Unit, from: string, to: string): string {
  if (unit.kind === "tsgolint") return `chore(port): merge tsgolint ${from} -> ${to}`;
  if (unit.kind === "data") return "chore(port): refresh compat data tables";
  return `chore(port): ${unit.packages[0].name} ${from} -> ${to}`;
}

// Groups ports.json rules into units. Throws if one npm package is pinned to two
// versions or two kinds: a drift the watch cannot resolve by itself.
export function groupUnits(ports: Ports): Unit[] {
  const npm = new Map<string, { kind: UpstreamKind; pinned: string; files: Set<string>; goPackages: Set<string> }>();
  for (const rule of ports.rules) {
    for (const up of rule.upstream) {
      const cur = npm.get(up.package);
      if (!cur) {
        npm.set(up.package, { kind: up.kind, pinned: up.version, files: new Set(up.files), goPackages: new Set([rule.goPackage]) });
        continue;
      }
      if (cur.pinned !== up.version) throw new Error(`${up.package} pinned at ${cur.pinned} and ${up.version}`);
      if (cur.kind !== up.kind) throw new Error(`${up.package} listed as ${cur.kind} and ${up.kind}`);
      up.files.forEach((f) => cur.files.add(f));
      cur.goPackages.add(rule.goPackage);
    }
  }
  const units: Unit[] = [];
  const dataUnit: Unit = { key: "data", kind: "data", packages: [], goPackages: [] };
  for (const [name, info] of npm) {
    const goPackages = [...info.goPackages];
    if (info.kind === "data") {
      dataUnit.packages.push({ name, pinned: info.pinned, files: [] });
      for (const g of goPackages) if (!dataUnit.goPackages.includes(g)) dataUnit.goPackages.push(g);
      continue;
    }
    units.push({ key: slug(name), kind: info.kind, packages: [{ name, pinned: info.pinned, files: [...info.files] }], goPackages });
  }
  if (dataUnit.packages.length) units.push(dataUnit);
  units.push({ key: "tsgolint", kind: "tsgolint", packages: [], goPackages: [] });
  return units;
}

// Returns the new ports.json content with the given npm versions and tsgolint base applied.
export function bumpPorts(ports: Ports, versions: Record<string, string>, tsgolintBase?: string): Ports {
  const next: Ports = JSON.parse(JSON.stringify(ports));
  for (const rule of next.rules) {
    for (const up of rule.upstream) {
      if (versions[up.package] !== undefined) up.version = versions[up.package];
    }
  }
  if (tsgolintBase !== undefined) next.tsgolint.base = tsgolintBase;
  return next;
}

export interface TreeDiff {
  changed: string[];
  added: string[];
  removed: string[];
  same: string[];
}

// Compares the listed files of two extracted package roots. Only listed files count.
export function compareTrees(aRoot: string, bRoot: string, files: string[]): TreeDiff {
  const out: TreeDiff = { changed: [], added: [], removed: [], same: [] };
  for (const f of files) {
    const a = join(aRoot, f);
    const b = join(bRoot, f);
    const hasA = existsSync(a);
    const hasB = existsSync(b);
    if (hasA && hasB) {
      (readFileSync(a).equals(readFileSync(b)) ? out.same : out.changed).push(f);
    } else if (hasB) out.added.push(f);
    else if (hasA) out.removed.push(f);
  }
  return out;
}

export function renderBody(unit: Unit, from: string, to: string, diff: TreeDiff | null, diffText: string | null, extra: string[] = []): string {
  const lines: string[] = [];
  lines.push(`Automated by \`jos/watch.ts\` (monthly, \`jos-upstream-watch.yml\`).`, "");
  if (unit.kind === "tsgolint") {
    lines.push(`Merges upstream tsgolint \`${to}\` into \`jos\` (was \`${from}\`).`, "", ...extra);
    return lines.join("\n") + "\n";
  }
  if (unit.kind === "data") {
    lines.push("Regenerated `internal/rules/compat/table.go` with `internal/rules/compat/tools/gen.ts` against the newer data packages:", "", ...extra);
    lines.push("", "The workflow runs `go test ./internal/rules/compat/` on the regenerated table before it opens this PR.");
    return lines.join("\n") + "\n";
  }
  const name = unit.packages[0].name;
  lines.push(`\`${name}\`: ${from} -> ${to} (${unit.kind}).`, "");
  if (unit.kind === "owner-port") {
    lines.push(
      "This is a SONAR Source-Available licensed package. This PR lists the upstream file names that changed and bumps the version pin only.",
      "The port is updated by hand from the upstream source, read locally. Do not paste upstream source into this PR.",
      "",
      "Changed upstream files (names only):",
      "",
      ...(diff?.changed ?? []).map((f) => `- \`${f}\``),
      ...(diff?.added ?? []).map((f) => `- added: \`${f}\``),
      ...(diff?.removed ?? []).map((f) => `- removed: \`${f}\``),
    );
    return lines.join("\n") + "\n";
  }
  lines.push(
    `Upstream changes in the listed files (MIT/ISC). Port the change into the Go packages: ${unit.goPackages.map((p) => `\`${p}\``).join(", ")}.`,
    "",
    "Changed: " + (diff?.changed.map((f) => `\`${f}\``).join(", ") || "none"),
    "Added: " + (diff?.added.map((f) => `\`${f}\``).join(", ") || "none"),
    "Removed: " + (diff?.removed.map((f) => `\`${f}\``).join(", ") || "none"),
    "",
  );
  if (diffText) {
    const MAX = 55_000;
    const shown = diffText.length > MAX ? diffText.slice(0, MAX) + "\n[diff truncated, see the workflow artifact]\n" : diffText;
    lines.push("```diff", shown.trimEnd(), "```");
  }
  return lines.join("\n") + "\n";
}

// ---------- side effects ----------

export interface UnitReport {
  key: string;
  kind: UnitKind;
  status: "current" | "update" | "error";
  from: string;
  to: string | null;
  branch: string | null;
  title: string | null;
  changed: TreeDiff | null;
  goPackages: string[];
  notes: string[];
  error?: string;
}

async function run(cmd: string[], cwd?: string): Promise<{ code: number; stdout: string; stderr: string }> {
  const proc = Bun.spawn(cmd, { cwd, stdout: "pipe", stderr: "pipe" });
  const [stdout, stderr] = await Promise.all([new Response(proc.stdout).text(), new Response(proc.stderr).text()]);
  return { code: await proc.exited, stdout, stderr };
}

async function must(cmd: string[], cwd?: string): Promise<string> {
  const r = await run(cmd, cwd);
  if (r.code !== 0) throw new Error(`${cmd.join(" ")} failed (${r.code}): ${r.stderr.trim()}`);
  return r.stdout;
}

async function npmTime(pkg: string): Promise<Record<string, string>> {
  return JSON.parse(await must(["npm", "view", pkg, "time", "--json"]));
}

// Downloads one version and extracts it. Each version gets its own empty directory.
async function fetchVersion(pkg: string, version: string, work: string): Promise<string> {
  const packDir = join(work, "tarballs", `${slug(pkg)}-${version}`);
  const extractDir = join(work, "src", `${slug(pkg)}-${version}`);
  mkdirSync(packDir, { recursive: true });
  mkdirSync(extractDir, { recursive: true });
  const name = (await must(["npm", "pack", `${pkg}@${version}`, "--pack-destination", packDir])).trim().split("\n").pop()!;
  await must(["tar", "-xzf", join(packDir, name), "-C", extractDir, "--strip-components=1"]);
  return extractDir;
}

async function unifiedDiff(aRoot: string, bRoot: string, files: string[]): Promise<string> {
  const parts: string[] = [];
  for (const f of files) {
    const a = join(aRoot, f);
    const b = join(bRoot, f);
    const r = await run(["diff", "-u", "--label", `a/${f}`, "--label", `b/${f}`, existsSync(a) ? a : "/dev/null", existsSync(b) ? b : "/dev/null"]);
    if (r.code > 1) throw new Error(`diff ${f} failed: ${r.stderr}`);
    if (r.stdout) parts.push(r.stdout);
  }
  return parts.join("");
}

async function checkUnit(unit: Unit, now: Date, work: string): Promise<UnitReport> {
  const base = { key: unit.key, kind: unit.kind, goPackages: unit.goPackages, branch: null, title: null, changed: null, to: null, notes: [] as string[] };
  try {
    if (unit.kind === "tsgolint") {
      const tags = parseLsRemoteTags(await must(["git", "ls-remote", "--tags", "--refs", TSGOLINT_REPO]));
      const newest = newestTag(tags);
      const from = (JSON.parse(readFileSync(PORTS_PATH, "utf8")) as Ports).tsgolint.base;
      if (!newest || semverCompare(newest.slice(1), from.slice(1)) <= 0) return { ...base, status: "current", from, to: null };
      writeFileSync(join(work, "tsgolint.body.md"), renderBody(unit, from, newest, null, null));
      return { ...base, status: "update", from, to: newest, branch: branchFor(unit, newest), title: prTitle(unit, from, newest) };
    }
    if (unit.kind === "data") {
      const updates: string[] = [];
      const from: string[] = [];
      const notes: string[] = [];
      for (const p of unit.packages) {
        const time = await npmTime(p.name);
        // Data is applied within the major it is pinned to: a major bump changes what gen.ts reads. Majors are reported, not applied.
        const latest = latestEligible(time, now, MIN_RELEASE_AGE_MS, p.pinned);
        const newestMajor = latestEligible(time, now);
        if (newestMajor && newestMajor !== latest && isNewer(p.pinned, newestMajor)) notes.push(`${p.name} ${newestMajor} is a new major: not applied, review by hand`);
        from.push(`${p.name} ${p.pinned}`);
        if (isNewer(p.pinned, latest)) updates.push(`${p.name} ${latest}`);
      }
      if (!updates.length) return { ...base, status: "current", from: from.join(", "), to: null, notes };
      const to = new Date(now).toISOString().slice(0, 7);
      const list = updates.map((u) => `- ${u}`);
      writeFileSync(join(work, "data.body.md"), renderBody(unit, from.join(", "), updates.join(", "), null, null, [...list, ...notes.map((n) => `- note: ${n}`)]));
      return { ...base, status: "update", from: from.join(", "), to: updates.join(", "), branch: branchFor(unit, to), title: prTitle(unit, "", ""), notes };
    }
    const pkg = unit.packages[0];
    const latest = latestEligible(await npmTime(pkg.name), now);
    if (!isNewer(pkg.pinned, latest)) return { ...base, status: "current", from: pkg.pinned, to: null };
    const oldRoot = await fetchVersion(pkg.name, pkg.pinned, work);
    const newRoot = await fetchVersion(pkg.name, latest, work);
    const changed = compareTrees(oldRoot, newRoot, pkg.files);
    const report: UnitReport = {
      ...base,
      status: "update",
      from: pkg.pinned,
      to: latest,
      branch: branchFor(unit, latest),
      title: prTitle(unit, pkg.pinned, latest),
      changed,
    };
    if (unit.kind === "agent-port") {
      const diffText = await unifiedDiff(oldRoot, newRoot, [...changed.changed, ...changed.added, ...changed.removed]);
      writeFileSync(join(work, `${unit.key}.diff`), diffText);
      writeFileSync(join(work, `${unit.key}.body.md`), renderBody(unit, pkg.pinned, latest, changed, diffText));
    } else {
      writeFileSync(join(work, `${unit.key}.body.md`), renderBody(unit, pkg.pinned, latest, changed, null));
    }
    return report;
  } catch (err) {
    return { ...base, status: "error", from: "", error: (err as Error).message };
  }
}

export function renderMarkdown(reports: UnitReport[], dryRun: boolean): string {
  const out = [`# jos upstream watch${dryRun ? " (dry run)" : ""}`, ""];
  for (const r of reports) {
    out.push(`## ${r.key} (${r.kind}): ${r.status}`, "");
    if (r.error) out.push(`Error: ${r.error}`, "");
    else if (r.status === "update") {
      out.push(`${r.from} -> ${r.to}`, "");
      if (r.changed) {
        out.push(`Changed: ${r.changed.changed.join(", ") || "none"}`, `Added: ${r.changed.added.join(", ") || "none"}`, `Removed: ${r.changed.removed.join(", ") || "none"}`, "");
      }
      if (r.branch) out.push(`Branch: \`${r.branch}\``, `Title: ${r.title}`, "");
    } else out.push(`Pinned: ${r.from}`, "");
    for (const note of r.notes) out.push(`Note: ${note}`, "");
  }
  return out.join("\n");
}

async function main() {
  const args = process.argv.slice(2);
  const flag = (name: string) => args.includes(name);
  const value = (name: string) => {
    const i = args.indexOf(name);
    return i >= 0 ? args[i + 1] : undefined;
  };
  const dryRun = flag("--dry-run");
  const apply = flag("--apply");
  const only = value("--only");
  const out = value("--out") ?? mkdtempSync(join(tmpdir(), "jos-watch-"));
  mkdirSync(out, { recursive: true });
  const work = join(out, "work");
  mkdirSync(work, { recursive: true });
  const now = new Date();
  const ports = JSON.parse(readFileSync(PORTS_PATH, "utf8")) as Ports;
  const units = groupUnits(ports);

  if (apply) {
    if (!only) throw new Error("--apply needs --only <key>");
    const unit = units.find((u) => u.key === only);
    if (!unit) throw new Error(`no unit ${only}`);
    const rep = await checkUnit(unit, now, work);
    if (rep.status !== "update") throw new Error(`${only} has nothing to apply (${rep.status})`);
    if (unit.kind === "tsgolint") {
      writeFileSync(PORTS_PATH, JSON.stringify(bumpPorts(ports, {}, rep.to!), null, 2) + "\n");
    } else if (unit.kind === "data") {
      const versions: Record<string, string> = {};
      for (const p of unit.packages) {
        const latest = latestEligible(await npmTime(p.name), now, MIN_RELEASE_AGE_MS, p.pinned);
        if (latest) versions[p.name] = latest;
      }
      await regenerateCompatTable(versions, work);
      writeFileSync(PORTS_PATH, JSON.stringify(bumpPorts(ports, versions), null, 2) + "\n");
    } else {
      writeFileSync(PORTS_PATH, JSON.stringify(bumpPorts(ports, { [unit.packages[0].name]: rep.to! }), null, 2) + "\n");
    }
    console.log(`applied ${only}`);
    return;
  }

  const reports: UnitReport[] = [];
  for (const unit of units) reports.push(await checkUnit(unit, now, work));
  const summary = {
    generatedAt: now.toISOString(),
    dryRun,
    minReleaseAgeDays: MIN_RELEASE_AGE_MS / 86_400_000,
    tsgolintBase: ports.tsgolint.base,
    units: reports.map(({ changed, ...r }) => ({ ...r, changed: changed ? { changed: changed.changed, added: changed.added, removed: changed.removed } : null })),
  };
  writeFileSync(join(out, "summary.json"), JSON.stringify(summary, null, 2) + "\n");
  writeFileSync(join(out, "summary.md"), renderMarkdown(reports, dryRun));
  console.log(JSON.stringify(summary, null, 2));
  console.log(renderMarkdown(reports, dryRun));
  if (reports.some((r) => r.status === "error")) process.exitCode = 1;
}

// Regenerates internal/rules/compat/table.go with the compat generator, against
// the new data versions, installed into a temp dir (never into the repo).
async function regenerateCompatTable(versions: Record<string, string>, work: string) {
  const dir = join(work, "compat-data");
  mkdirSync(dir, { recursive: true });
  const pinned = { "eslint-plugin-compat": "7.0.2" };
  await Bun.write(join(dir, "package.json"), JSON.stringify({ private: true, dependencies: pinned, overrides: versions }, null, 2));
  await must(["npm", "install", "--no-audit", "--no-fund", "--ignore-scripts"], dir);
  const table = await must(["bun", "tools/gen.ts", join(dir, "node_modules/eslint-plugin-compat")], join(ROOT, "internal/rules/compat"));
  writeFileSync(join(ROOT, "internal/rules/compat/table.go"), table);
}

if (import.meta.main) {
  main().catch((err) => {
    console.error(err);
    process.exit(1);
  });
}
