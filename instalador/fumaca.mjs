// Prova rápida do programa instalado: node instalador/fumaca.mjs CAMINHO_AIBA [CAMINHO_MACACO]
import {spawn,execFileSync} from 'node:child_process';import fs from 'node:fs';import os from 'node:os';import path from 'node:path';
const [aiba,macaco]=process.argv.slice(2),t=fs.mkdtempSync(path.join(os.tmpdir(),'aiba é ')),V=JSON.parse(fs.readFileSync('versao.json')).versao;let ruim=0;
const ok=(n,c,x='')=>{console.log((c?'ok    ':'FALHA ')+n,c?'':JSON.stringify(x));if(!c)ruim++};
const env={...process.env,AIBA_CASA:path.join(t,'casa'),AIBA_PASTA:path.join(t,'Aiba'),AIBA_SEM_JANELA:'1'},R=(...a)=>execFileSync(aiba,a,{encoding:'utf8',cwd:t,env});
fs.writeFileSync(path.join(t,'olá.aiba'),'ai P { learn [1, 2, 3] [2, 4, 6] }\nprint "Olá, coração" round(P(10))\n');
let s=R('versao');ok('versao',s.includes(V),s);s=R('olá.aiba');ok('programa',s.trim()==='Olá, coração 20',s);
if(process.env.COM_INTERNET){s=R('pacote','instalar','dados');fs.writeFileSync(path.join(t,'d.aiba'),'import dados\nprint dados.mediana [3, 1, 2]\n');s+=R('d.aiba');ok('pacote da internet',s.trim().endsWith('2'),s)}
if(macaco){const p=spawn(macaco,[],{env});let saida='';const url=await new Promise((k,n)=>{p.stdout.on('data',d=>{saida+=d;if(saida.includes('\n'))k(saida.trim())});p.on('exit',()=>n(Error('fechou')));setTimeout(()=>n(Error('sem resposta')),15000)}).catch(e=>e);ok('macaco abre',typeof url==='string',String(url));
 const u=new URL(url),k=u.searchParams.get('k'),ev=[],J=(f,o)=>fetch(u.origin+'/api/'+f,{method:'POST',headers:{'X-Aiba':k},body:JSON.stringify(o)}).then(r=>r.text());const c=new AbortController();fetch(u.origin+'/api/eventos?k='+k,{signal:c.signal}).then(async r=>{let b='';for await(const x of r.body.pipeThrough(new TextDecoderStream())){b+=x;let i;while((i=b.indexOf('\n\n'))>=0){const l=b.slice(0,i);b=b.slice(i+2);if(l.startsWith('data: '))ev.push(JSON.parse(l.slice(6)))}}}).catch(()=>{});
 const espera=async(tp,ms=15000)=>{for(let i=0;i<ms/50;i++){const j=ev.findIndex(e=>e.t===tp);if(j>=0){const r=ev.splice(0,j+1);return r.filter(e=>e.t==='saida'||e.t==='termo').map(e=>e.s).join('')}await new Promise(z=>setTimeout(z,50))}return'(nada)'};await new Promise(z=>setTimeout(z,500));
 ok('tela',(await(await fetch(u.origin+'/')).text()).includes('Macaco'));ok('sem chave não entra',(await fetch(u.origin+'/api/arquivos')).status===403);
 await fetch(u.origin+'/api/arquivo?n='+encodeURIComponent('pasta/ação.aiba'),{method:'PUT',headers:{'X-Aiba':k},body:'def dobro x { return x * 2 }'});const l=await(await fetch(u.origin+'/api/arquivos',{headers:{'X-Aiba':k}})).json();ok('arquivo em pasta',l.includes('pasta/ação.aiba'),l);
 await J('rodar',{codigo:'print "ação" 6 * 7',nome:'x.aiba'});s=await espera('fim');ok('rodar',s==='ação 42\n',s);
 await J('termo',{s:'echo olá'});s=await espera('termofim');ok('terminal com acento',s.trim()==='olá',s);await J('termo',{s:'aiba versao'});s=await espera('termofim');ok('aiba no terminal',s.includes(V),s);
 await J('termo',{s:'cd pasta'});await espera('termofim');await J('termo',{s:process.platform==='win32'?'dir /b':'ls'});s=await espera('termofim');ok('cd e lista',s.trim()==='ação.aiba',s);
 await J('termo',{s:process.platform==='win32'?'ping -n 60 127.0.0.1':'sleep 60'});await new Promise(z=>setTimeout(z,700));const a=Date.now();await J('termoparar',{});s=await espera('termofim',8000);ok('parar',Date.now()-a<6000&&s!=='(nada)',s);
 c.abort();const f=await new Promise(z=>{p.on('exit',()=>z(true));setTimeout(()=>z(false),25000)});ok('fecha sozinho',f);if(!f)p.kill()}
process.exit(ruim?1:0);
