const re=/[a-zA-Z0-9_.+/~$-]([a-zA-Z0-9_.+/=~$-]|\\\\\\\\(?![ntr"])){14,1022}[a-zA-Z0-9_.+/=~$-]/;
let seed=12345;function r(){seed=(seed*1103515245+12345)&0x7fffffff;return seed/0x7fffffff}
const pick=a=>a[Math.floor(r()*a.length)];
const parts=['a','b','=','\\','\\\\','\\\\\\\\','\\\\\\\\\\\\\\\\','\\\\\\\\\\','\\\\\\','n','t','r','"','é',' ','$','-','/','~','+','_','.','Z','9','\n','😀','ſ'];
const out=[];
for(let i=0;i<60000;i++){
 let n=Math.floor(r()*40);let s='';
 for(let j=0;j<n;j++){s+=r()<0.5?pick(['a','=','b']):pick(parts)}
 out.push(s);
}
// boundaries
for(const body of ['a','=','\\\\\\\\']){
 for(const L of [13,14,15,16,17,1020,1021,1022,1023,1024,1025,1026]){
  for(const pre of ['','=','\\\\\\\\','"','a']){ for(const post of ['','=','\\\\\\\\','\\\\\\\\n','\\','\\\\\\\\\\','a','"']){
   out.push(pre+'a'+body.repeat(L)+post); out.push(pre+'='+body.repeat(L)+'a'+post);out.push(pre+body.repeat(L)+post);
   out.push(pre+'a'+body.repeat(L)+'\\\\\\\\'+post);
  }}
 }
}
console.log(JSON.stringify(out.map(v=>({v,e:re.test(v)}))));
