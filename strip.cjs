const fs=require('fs');
for (const p of process.argv.slice(2)) {
  let s=fs.readFileSync(p,'utf8');const crlf=s.includes('\r\n');s=s.replace(/\r\n/g,'\n');
  const L=s.split('\n');const i=L.findIndex(l=>/^function Options\(/.test(l));
  if(i<0){console.log('skip',p);continue}
  let a=i; while(a>0 && /^\s*(\/\/|\/\*\*|\*)/.test(L[a-1])) a--;
  let b=i; while(L[b]!=='}') b++;
  L.splice(a,b-a+1+(L[b+1]===''?1:0));
  s=L.join('\n');
  s=s.replace(/^const SAVED = .*\n/m,'').replace(/^const defaults = .*\n/m,'');
  s=s.replace(/(export const \w+: GameUI = \{[^}]*?), Options( [^}]*)?\}/, (m,a,b)=>a+(b||' ')+'}');
  fs.writeFileSync(p,crlf?s.replace(/\n/g,'\r\n'):s);
  console.log('ok',p, (s.match(/export const \w+: GameUI = .*/)||[''])[0]);
}
