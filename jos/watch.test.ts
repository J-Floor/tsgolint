import { describe, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import {
  MIN_RELEASE_AGE_MS,
  branchFor,
  bumpPorts,
  compareTrees,
  groupUnits,
  latestEligible,
  newestTag,
  parseLsRemoteTags,
  prTitle,
  renderBody,
  semverCompare,
  slug,
  type Ports,
  type Unit,
} from "./watch";

const NOW = new Date("2026-12-08T06:00:00Z");
const daysAgo = (d: number) => new Date(NOW.getTime() - d * 86_400_000).toISOString();

describe("latestEligible", () => {
  test("skips versions younger than 7 days and prereleases", () => {
    const time = {
      created: daysAgo(900),
      modified: daysAgo(1),
      "1.0.0": daysAgo(100),
      "1.1.0": daysAgo(30),
      "1.2.0": daysAgo(3), // too young
      "1.3.0-beta.1": daysAgo(60), // prerelease
    };
    expect(latestEligible(time, NOW)).toBe("1.1.0");
  });

  test("exact 7-day boundary is eligible", () => {
    const time = { "2.0.0": new Date(NOW.getTime() - MIN_RELEASE_AGE_MS).toISOString() };
    expect(latestEligible(time, NOW)).toBe("2.0.0");
  });

  test("picks the highest semver, not the latest publish", () => {
    const time = { "0.9.10": daysAgo(50), "0.9.9": daysAgo(20) };
    expect(latestEligible(time, NOW)).toBe("0.9.10");
  });

  test("sameMajorAs keeps data updates inside the pinned major", () => {
    const time = { "5.7.6": daysAgo(90), "5.8.0": daysAgo(40), "8.1.11": daysAgo(20) };
    expect(latestEligible(time, NOW, MIN_RELEASE_AGE_MS, "5.7.6")).toBe("5.8.0");
    expect(latestEligible(time, NOW)).toBe("8.1.11");
  });

  test("null when nothing is old enough", () => {
    expect(latestEligible({ "1.0.0": daysAgo(1) }, NOW)).toBeNull();
  });
});

describe("semver", () => {
  test("compares numerically", () => {
    expect(semverCompare("7.0.2009", "7.0.2005")).toBeGreaterThan(0);
    expect(semverCompare("1.0.30001816", "1.0.30001829")).toBeLessThan(0);
    expect(semverCompare("80.0.0", "80.0.0")).toBe(0);
  });
  test("rejects non-stable input", () => {
    expect(() => semverCompare("1.0.0-rc1", "1.0.0")).toThrow();
  });
});

describe("tags", () => {
  test("newestTag ignores peeled and non-v tags", () => {
    expect(newestTag(["v7.0.2005", "v7.0.2009", "v7.0.2010-rc1", "latest", "v7.0.2008"])).toBe("v7.0.2009");
  });
  test("parseLsRemoteTags reads ls-remote output", () => {
    const out = "abc\trefs/tags/v7.0.2009\ndef\trefs/tags/v7.0.2010\n";
    expect(parseLsRemoteTags(out)).toEqual(["v7.0.2009", "v7.0.2010"]);
  });
});

const ports: Ports = {
  tsgolint: { upstream: "https://github.com/oxc-project/tsgolint", base: "v7.0.2009" },
  rules: [
    {
      goRule: "solid-prefer-for",
      goPackage: "internal/rules/solid_prefer_for",
      kind: "agent-port",
      upstream: [{ package: "eslint-plugin-solid", version: "0.20.1", kind: "agent-port", files: ["src/rules/prefer-for.ts"] }],
    },
    {
      goRule: "solid-validate-jsx-nesting",
      goPackage: "internal/rules/solid_validate_jsx_nesting",
      kind: "agent-port",
      upstream: [
        { package: "eslint-plugin-solid", version: "0.20.1", kind: "agent-port", files: ["src/rules/validate-jsx-nesting.ts"] },
        { package: "validate-html-nesting", version: "1.2.4", kind: "agent-port", files: ["src/index.js"] },
      ],
    },
    {
      goRule: "compat",
      goPackage: "internal/rules/compat",
      kind: "agent-port",
      upstream: [
        { package: "eslint-plugin-compat", version: "7.0.2", kind: "agent-port", files: ["lib/esm/src/rules/compat.js"] },
        { package: "caniuse-lite", version: "1.0.30001816", kind: "data", files: [] },
        { package: "globals", version: "15.15.0", kind: "data", files: [] },
      ],
    },
    {
      goRule: "no-ignored-return",
      goPackage: "internal/rules/no_ignored_return",
      kind: "owner-port",
      sonarCode: "S2201",
      upstream: [{ package: "eslint-plugin-sonarjs", version: "4.2.3", kind: "owner-port", files: ["cjs/S2201/rule.js"] }],
    },
    { goRule: "ambient-in-dts", goPackage: "internal/rules/ambient_in_dts", kind: "jos", upstream: [] },
  ],
};

describe("groupUnits", () => {
  const units = groupUnits(ports);
  test("one unit per npm package, data packages together, plus tsgolint", () => {
    expect(units.map((u) => u.key)).toEqual(["eslint-plugin-solid", "validate-html-nesting", "eslint-plugin-compat", "eslint-plugin-sonarjs", "data", "tsgolint"]);
  });
  test("files are unioned per package and goPackages collected", () => {
    const solid = units.find((u) => u.key === "eslint-plugin-solid") as Unit;
    expect(solid.packages[0].files.sort()).toEqual(["src/rules/prefer-for.ts", "src/rules/validate-jsx-nesting.ts"].sort());
    expect(solid.goPackages.sort()).toEqual(["internal/rules/solid_prefer_for", "internal/rules/solid_validate_jsx_nesting"]);
  });
  test("data unit holds the data packages", () => {
    const data = units.find((u) => u.key === "data") as Unit;
    expect(data.kind).toBe("data");
    expect(data.packages.map((p) => p.name)).toEqual(["caniuse-lite", "globals"]);
  });
  test("a package pinned at two versions is an error", () => {
    const bad: Ports = JSON.parse(JSON.stringify(ports));
    bad.rules[1].upstream[0].version = "0.20.2";
    expect(() => groupUnits(bad)).toThrow(/pinned at/);
  });
});

describe("branch, title, bumps", () => {
  const units = groupUnits(ports);
  test("branch and title shapes", () => {
    const sonar = units.find((u) => u.key === "eslint-plugin-sonarjs") as Unit;
    expect(branchFor(sonar, "4.3.0")).toBe("jos-watch/eslint-plugin-sonarjs-4.3.0");
    expect(prTitle(sonar, "4.2.3", "4.3.0")).toBe("chore(port): eslint-plugin-sonarjs 4.2.3 -> 4.3.0");
    expect(slug("@eslint-community/eslint-plugin-eslint-comments")).toBe("eslint-community-eslint-plugin-eslint-comments");
    const tsg = units.find((u) => u.kind === "tsgolint") as Unit;
    expect(branchFor(tsg, "v7.0.2010")).toBe("jos-watch/tsgolint-v7.0.2010");
  });
  test("bumpPorts changes only the named pins and the tsgolint base", () => {
    const next = bumpPorts(ports, { "eslint-plugin-solid": "0.21.0" }, "v7.0.2010");
    expect(next.rules[0].upstream[0].version).toBe("0.21.0");
    expect(next.rules[2].upstream[0].version).toBe("7.0.2");
    expect(next.tsgolint.base).toBe("v7.0.2010");
    expect(ports.rules[0].upstream[0].version).toBe("0.20.1");
  });
});

describe("compareTrees and renderBody", () => {
  test("only listed files are compared", () => {
    const root = mkdtempSync(join(tmpdir(), "watch-test-"));
    const a = join(root, "a");
    const b = join(root, "b");
    for (const d of [a, b]) mkdirSync(join(d, "src"), { recursive: true });
    writeFileSync(join(a, "src/x.ts"), "one");
    writeFileSync(join(b, "src/x.ts"), "two");
    writeFileSync(join(a, "src/gone.ts"), "x");
    writeFileSync(join(b, "src/new.ts"), "x");
    writeFileSync(join(a, "src/same.ts"), "s");
    writeFileSync(join(b, "src/same.ts"), "s");
    writeFileSync(join(b, "src/unlisted.ts"), "u");
    const d = compareTrees(a, b, ["src/x.ts", "src/gone.ts", "src/new.ts", "src/same.ts"]);
    expect(d).toEqual({ changed: ["src/x.ts"], added: ["src/new.ts"], removed: ["src/gone.ts"], same: ["src/same.ts"] });
  });

  test("owner-port body lists names and never carries a diff", () => {
    const sonar = groupUnits(ports).find((u) => u.key === "eslint-plugin-sonarjs") as Unit;
    const body = renderBody(sonar, "4.2.3", "4.3.0", { changed: ["cjs/S2201/rule.js"], added: [], removed: [], same: [] }, "+ secret upstream line");
    expect(body).toContain("`cjs/S2201/rule.js`");
    expect(body).not.toContain("secret upstream line");
    expect(body).not.toContain("```diff");
  });

  test("agent-port body carries the diff", () => {
    const solid = groupUnits(ports).find((u) => u.key === "eslint-plugin-solid") as Unit;
    const body = renderBody(solid, "0.20.1", "0.20.2", { changed: ["src/rules/prefer-for.ts"], added: [], removed: [], same: [] }, "-a\n+b\n");
    expect(body).toContain("```diff");
    expect(body).toContain("+b");
  });
});

describe("ports.json integrity", () => {
  const real = JSON.parse(readFileSync(join(import.meta.dir, "ports.json"), "utf8")) as Ports;
  test("every rule has a goPackage that exists", () => {
    for (const r of real.rules) {
      const dir = join(import.meta.dir, "..", r.goPackage);
      const goFiles = readdirSync(dir).filter((f) => f.endsWith(".go") && !f.endsWith("_test.go"));
      expect(goFiles.length).toBeGreaterThan(0);
    }
  });
  test("units group without drift", () => {
    expect(() => groupUnits(real)).not.toThrow();
  });
  test("owner-port rules are exactly the sonar set and carry a sonarCode", () => {
    const owner = real.rules.filter((r) => r.kind === "owner-port");
    expect(owner.length).toBe(86);
    expect(owner.every((r) => /^S\d+$/.test(r.sonarCode ?? ""))).toBe(true);
    expect(owner.every((r) => r.upstream.every((u) => u.kind === "owner-port"))).toBe(true);
  });
  test("jos rules have no upstream, others do", () => {
    for (const r of real.rules) {
      if (r.kind === "jos") expect(r.upstream).toEqual([]);
      else expect(r.upstream.length).toBeGreaterThan(0);
    }
  });
});
