// Guarda o Macaco no aparelho, para abrir sem internet.
const V='aiba-3',v='?v=3',ARQ=['./','ide.css'+v,'editor/codemirror.css'+v,...['editor/codemirror','nucleo','linguagem','exemplos','guia','editor','rodar','github','loja','criaria','paineis','comandos','motor'].map(x=>x+'.js'+v),'wasm_exec.js','aiba.wasm.gz'+v,'plugin.html','marca.svg','icone.png','app.webmanifest'];
self.addEventListener('install',e=>e.waitUntil(caches.open(V).then(c=>c.addAll(ARQ.map(u=>new Request(u,{cache:'reload'})))).then(()=>skipWaiting())));
self.addEventListener('activate',e=>e.waitUntil(caches.keys().then(k=>Promise.all(k.filter(x=>x.startsWith('aiba-')&&x!==V).map(x=>caches.delete(x)))).then(()=>clients.claim())));
self.addEventListener('fetch',e=>{const u=new URL(e.request.url);if(e.request.method!=='GET'||u.origin!==location.origin||!u.pathname.startsWith(new URL('./',location).pathname))return;
 if(e.request.mode==='navigate'&&!u.pathname.endsWith('plugin.html'))e.respondWith(fetch(e.request).then(r=>{if(r.ok){const c=r.clone();caches.open(V).then(x=>x.put('./',c))}return r}).catch(()=>caches.match('./')));
 else e.respondWith(caches.match(e.request,{ignoreSearch:u.pathname.endsWith('plugin.html')}).then(r=>r||fetch(e.request)))});
