package danfse

import (
	"bytes"
	"fmt"
	"image/png"

	"github.com/skip2/go-qrcode"
)

// drawHeaderBlock draws the grey strip at the top: logo, titles, issuing
// municipality and environment.
func drawHeaderBlock(b blockContext, logo []byte) {
	pdf, nfse := b.pdf.begin("cabeçalho"), b.nfse

	// Header Cinza (5%)
	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(0.30), cmToPt(20.40), cmToPt(1.17), "F")
	pdf.SetFillColor(0, 0, 0)

	// Logo (aspect ratio fix)
	var logoW, logoH float64 = cmToPt(4.00), cmToPt(1.16)
	if img, decErr := png.DecodeConfig(bytes.NewReader(logo)); decErr == nil {
		ratio := float64(img.Height) / float64(img.Width)
		logoH = logoW * ratio
	}
	logoY := cmToPt(0.30)
	if logoH < cmToPt(1.16) {
		logoY += (cmToPt(1.16) - logoH) / 2
	}
	pdf.Image(logo, cmToPt(0.49), logoY, logoW, logoH)

	// Textos Centrais
	pdf.SetFont("LiberationSans-Bold", "", 9)
	pdf.SetX(cmToPt(5.41))
	pdf.SetY(cmToPt(0.35))
	pdf.CenteredCell(cmToPt(10.19), cmToPt(0.35), "DANFSe v2.0")

	pdf.SetY(cmToPt(0.65))
	pdf.SetX(cmToPt(5.41))
	pdf.CenteredCell(cmToPt(10.19), cmToPt(0.35), "Documento Auxiliar da NFS-e")

	// Homologação: o aviso "SEM VALIDADE JURÍDICA" depende do TIPO DE AMBIENTE
	// (tpAmb: 1=produção, 2=homologação), NÃO do AmbGer (1=Prefeitura, 2=SEFIN
	// Nacional, que é 2 também em produção).
	if nfse.InfNFSe.DPS.InfDPS.TpAmb == environmentTest {
		pdf.SetTextColor(255, 0, 0)
		pdf.SetY(cmToPt(0.95))
		pdf.SetX(cmToPt(5.41))
		pdf.CenteredCell(cmToPt(10.19), cmToPt(0.35), "NFS-e SEM VALIDADE JURÍDICA")
		pdf.SetTextColor(0, 0, 0)
	}

	// Textos Direita
	pdf.SetFont("LiberationSans", "", 8)
	pdf.SetY(cmToPt(0.45))
	pdf.SetX(cmToPt(15.62))
	uf := nfse.InfNFSe.Emit.EnderNac.UF
	if uf == "" {
		uf = ufFromIBGE(nfse.InfNFSe.Emit.EnderNac.CMun)
	}
	if uf == "" {
		pdf.fail(fmt.Errorf("pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun %s não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE",
			quoteReceived(nfse.InfNFSe.Emit.EnderNac.CMun)))
		return
	}
	// Separador " / " conforme NT 008/2026 v1.02, tabela 2.4.5 ("Município: CCCC / CC").
	// As três células do cabeçalho juntam rótulo e valor no mesmo texto, então o
	// traço da nota 12 é aplicado ao valor antes de compor — passar a célula
	// inteira ao fitCell apagaria o rótulo.
	fitCell(pdf, colXEnd, fmt.Sprintf("Município: %s / %s", ouTraco(nfse.InfNFSe.XLocEmi), uf))

	pdf.SetFont("LiberationSans", "", 6)
	pdf.SetY(cmToPt(0.85))
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, "Ambiente Gerador: "+ouTraco(nfse.InfNFSe.AmbGer))

	pdf.SetY(cmToPt(1.15))
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, "Tipo de Ambiente: "+ouTraco(nfse.InfNFSe.DPS.InfDPS.TpAmb))

	// LINHA SEPARADORA DO HEADER
	pdf.Line(cmToPt(0.30), cmToPt(1.47), cmToPt(20.70), cmToPt(1.47))
}

// drawAccessKeyBlock draws the access key and the QR code that verifies it.
func drawAccessKeyBlock(b blockContext, chaveAcesso string) {
	pdf := b.pdf.begin("CHAVE DE ACESSO DA NFS-E")

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(1.55))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell("CHAVE DE ACESSO DA NFS-E")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(1.90))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colXQR, chaveAcesso)

	// QR Code (Sem borda)
	// Sem o QR não há como verificar a autenticidade da NFS-e: qualquer falha da
	// cadeia aborta a geração em vez de emitir um DANFSe incompleto.
	q, err := qrcode.New(verificationURL(chaveAcesso), qrcode.Medium)
	if err != nil {
		pdf.fail(fmt.Errorf("pdf: qrcode: %w", err))
		return
	}
	q.DisableBorder = true
	qrBytes, err := q.PNG(256)
	if err != nil {
		pdf.fail(fmt.Errorf("pdf: qrcode: %w", err))
		return
	}
	// Y ajustado para 1.50 (encosta levemente mais no topo para dar respiro embaixo)
	pdf.Image(qrBytes, cmToPt(17.48), cmToPt(1.60), cmToPt(1.90), cmToPt(1.90))

	// A autenticidade...
	pdf.SetFont("LiberationSans", "", 6)
	// Textos descem mais 0.10cm para afastar do QR Code (ficam em 3.65, 3.85 e 4.05)
	pdf.SetY(cmToPt(3.65))
	pdf.SetX(cmToPt(15.62))
	pdf.Cell("A autenticidade desta NFS-e pode ser verificada")

	pdf.SetY(cmToPt(3.85))
	pdf.SetX(cmToPt(15.62))
	pdf.Cell("pela leitura deste código QR ou pela consulta da")

	pdf.SetY(cmToPt(4.05)) // Base fica em ~4.26, mantendo margem da linha 4.34
	pdf.SetX(cmToPt(15.62))
	pdf.Cell("chave de acesso no portal nacional da NFS-e")
}
