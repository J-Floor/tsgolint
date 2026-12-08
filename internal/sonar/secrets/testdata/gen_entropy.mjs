// Regenerates entropy_differential.json under Node (seeded, deterministic): node gen_entropy.mjs
// It holds Math.log(c/n) for 1<=c<=n<=100 and shannonEntropy (SonarJS rules/helpers/entropy.ts) for sample strings.
import fs from 'node:fs';
import { fileURLToPath } from 'node:url';
const here = fileURLToPath(new URL('.', import.meta.url));
function shannonEntropy(str) {
  if (!str) return 0;
  const len = str.length;
  const occurrences = {};
  for (const ch of str) occurrences[ch] = (occurrences[ch] ?? 0) + 1;
  return (
    Object.values(occurrences).map(c => c / len).map(f => -f * Math.log(f)).reduce((a, e) => a + e, 0) / Math.log(2)
  );
}
const logs = [];
for (let n = 1; n <= 100; n++) for (let c = 1; c <= n; c++) logs.push([c, n, Math.log(c / n)]);
let seed = 424242;
const rnd = () => {
  // mulberry32
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
};
const strings = new Set(['', 'a', 'aaaaabbbbbbbbbbbbb', 'xK9#mP2$vL5nQ8wR', '0123456789abcdef9876', '😀😀a', 'é😀x9']);
const alphabets = ['ab', 'abc', 'ab1', 'abcdefghij0123456789', 'aé😀1#'];
while (strings.size < 4000) {
  const al = [...alphabets[Math.floor(rnd() * alphabets.length)]];
  const n = 1 + Math.floor(rnd() * 40);
  let s = '';
  for (let i = 0; i < n; i++) s += al[Math.floor(rnd() * al.length)];
  strings.add(s);
}
fs.writeFileSync(
  here + 'entropy_differential.json',
  JSON.stringify({ logs, entropy: [...strings].map(s => [s, shannonEntropy(s)]) }),
);
