package motor

// Versao da linguagem Aiba.
const Versao = "2.1.1"

// RodarSolto roda uma linha da conversa: se for só um valor, mostra o resultado.
func (x *Motor) RodarSolto(codigo string) error {
	p, err := analisar(codigo)
	if err == nil && len(p) == 1 {
		if e, ok := p[0].c.(cExpr); ok {
			switch e.e.(type) {
			case eChama, eValor:
				if v, ok := e.e.(eValor); ok && v.v == nil {
					break
				}
				return x.Rodar("__r = "+codigo+"\nif __r != None {\nprint __r\n}", "")
			case eNome:
				return x.Rodar("print "+codigo, "")
			case eBin, eComp, eAttr, eIndice, eFatia, eLista, eTupla, eDict, eTextoF, eUn, eSe, eE, eOu:
				return x.Rodar("print "+codigo, "")
			}
		}
	}
	return x.Rodar(codigo, "")
}
