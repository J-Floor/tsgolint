// Package restricted_syntax_fixtures is the shared corpus for the Go ports of
// J-OS's eslint-js/no-restricted-syntax selectors (the oxlint runner's rule). Each
// case is one line of J-OS-oxlint's probe, run through oxlint 1.95 with every
// selector on. Hits are oxlint's own findings for that case: the expected
// output of the ports, which the rule tests check.
//
// The probe covers the ESTree shapes the selectors depend on: parentheses,
// TypeScript wrappers, optional chains, property key kinds, ternary and logical
// branches, and member forms. Columns are 1-based, as oxlint and tsgolint's
// rule tester report them.
package restricted_syntax_fixtures

// Hit is one expected finding: the message id of the port that reports it.
type Hit struct {
	Family string
	Line   int
	Column int
}

// Case is one source text and the hits each port must report on it.
type Case struct {
	Name     string
	FileName string
	Code     string
	Hits     []Hit
}

// Families are the message ids, one per port.
const (
	InlineStyle     = "inlineStyle"
	CastToObject    = "castToObject"
	NoTry           = "noTry"
	NoThrow         = "noThrow"
	NoPromiseReject = "noPromiseReject"
	DataMorph       = "dataMorph"
	BackendID       = "backendId"
)

// Cases are the probe lines, in file order.
var Cases = []Case{
	{Name: "probe.tsx:1", FileName: "case.tsx", Code: "const a: any = {};", Hits: nil},
	{Name: "probe.tsx:2", FileName: "case.tsx", Code: "const b: any = {};", Hits: nil},
	{Name: "probe.tsx:3", FileName: "case.tsx", Code: "const c: any = {};", Hits: nil},
	{Name: "probe.tsx:4", FileName: "case.tsx", Code: "export const e1 = <div style=\"color: red\" />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 24}}},
	{Name: "probe.tsx:5", FileName: "case.tsx", Code: "export const e2 = <div style={(a)} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe.tsx:6", FileName: "case.tsx", Code: "export const e3 = <div style={(a) as any} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 31}}},
	{Name: "probe.tsx:7", FileName: "case.tsx", Code: "export const e4 = <div style={{ color: \"red\" } as const} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 31}, {Family: InlineStyle, Line: 1, Column: 33}}},
	{Name: "probe.tsx:8", FileName: "case.tsx", Code: "export const e5 = <div style={{ \"--x\": \"1\", \"color\": \"red\" }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 45}}},
	{Name: "probe.tsx:9", FileName: "case.tsx", Code: "export const e6 = <div style={{ [`--${a}`]: 1 }} />;", Hits: nil},
	{Name: "probe.tsx:10", FileName: "case.tsx", Code: "export const e7 = <div style={{ [`${a}`]: 1 }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 33}}},
	{Name: "probe.tsx:11", FileName: "case.tsx", Code: "export const e8 = <div style={{ [\"--x\"]: 1 }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 33}}},
	{Name: "probe.tsx:12", FileName: "case.tsx", Code: "export const e9 = <div style={{ [a]: 1 }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 33}}},
	{Name: "probe.tsx:13", FileName: "case.tsx", Code: "export const e10 = <div style={{ 0: \"1\" }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 34}}},
	{Name: "probe.tsx:14", FileName: "case.tsx", Code: "export const e11 = <div style={{ \"--x\": \"1\" }} />;", Hits: nil},
	{Name: "probe.tsx:15", FileName: "case.tsx", Code: "export const e12 = <div style={{ color: a }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 34}}},
	{Name: "probe.tsx:16", FileName: "case.tsx", Code: "export const e13 = <div style={{ ...a, \"--y\": 1 }} />;", Hits: nil},
	{Name: "probe.tsx:17", FileName: "case.tsx", Code: "export const e14 = <div style={{ get x() { return 1; } }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 34}}},
	{Name: "probe.tsx:18", FileName: "case.tsx", Code: "export const e15 = <div style={{ m() { return 1; } }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 34}}},
	{Name: "probe.tsx:19", FileName: "case.tsx", Code: "export const e16 = <div style={a ? { \"--x\": \"1\" } : undefined} />;", Hits: nil},
	{Name: "probe.tsx:20", FileName: "case.tsx", Code: "export const e17 = <div style={a ? \"red\" : undefined} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}}},
	{Name: "probe.tsx:21", FileName: "case.tsx", Code: "export const e18 = <div style={a ? b : c} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}, {Family: InlineStyle, Line: 1, Column: 40}}},
	{Name: "probe.tsx:22", FileName: "case.tsx", Code: "export const e19 = <div style={a ? a.b : null} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}, {Family: InlineStyle, Line: 1, Column: 42}}},
	{Name: "probe.tsx:23", FileName: "case.tsx", Code: "export const e20 = <div style={a ? a?.b : undefined} />;", Hits: nil},
	{Name: "probe.tsx:24", FileName: "case.tsx", Code: "export const e21 = <div style={a ? f() : undefined} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}}},
	{Name: "probe.tsx:25", FileName: "case.tsx", Code: "export const e22 = <div style={a ? f?.() : undefined} />;", Hits: nil},
	{Name: "probe.tsx:26", FileName: "case.tsx", Code: "export const e23 = <div style={a ? import(\"x\") : undefined} />;", Hits: nil},
	{Name: "probe.tsx:27", FileName: "case.tsx", Code: "export const e24 = <div style={a ? new X() : undefined} />;", Hits: nil},
	{Name: "probe.tsx:28", FileName: "case.tsx", Code: "export const e25 = <div style={a ? `x` : undefined} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}}},
	{Name: "probe.tsx:29", FileName: "case.tsx", Code: "export const e26 = <div style={a ? (b) : undefined} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 37}}},
	{Name: "probe.tsx:30", FileName: "case.tsx", Code: "export const e27 = <div style={a ? undefined : b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 48}}},
	{Name: "probe.tsx:31", FileName: "case.tsx", Code: "export const e28 = <div style={a && b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 37}}},
	{Name: "probe.tsx:32", FileName: "case.tsx", Code: "export const e29 = <div style={a && \"x\" && c} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 44}}},
	{Name: "probe.tsx:33", FileName: "case.tsx", Code: "export const e30 = <div style={a || undefined} />;", Hits: nil},
	{Name: "probe.tsx:34", FileName: "case.tsx", Code: "export const e31 = <div style={a ?? b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 37}}},
	{Name: "probe.tsx:35", FileName: "case.tsx", Code: "export const e32 = <div style={a && {}} />;", Hits: nil},
	{Name: "probe.tsx:36", FileName: "case.tsx", Code: "export const e33 = <div style={a && (b.c)} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 38}}},
	{Name: "probe.tsx:37", FileName: "case.tsx", Code: "export const e34 = <div style={a = b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe.tsx:38", FileName: "case.tsx", Code: "export const e36 = <div style={makeStyle({ color: \"red\" })} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}, {Family: InlineStyle, Line: 1, Column: 44}}},
	{Name: "probe.tsx:39", FileName: "case.tsx", Code: "export const e37 = <div style={{ outer: { inner: 1 } }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 34}, {Family: InlineStyle, Line: 1, Column: 43}}},
	{Name: "probe.tsx:40", FileName: "case.tsx", Code: "export const e38 = <div style={{ \"--a\": { color: \"red\" } }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 43}}},
	{Name: "probe.tsx:41", FileName: "case.tsx", Code: "export const e39 = <div style={`--x`} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe.tsx:42", FileName: "case.tsx", Code: "export const e40 = <div style={(a ? { \"--x\": 1 } : b)} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 52}}},
	{Name: "probe.tsx:43", FileName: "case.tsx", Code: "export const e41 = <div style:color=\"red\" />;", Hits: nil},
	{Name: "probe.tsx:44", FileName: "case.tsx", Code: "export const e42 = <div attr:data-morph-x=\"1\" />;", Hits: nil},
	{Name: "probe.tsx:45", FileName: "case.tsx", Code: "export const e43 = <div data-morph-x=\"1\" />;", Hits: []Hit{{Family: DataMorph, Line: 1, Column: 25}}},
	{Name: "probe.tsx:46", FileName: "case.tsx", Code: "export const e44 = <div data-morph-x={a} />;", Hits: []Hit{{Family: DataMorph, Line: 1, Column: 25}}},
	{Name: "probe.tsx:47", FileName: "case.tsx", Code: "export const e45 = <div data-other=\"1\" />;", Hits: nil},
	{Name: "probe.tsx:48", FileName: "case.tsx", Code: "export const e46 = <div style />;", Hits: nil},
	{Name: "probe.tsx:49", FileName: "case.tsx", Code: "export const e47 = <div style={a ? b.c : undefined} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}}},
	{Name: "probe.tsx:50", FileName: "case.tsx", Code: "export const e48 = <div style={a ? `t${b}` : undefined} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}}},
	{Name: "probe.tsx:51", FileName: "case.tsx", Code: "export const e49 = <div style={a ? -1 : undefined} />;", Hits: nil},
	{Name: "probe.tsx:52", FileName: "case.tsx", Code: "export const e50 = <div style={a ? this : undefined} />;", Hits: nil},
	{Name: "probe.tsx:53", FileName: "case.tsx", Code: "export const k1 = a as object;", Hits: []Hit{{Family: CastToObject, Line: 1, Column: 24}}},
	{Name: "probe.tsx:54", FileName: "case.tsx", Code: "export const k2 = a as (object);", Hits: []Hit{{Family: CastToObject, Line: 1, Column: 25}}},
	{Name: "probe.tsx:55", FileName: "case.tsx", Code: "export const k3 = a as object[];", Hits: nil},
	{Name: "probe.tsx:56", FileName: "case.tsx", Code: "export const k4 = a as unknown as object;", Hits: []Hit{{Family: CastToObject, Line: 1, Column: 35}}},
	{Name: "probe.tsx:57", FileName: "case.tsx", Code: "export const k5 = a satisfies object;", Hits: nil},
	{Name: "probe.tsx:58", FileName: "case.tsx", Code: "export const k6 = a as object | null;", Hits: nil},
	{Name: "probe.tsx:59", FileName: "case.tsx", Code: "export const k7 = a as Object;", Hits: nil},
	{Name: "probe.tsx:60", FileName: "case.tsx", Code: "export const k8 = a as Record<string, object>;", Hits: nil},
	{Name: "probe.tsx:61", FileName: "case.tsx", Code: "export const k9 = a as (object | null);", Hits: nil},
	{Name: "probe.tsx:62", FileName: "case.tsx", Code: "try { a(); } catch { }", Hits: []Hit{{Family: NoTry, Line: 1, Column: 1}}},
	{Name: "probe.tsx:63", FileName: "case.tsx", Code: "try { a(); } finally { }", Hits: []Hit{{Family: NoTry, Line: 1, Column: 1}}},
	{Name: "probe.tsx:64", FileName: "case.tsx", Code: "throw new Error(\"x\");", Hits: []Hit{{Family: NoThrow, Line: 1, Column: 1}}},
	{Name: "probe.tsx:65", FileName: "case.tsx", Code: "/* c */ throw new Error(\"y\");", Hits: []Hit{{Family: NoThrow, Line: 1, Column: 9}}},
	{Name: "probe.tsx:66", FileName: "case.tsx", Code: "export const t1 = () => { throw 1; };", Hits: []Hit{{Family: NoThrow, Line: 1, Column: 27}}},
	{Name: "probe.tsx:67", FileName: "case.tsx", Code: "const s1 = \"try { }\";", Hits: nil},
	{Name: "probe.tsx:68", FileName: "case.tsx", Code: "Promise.reject(new Error(\"x\"));", Hits: []Hit{{Family: NoPromiseReject, Line: 1, Column: 1}}},
	{Name: "probe.tsx:69", FileName: "case.tsx", Code: "(Promise).reject(a);", Hits: []Hit{{Family: NoPromiseReject, Line: 1, Column: 1}}},
	{Name: "probe.tsx:70", FileName: "case.tsx", Code: "Promise[\"reject\"](a);", Hits: nil},
	{Name: "probe.tsx:71", FileName: "case.tsx", Code: "Promise[reject](a);", Hits: []Hit{{Family: NoPromiseReject, Line: 1, Column: 1}}},
	{Name: "probe.tsx:72", FileName: "case.tsx", Code: "Promise.resolve(a);", Hits: nil},
	{Name: "probe.tsx:73", FileName: "case.tsx", Code: "Promise?.reject(a);", Hits: []Hit{{Family: NoPromiseReject, Line: 1, Column: 1}}},
	{Name: "probe.tsx:74", FileName: "case.tsx", Code: "Promise.reject.call(null, a);", Hits: nil},
	{Name: "probe.tsx:75", FileName: "case.tsx", Code: "export const i1 = a._id;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 19}}},
	{Name: "probe.tsx:76", FileName: "case.tsx", Code: "export const i2 = a?._id;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 19}}},
	{Name: "probe.tsx:77", FileName: "case.tsx", Code: "export const i3 = a[\"_id\"];", Hits: nil},
	{Name: "probe.tsx:78", FileName: "case.tsx", Code: "export const i4 = a[_id];", Hits: []Hit{{Family: BackendID, Line: 1, Column: 19}}},
	{Name: "probe.tsx:79", FileName: "case.tsx", Code: "export const i5 = a._idx;", Hits: nil},
	{Name: "probe.tsx:80", FileName: "case.tsx", Code: "export const i6 = (a)._id;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 19}}},
	{Name: "probe.tsx:81", FileName: "case.tsx", Code: "a._id = 1;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 1}}},
	{Name: "probe.tsx:82", FileName: "case.tsx", Code: "export const i7 = a!._id;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 19}}},
	{Name: "probe.tsx:83", FileName: "case.tsx", Code: "export const i8 = { _id: 1 };", Hits: nil},
	{Name: "probe.tsx:84", FileName: "case.tsx", Code: "export const i9 = this?.[\"x\"];", Hits: nil},
	{Name: "probe.tsx:85", FileName: "case.tsx", Code: "export const e51 = <div style={a ? { color: \"x\" } : b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 38}, {Family: InlineStyle, Line: 1, Column: 53}}},
	{Name: "probe.tsx:86", FileName: "case.tsx", Code: "export const e52 = <div style={{ color: \"x\" } || b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 34}, {Family: InlineStyle, Line: 1, Column: 50}}},
	{Name: "probe.tsx:87", FileName: "case.tsx", Code: "export const e53 = <div style={a && { color: \"x\" }} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 39}}},
	{Name: "probe.tsx:88", FileName: "case.tsx", Code: "export const e54 = <div style={{ \"color\": \"x\", \"--z\": 1 } as CSSProperties} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}, {Family: InlineStyle, Line: 1, Column: 34}}},
	{Name: "probe.tsx:89", FileName: "case.tsx", Code: "export const e55 = <div style={makeStyle({ \"--q\": 1 })} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe.tsx:90", FileName: "case.tsx", Code: "export const e56 = <div style={a ? b : (c)} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}, {Family: InlineStyle, Line: 1, Column: 41}}},
	{Name: "probe.tsx:91", FileName: "case.tsx", Code: "export const e57 = <div style={a ? undefined : undefined} />;", Hits: nil},
	{Name: "probe.tsx:92", FileName: "case.tsx", Code: "export const e58 = <div style={true} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe.tsx:93", FileName: "case.tsx", Code: "export const e59 = <div style={a ? true : false} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 36}, {Family: InlineStyle, Line: 1, Column: 43}}},
	{Name: "probe.tsx:94", FileName: "case.tsx", Code: "export const e60 = <div style={(a)?.b} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe.tsx:95", FileName: "case.tsx", Code: "export const i10 = a?.b._id;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 20}}},
	{Name: "probe.tsx:96", FileName: "case.tsx", Code: "export const i11 = a[\"_id\"]?.x;", Hits: nil},
	{Name: "probe.tsx:97", FileName: "case.tsx", Code: "export const e62 = <div style={a.b?.c} />;", Hits: []Hit{{Family: InlineStyle, Line: 1, Column: 32}}},
	{Name: "probe2.ts:1", FileName: "case.ts", Code: "const a: any = {};", Hits: nil},
	{Name: "probe2.ts:2", FileName: "case.ts", Code: "export const k5 = <object>a;", Hits: nil},
	{Name: "probe2.ts:3", FileName: "case.ts", Code: "export const k6 = <object>(a);", Hits: nil},
	{Name: "probe3.ts:1-2", FileName: "case.ts", Code: "class K { #_id = 1; m() { return this.#_id; } }\nexport const k = K;", Hits: []Hit{{Family: BackendID, Line: 1, Column: 34}}},
}
