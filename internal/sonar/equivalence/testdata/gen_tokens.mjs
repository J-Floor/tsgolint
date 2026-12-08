// Generates testdata/tokens.golden.json: the typescript-estree token list of every
// snippet in corpus.json. Run (needs @typescript-eslint/typescript-estree):
//   NODE_PATH=<dir containing node_modules> node gen_tokens.mjs
// The committed golden file was produced with @typescript-eslint/typescript-estree 8.74.0
// (the version SonarJS pins at 7d097df4; the parser SonarJS runs its rules with: ESLint `sourceCode.getTokens` returns
// `ast.tokens`). Ranges are converted from UTF-16 offsets to UTF-8 byte offsets.
import { createRequire } from 'node:module';
import { readFileSync, writeFileSync } from 'node:fs';
const require = createRequire(process.env.TS_ESTREE_FROM ?? import.meta.url);
const { parse } = require('@typescript-eslint/typescript-estree');
const corpus = JSON.parse(readFileSync(new URL('./corpus.json', import.meta.url)));
const out = [];
for (const c of corpus) {
  const ast = parse(c.code, { tokens: true, range: true, comment: true, jsx: c.file.endsWith('x'), filePath: c.file });
  const b = i => Buffer.byteLength(c.code.slice(0, i), 'utf8');
  out.push({
    name: c.name,
    tokens: ast.tokens.map(t => [t.type, t.value, b(t.range[0]), b(t.range[1])]),
  });
}
writeFileSync(new URL('./tokens.golden.json', import.meta.url), JSON.stringify(out, null, 1).replace(/[\u007f-\uffff]/g, c => '\\u' + c.charCodeAt(0).toString(16).padStart(4, '0')));
