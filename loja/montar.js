// Monta o catálogo (indice.json) a partir das pastas de pacotes e plugins, e das indicações de fora em outros.json
const fs=require('fs'),path=require('path'),R='vitorneto43/aiba-lang/loja/';process.chdir(__dirname);
const le=(d,f)=>fs.readdirSync(d).filter(n=>fs.existsSync(path.join(d,n,f))).sort().map(n=>{const j=JSON.parse(fs.readFileSync(path.join(d,n,f)));if((j.nome||j.id)!==n)throw Error('nome diferente da pasta: '+n);return{nome:n,titulo:j.titulo,versao:j.versao,descricao:j.descricao,autor:j.autor,usa:j.usa||[],python:j.python,origem:R+d+'/'+n}});
const o=fs.existsSync('outros.json')?JSON.parse(fs.readFileSync('outros.json')):{pacotes:[],plugins:[]};
fs.writeFileSync('indice.json',JSON.stringify({pacotes:[...le('pacotes','aiba.json'),...o.pacotes],plugins:[...le('plugins','plugin.json'),...o.plugins]},null,1)+'\n');
