package danfse

import (
	"encoding/xml"
	"fmt"
	"strings"
)

// Situação da NFS-e: marca d'água do item 2.5 da NT 008/2026 v1.02 e os três
// campos do bloco EMITENTE / SITUAÇÃO / FINALIDADE (tabela 2.4.5).
//
// A NT manda carimbar "CANCELADA" (item 2.5.1) ou "SUBSTITUÍDA" (item 2.5.2) no
// DANFSe, mas o XML da NFS-e não carrega essa informação:
//
//   - o cStat de infNFSe é o código de situação da EMISSÃO (100 gerada, 102
//     decisão judicial/administrativa, 103 avulsa, 107 MEI) e não muda depois
//     que a nota é gerada — nenhum de seus valores significa cancelada;
//   - o chSubstda de infDPS/subst fica na NFS-e SUBSTITUTA, apontando para a
//     substituída. Usá-lo como gatilho carimbaria a nota errada; seu destino é o
//     campo de informações complementares (nota 7 do item 2.4.5).
//
// Cancelamento e substituição são documentos de EVENTO à parte (esquemas
// evento_v1.01.xsd e pedRegEvento_v1.01.xsd do padrão nacional), por isso o
// Render recebe os eventos vinculados à nota como parâmetro variádico.

// eventoDoc aceita as duas raízes que o padrão nacional declara para o evento:
// <evento> (documento registrado) e <pedRegEvento> (pedido de registro). As tags
// não fixam namespace de propósito — o encoding/xml casa pelo nome local em
// qualquer namespace, e aqui silêncio é pior que erro: um evento não reconhecido
// imprimiria a nota cancelada como se valesse.
type eventoDoc struct {
	XMLName   xml.Name
	InfEvento struct {
		PedRegEvento struct {
			InfPedReg infPedRegNode `xml:"infPedReg"`
		} `xml:"pedRegEvento"`
	} `xml:"infEvento"`
	InfPedReg infPedRegNode `xml:"infPedReg"`
}

// infPedRegNode traz a chave da NFS-e atingida e a parte específica do evento —
// um choice de 16 elementos, dos quais só os quatro que geram marca d'água são
// declarados. Os demais (solicitação de análise fiscal, cancelamento
// indeferido, manifestações, bloqueio e desbloqueio) são lidos e ignorados.
type infPedRegNode struct {
	ChNFSe  string           `xml:"chNFSe"`
	E101101 *parteEspecifica `xml:"e101101"` // Cancelamento de NFS-e
	E105102 *parteEspecifica `xml:"e105102"` // Cancelamento de NFS-e por Substituição
	E105104 *parteEspecifica `xml:"e105104"` // Cancelamento de NFS-e Deferido por Análise Fiscal
	E305101 *parteEspecifica `xml:"e305101"` // Cancelamento de NFS-e por Ofício
}

// parteEspecifica só precisa existir: o motivo do cancelamento e a chave da
// substituta não entram no DANFSe.
type parteEspecifica struct{}

// situacao é o que os eventos vinculados dizem sobre a NFS-e.
type situacao int

const (
	situacaoNormal situacao = iota
	situacaoCancelada
	situacaoSubstituida
)

// marcaDagua devolve o texto do carimbo do item 2.5 — vazio quando não há o que
// carimbar.
func (s situacao) marcaDagua() string {
	switch s {
	case situacaoCancelada:
		return "CANCELADA"
	case situacaoSubstituida:
		return "SUBSTITUÍDA"
	default:
		return ""
	}
}

// situacaoDosEventos resolve a situação da NFS-e de chave chave a partir dos
// documentos de evento recebidos. Evento ilegível, sem chave ou de outra nota é
// erro, e não descarte silencioso: um DANFSe impresso sem o carimbo de cancelada
// circula como se a nota ainda valesse.
func situacaoDosEventos(chave string, eventos [][]byte) (situacao, error) {
	s := situacaoNormal
	for i, raw := range eventos {
		var doc eventoDoc
		if err := xml.Unmarshal(raw, &doc); err != nil {
			return situacaoNormal, fmt.Errorf("evento %d: falha ao ler xml: %w", i+1, err)
		}

		inf := doc.InfEvento.PedRegEvento.InfPedReg
		if inf.ChNFSe == "" {
			inf = doc.InfPedReg
		}
		ch := strings.TrimPrefix(strings.TrimSpace(inf.ChNFSe), "NFS")
		if ch == "" {
			return situacaoNormal, fmt.Errorf("evento %d: sem chave de acesso (chNFSe)", i+1)
		}
		if ch != chave {
			return situacaoNormal, fmt.Errorf("evento %d: chave %q não é a da NFS-e %q", i+1, ch, chave)
		}

		switch {
		case inf.E105102 != nil:
			// O cancelamento por substituição é ele próprio um cancelamento;
			// entre os dois carimbos prevalece o que descreve o destino da nota.
			s = situacaoSubstituida
		case inf.E101101 != nil || inf.E105104 != nil || inf.E305101 != nil:
			if s != situacaoSubstituida {
				s = situacaoCancelada
			}
		}
	}
	return s, nil
}

// formatTpEmit descreve o emitente da DPS (NFSe/infNFSe/DPS/infDPS/tpEmit).
//
// A tabela 2.4.5 da NT manda usar a descrição da opção do leiaute, e os exemplos
// dela não trazem o código junto ("Ex.: Prestador."). Daí a diferença para
// formatOpSimpNac e vizinhos, que prefixam o código. Código fora do leiaute sai
// cru — melhor um número rastreável que uma descrição inventada.
func formatTpEmit(code string) string {
	switch code {
	case "1":
		return "Prestador"
	case "2":
		return "Tomador"
	case "3":
		return "Intermediário"
	default:
		return code
	}
}

// formatCStat descreve a situação da NFS-e (NFSe/infNFSe/cStat) com as opções do
// ANEXO_I-SEFIN_ADN-DPS_NFSe v1.01. O leiaute v1.00.02 ainda listava
// "101 - NFS-e de Substituição Gerada"; a versão vigente removeu o código, então
// ele não é descrito aqui.
func formatCStat(code string) string {
	switch code {
	case "100":
		return "NFS-e Gerada"
	case "102":
		return "NFS-e de Decisão Judicial ou Administrativa"
	case "103":
		return "NFS-e Avulsa"
	case "107":
		return "NFS-e MEI"
	default:
		return code
	}
}

// formatFinNFSe descreve a finalidade da emissão
// (NFSe/infNFSe/DPS/infDPS/IBSCBS/finNFSe). O leiaute vigente prevê uma opção só.
func formatFinNFSe(code string) string {
	switch code {
	case "0":
		return "NFS-e regular"
	default:
		return code
	}
}
