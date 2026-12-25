// Roda o motor da Aiba fora da tela, para a IDE nunca travar.
importScripts('wasm_exec.js');
let fila=[];
self.aibaEvento=j=>postMessage({ev:JSON.parse(j)});
self.aibaGrava=(nome,dados)=>postMessage({grava:nome,dados});
self.aibaPronta=()=>{const f=fila;fila=null;postMessage({pronta:aiba.versao});f.forEach(trata)};
function trata(m){
  if(fila){fila.push(m);return}
  if(m.f==='rodar'){aiba.limpar();for(const [n,d] of m.arquivos)aiba.arquivo(n,d);aiba.rodar(m.codigo,m.nome,m.depurar,JSON.stringify(m.paradas))}
  else if(m.f==='entrada')aiba.entrada(m.s);
  else if(m.f==='passo')aiba.passo(m.s);
  else if(m.f==='conversa'){for(const [n,d] of m.arquivos)aiba.arquivo(n,d);aiba.conversa(m.s)}
  else if(m.f==='formatar')postMessage({conferir:m.n,r:aiba.formatar(m.codigo)});
  else if(m.f==='conferir')postMessage({conferir:m.n,r:JSON.parse(aiba.conferir(m.codigo))});
}
onmessage=async({data:m})=>{
  if(!m.modulo){trata(m);return}
  const go=new Go();const i=await WebAssembly.instantiate(m.modulo,go.importObject);go.run(i).catch(e=>postMessage({caiu:String(e)}));
};
self.addEventListener('error',e=>postMessage({caiu:e.message}));
self.addEventListener('unhandledrejection',e=>postMessage({caiu:String(e.reason)}));
