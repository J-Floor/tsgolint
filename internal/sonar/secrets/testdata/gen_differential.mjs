// Regenerates differential.json from ../secret-patterns.json and secret-exclusion-corpus.json under Node (seeded, deterministic): node gen_differential.mjs
import fs from 'node:fs';
import {fileURLToPath} from 'node:url';
const here=fileURLToPath(new URL('.', import.meta.url));
const dir=here+'../';
const sp=JSON.parse(fs.readFileSync(dir+'secret-patterns.json','utf8'));
const corpus=JSON.parse(fs.readFileSync(here+'secret-exclusion-corpus.json','utf8'));
const pats=sp.patternGroups.flatMap(g=>g.patterns);
const res=pats.map(p=>new RegExp(p,'i'));
const exact=new Set(sp.exactMatchGroups.flatMap(g=>g.values.map(v=>v.toLowerCase())));
let seed=12345; const rnd=()=>{seed=(seed*1103515245+12345)&0x7fffffff;return seed/0x7fffffff};
const alpha=[...'aAsSkKbB0159.-/:_$#{}()[]<>%\\`@=*~^+ \t\n\r',' ','\u2028','\u2029','\u00a0','\u3000','\ufeff','\u180e','\u017f','\u212a','😀','é','ı','İ','ᾀ','ᾈ','ǆ','ǅ','Ǆ','ß','ſ'];
const frags=['env','ENV','getenv','Environ','process.env.','config[','todo','TODO ','fixme','pass','password','p@ssword','secret','test','vault[','arn:aws:secretsmanager:','op:/','encrypted:','enc{','enc[','{cipher}','${','${X}','#{','((','))','__','http://','1.2.3','v1.2.3-rc.1+b','>=1.0.0','/a/b/c','<foo>','%x%','%(x)s','@f()','...','aaaa','AaAa','ſſſſ','your','my','abc','Read-Host','sample','ſample','tokeN','KKKK','ᾀᾈᾀᾈ','ǆǅǄǆ'];
const inputs=new Set(['',' ','abcde','abcdef','😀😀','😀😀😀','\n','a\n','aaaa\n','aaa\naaa','\u2028','abc\u2029','ſample','sample','SAMPLE','Kelvin','tokeK','str\u0130ng','STRING','Token','TOKEN','ſecret','\u212aelvin','ſſſſ','KKKK','kKkK','sSsS','ǆǅǄǆ','ᾀᾈᾀᾈ','ᾀᾀᾀᾀ','ßßßß','ıIıI','iIiI','éÉéÉ','op:/a b','op:/a\u00a0b','op:/ a','op:/\u3000','op:/\ufeff','op:/\u180e','http://a b','http://a\u00a0b','http://a\ufeffb','http://a\u180eb','x://\u2028']);
for(const c of corpus.knownNonSecrets) inputs.add(c.value);
for(const v of corpus.secretCandidates) inputs.add(v);
for(const v of [...inputs]){inputs.add(v.toUpperCase());inputs.add(v+'\n');inputs.add('\u00a0'+v);inputs.add(v.replace(/s/g,'ſ'));inputs.add(v.replace(/k/gi,'\u212a'))}
for(let i=0;i<2500;i++){let s='';const n=Math.floor(rnd()*9);for(let j=0;j<n;j++) s+=alpha[Math.floor(rnd()*alpha.length)];inputs.add(s)}
for(let i=0;i<2500;i++){let s='';const n=1+Math.floor(rnd()*3);for(let j=0;j<n;j++){s+=rnd()<0.7?frags[Math.floor(rnd()*frags.length)]:alpha[Math.floor(rnd()*alpha.length)]} inputs.add(s)}
const out=[...inputs].map(v=>({v,m:res.map((r,i)=>r.test(v)?i:-1).filter(i=>i>=0),e:exact.has(v.toLowerCase())}));
fs.writeFileSync(here+'differential.json',JSON.stringify({patterns:pats,cases:out}));
console.log(out.length, out.filter(o=>o.m.length).length, new Set(out.flatMap(o=>o.m)).size, pats.length);
