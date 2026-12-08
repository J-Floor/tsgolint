// Differential generator for destination.go: runs the TS normalizeDestination logic
// (rules/S1101/destination.ts) on Node's `new URL` and writes destination_cases.json.
// Usage: node gen.js > destination_cases.json  (reference: Node v26.12.1)
// Inputs containing non-ASCII characters are skipped (IDNA is a documented divergence).
const A = 'https://sonarjs-placeholder-a.invalid/';
const B = 'https://sonarjs-placeholder-b.invalid/';
const parse = (h, b) => { try { return new URL(h, b); } catch { return undefined; } };
function norm(href) {
  const url = parse(href, A), other = parse(href, B);
  if (!url || !other) return href;
  const ind = url.host === other.host;
  const scheme = ind ? (url.protocol === 'https:' ? 'http:' : url.protocol) : '';
  const authority = ind && url.host ? `//${url.host}` : '';
  const keep = /^#[!/]/.test(url.hash);
  return `${scheme}${authority}${url.pathname}${url.search}${keep ? url.hash : ''}`;
}
const inputs = new Set([
  'http://[0:0:0:0:0:0:0:1]/', 'http://[::1]/', 'http://[::ffff:1.2.3.4]/', 'http://[::ffff:102:304]/',
  'http://[::0]/', 'http://[::]/', 'http://[1:0:0:2:0:0:0:3]/', 'http://[1:0:0:2::3]/', 'http://[v1.x]/',
  'http://[$]', 'ws:[v1.x]/a', 'foo://[::ZZ]', 'foo://[::1]/x', 'http://[1::2::3]/', 'http://[ABCD::EF01]/',
  'http://%ff/', '/\\%80b', 'ws:x(b.org80@}%80', 'http://%41.com/', 'http://a b/', 'http://a^b/', 'http://a|b/',
  'foo:a b  ?q', 'foo:a  #h', 'foo:- ?', 'foo:a  ?q#h', 'foo:a%20 ?x', 'foo:a \t?q', 'foo:a ?q', 'foo: #',
  'http://0x7f.1/', 'http://1.2.3/', 'http://1.2.3.256/', 'http://127.0.0.1:80/', 'https://x:443/p',
  'foo://HOST:8080/a', 'foo://Ho%41st/', 'file:///C|/x', '//cdn.example.com/w', '  //h/p', 'https:pricing',
  '/a/../b/./c', 'mailto:a@b.c', 'javascript:void(0)', '#frag', '?q=1', '/app#/x', '/app#!x', '/p#a',
]);
let seed = 12345;
const rnd = n => (seed = (seed * 1103515245 + 12345) & 0x7fffffff) % n;
const toks = ['http:', 'https:', 'ws:', 'foo:', 'file:', '//', '/', '\\', '[', ']', ':', '::', '1', '0', 'a', 'B',
  'ff', '.', '..', '%', '%41', '%zz', '@', '?', '#', ' ', 'x.com', '1.2.3.4', '::1', 'xn', '80', '-', '_', '~', '^', '`', '{', '}', '|', '<', '>', '"', "'"];
for (let i = 0; i < 6000; i++) {
  let s = '';
  for (let n = 1 + rnd(7); n > 0; n--) s += toks[rnd(toks.length)];
  inputs.add(s);
}
const out = [];
for (const h of inputs) {
  if (/[^\x00-\x7f]/.test(h)) continue;
  out.push([h, norm(h)]);
}
console.log(JSON.stringify(out));
