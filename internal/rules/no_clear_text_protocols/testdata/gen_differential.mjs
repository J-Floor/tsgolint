import fs from 'node:fs';
const pkg = process.argv[2];
const exclusions = JSON.parse(fs.readFileSync(pkg + '/cleartext-protocol-exclusions.json', 'utf8'));
const corpus = JSON.parse(fs.readFileSync(pkg + '/cleartext-protocol-corpus.json', 'utf8'));
const CLEARTEXT_PROTOCOLS = exclusions.cleartextProtocols;
const HOST_PATTERNS = Object.values(exclusions.hostPatterns).map(
  pattern => new RegExp(pattern, exclusions.match.hostPatterns.caseInsensitive ? 'i' : ''),
);
const SAFE_URL_PREFIXES = exclusions.safeUrlPrefixes.map(prefix =>
  exclusions.match.safeUrlPrefixes.caseInsensitive ? prefix.toLowerCase() : prefix,
);
const CLEARTEXT_AUTHORITY = new RegExp(
  String.raw`^(?:${CLEARTEXT_PROTOCOLS.map(protocol => protocol.replace('://', '')).join('|')}):\/\/(?:[^@\t\n\v\f\r /?#]*@)?([^\t\n\v\f\r /?#]+)`,
  'i',
);
const JAVA_WHITESPACE =
  /[\t-\r\u001c-\u0020\u1680\u2000-\u2006\u2008-\u200a\u2028\u2029\u205f\u3000]/;
const JAVA_MAX_INTEGER = 2_147_483_647;
function isSafeWithoutTls(value) {
  const stripped = stripJavaWhitespace(value);
  const lower = stripped.toLowerCase();
  const prefixTarget = exclusions.match.safeUrlPrefixes.caseInsensitive ? lower : stripped;
  if (
    !CLEARTEXT_PROTOCOLS.some(protocol => lower.startsWith(protocol)) ||
    SAFE_URL_PREFIXES.some(prefix => prefixTarget.startsWith(prefix))
  ) {
    return true;
  }
  const match = CLEARTEXT_AUTHORITY.exec(stripped);
  if (!match) return false;
  const authority = match[1];
  if (HOST_PATTERNS.some(pattern => pattern.test(authority))) return true;
  const rawAuthority = stripped.split('://', 2)[1].split(/[/?#]/, 1)[0];
  const singleLabel = /^(?:[^@]*@)?([a-z\d](?:[a-z\d-]*[a-z\d])?)(?::(\d*))?$/i.exec(rawAuthority);
  return (
    singleLabel !== null &&
    !/^(?:\d+|0x[\da-f]+)$/i.test(singleLabel[1]) &&
    Number(singleLabel[2] ?? 0) <= JAVA_MAX_INTEGER &&
    !/[\p{Cc}\p{Z}<>"\\^`{|}]|%(?![\da-f]{2})/iu.test(rawAuthority) &&
    !/[[\]]/.test(rawAuthority)
  );
}
function stripJavaWhitespace(value) {
  let start = 0; let end = value.length;
  while (start < end && JAVA_WHITESPACE.test(value[start])) start++;
  while (end > start && JAVA_WHITESPACE.test(value[end - 1])) end--;
  return value.slice(start, end);
}
// deterministic pseudo-random
let seed = 12345;
const rnd = n => { seed = (seed * 1103515245 + 12345) & 0x7fffffff; return seed % n; };
const alphabet = ['a','B','k','K','s','S','\u017f','\u212a','\u0130','0','9','-','_','.',':','@','/','?','#','[',']','%','%4','%zz','%41',' ','\t','\n','\u00a0','\u2003','<','>','"','\\','^','`','{','|','}','x','0x','é','\u{1F600}','\u0000','\u007f','\u0085'];
const inputs = new Set([...corpus.safeUrls, ...corpus.unsafeUrls]);
const base = [...inputs];
for (const u of base) {
  inputs.add(u.toUpperCase()); inputs.add(' ' + u + '\t'); inputs.add('\u00a0' + u); inputs.add(u + '\u2003');
  for (let i = 0; i < 6; i++) {
    let s = u;
    const k = 1 + rnd(3);
    for (let j = 0; j < k; j++) {
      const pos = rnd(s.length + 1);
      const ch = alphabet[rnd(alphabet.length)];
      s = rnd(2) === 0 ? s.slice(0, pos) + ch + s.slice(pos) : s.slice(0, pos) + ch + s.slice(pos + 1);
    }
    inputs.add(s);
  }
}
for (const p of CLEARTEXT_PROTOCOLS) {
  for (const host of ['localhost','127.0.0.1','LocalHost','a','1','0x1f','a-b','a_b','-a','a-','my-service:80','my-service:2147483647','my-service:2147483648','my-service:99999999999999999999999','my-service:','user@host','@host','a@b@c','h[1]','host%41','host%4','host%','h\u017f','docker.internal','host.doc\u212aer.internal','\u017fchema.org', 'www.w3.org','İ','x:y']) {
    for (const rest of ['', '/', '/p', '?q', '#f', '/%xy', '/a b', '://c', '://example.com', '://x://y', ':80://c']) inputs.add(p + host + rest);
  }
}
for (const u of ['http://a:80://c','http://x@a:1://c','http://u:p@a:80://example.com','http://a://b://c','HTTP://a:80://c','http://my service://c']) inputs.add(u);
const out = [];
for (const s of inputs) if (s.isWellFormed()) out.push([s, isSafeWithoutTls(s)]);
fs.writeFileSync(process.argv[3], JSON.stringify(out));
console.log(out.length, out.filter(x=>x[1]).length);
