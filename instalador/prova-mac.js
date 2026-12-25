const z=ms=>new Promise(r=>setTimeout(r,ms)),r={origem:location.origin.replace(/\d+$/,''),titulo:document.title};
const cm=document.querySelector('.CodeMirror')?.CodeMirror;r.editor=!!cm;
if(cm){cm.setValue('ai P { learn [1, 2, 3] [2, 4, 6] }\nprint "ação" round(P(10))\n');document.getElementById('bRodar').click();await z(6000)}
r.saida=document.getElementById('painel').innerText.slice(0,300);r.erro=window.ERRO||'';return JSON.stringify(r);
