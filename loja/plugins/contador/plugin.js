const conta = async () => {
  const t = await aiba.texto();
  aiba.barra(t ? t.split('\n').length + ' linhas, ' + (t.match(/\S+/g) || []).length + ' palavras' : '');
};
aiba.quando('mudou', conta);
aiba.quando('abriu', conta);
conta();
