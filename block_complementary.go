package danfse

import (
	"strings"

	"github.com/signintech/gopdf"
)

// drawComplementaryBlock draws the complementary information.
func drawComplementaryBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(b.dy(22.34))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "INFORMAÇÕES COMPLEMENTARES")

	// Conteúdo Y=22.68 no grid base; o bloco desce com a descrição do serviço e
	// fica com todo o espaço restante até o canhoto, que não desloca.
	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(b.dy(yInfoCompl))
	xOutInf := nfse.InfNFSe.DPS.InfDPS.Serv.InfoCompl.XOutInf
	pdf.SetX(cmToPt(0.40))
	if xOutInf == "" {
		// Bloco vazio é campo sem informação como qualquer outro (nota 12).
		fitCell(pdf, colXEnd, xOutInf)
	} else {
		// O MultiCell descarta em silêncio o que não couber na altura do Rect;
		// o corte prévio marca a supressão com reticências (NT 008/2026, item 2.1).
		altura := cmToPt(yCanhoto-0.05) - b.dy(yInfoCompl)
		pdf.MultiCell(&gopdf.Rect{W: cmToPt(20.00), H: altura},
			limitLines(pdf, xOutInf, cmToPt(20.00), linhasInfoCompl(b.desloc)))
	}
}

// drawReceiptBlock draws the acknowledgement strip (canhoto) at the page foot.
func drawReceiptBlock(b blockContext) {
	pdf, nfse := b.pdf, b.nfse

	// O canhoto não usa dy(): fica fixo em yCanhoto (28,10) — o DANFSe é de
	// página única e o pool de linhas dos campos elásticos termina aqui.
	pdf.Line(cmToPt(0.30), cmToPt(28.10), cmToPt(20.70), cmToPt(28.10))  // Linha superior
	pdf.Line(cmToPt(0.30), cmToPt(28.77), cmToPt(20.70), cmToPt(28.77))  // Linha inferior
	pdf.Line(cmToPt(0.30), cmToPt(28.10), cmToPt(0.30), cmToPt(28.77))   // Borda esq
	pdf.Line(cmToPt(20.70), cmToPt(28.10), cmToPt(20.70), cmToPt(28.77)) // Borda dir

	// Divisórias verticais
	pdf.Line(cmToPt(5.41), cmToPt(28.10), cmToPt(5.41), cmToPt(28.77))
	pdf.Line(cmToPt(10.51), cmToPt(28.10), cmToPt(10.51), cmToPt(28.77))

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(28.17))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "DATA CIENTIFICAÇÃO:")

	pdf.SetX(cmToPt(5.51))
	pdf.Cell(nil, "IDENTIFICAÇÃO E ASSINATURA")

	pdf.SetX(cmToPt(10.61))
	pdf.Cell(nil, "Nº NFS-e / CHAVE NFS-e")

	pdf.SetFont("LiberationSans", "", 6)
	pdf.SetY(cmToPt(28.47))
	nNFSe := nfse.InfNFSe.NNFSe
	chave := strings.TrimPrefix(nfse.InfNFSe.ID, "NFS")
	if nNFSe == "" {
		nNFSe = "-"
	}
	if chave == "" {
		chave = "-"
	}

	pdf.SetX(cmToPt(10.61))
	fitCell(pdf, colXEnd, nNFSe+" / "+chave)
}
