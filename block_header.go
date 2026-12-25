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
	pdf.RectFromUpperLeftWithStyle(cmToPt(colX1), cmToPt(headerTop), cmToPt(headerWidth), cmToPt(headerHeight), "F")
	pdf.SetFillColor(0, 0, 0)

	// Logo (aspect ratio fix)
	logoW, logoH := cmToPt(logoWidth), cmToPt(logoHeight)
	if img, decErr := png.DecodeConfig(bytes.NewReader(logo)); decErr == nil {
		ratio := float64(img.Height) / float64(img.Width)
		logoH = logoW * ratio
	}
	logoY := cmToPt(logoTop)
	if logoH < cmToPt(logoHeight) {
		logoY += (cmToPt(logoHeight) - logoH) / 2
	}
	pdf.Image(logo, cmToPt(logoX), logoY, logoW, logoH)

	// Textos Centrais
	pdf.SetFont("LiberationSans-Bold", "", 9)
	pdf.SetXY(cmToPt(colX2), cmToPt(headerTitleTop))
	pdf.CenteredCell(cmToPt(headerTitleWidth), cmToPt(headerTitleStep), "DANFSe v2.0")

	pdf.SetXY(cmToPt(colX2), cmToPt(headerTitleTop+headerTitleStep))
	pdf.CenteredCell(cmToPt(headerTitleWidth), cmToPt(headerTitleStep), "Documento Auxiliar da NFS-e")

	// Homologação: o aviso "SEM VALIDADE JURÍDICA" depende do TIPO DE AMBIENTE
	// (tpAmb: 1=produção, 2=homologação), NÃO do AmbGer (1=Prefeitura, 2=SEFIN
	// Nacional, que é 2 também em produção).
	if nfse.InfNFSe.DPS.InfDPS.TpAmb == environmentTest {
		pdf.SetTextColor(255, 0, 0)
		pdf.SetXY(cmToPt(colX2), cmToPt(headerTitleTop+2*headerTitleStep))
		pdf.CenteredCell(cmToPt(headerTitleWidth), cmToPt(headerTitleStep), "NFS-e SEM VALIDADE JURÍDICA")
		pdf.SetTextColor(0, 0, 0)
	}

	// Textos Direita
	pdf.SetFont("LiberationSans", "", 8)
	pdf.SetXY(cmToPt(colX4), cmToPt(headerTop))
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
	pdf.SetXY(cmToPt(colX4), cmToPt(generatorTop))
	fitCell(pdf, colXEnd, "Ambiente Gerador: "+ouTraco(nfse.InfNFSe.AmbGer))

	pdf.SetXY(cmToPt(colX4), cmToPt(environmentTypeTop))
	fitCell(pdf, colXEnd, "Tipo de Ambiente: "+ouTraco(nfse.InfNFSe.DPS.InfDPS.TpAmb))
}

// drawAccessKeyBlock draws the access key and the QR code that verifies it.
func drawAccessKeyBlock(b blockContext, chaveAcesso string) {
	pdf := b.pdf.begin("CHAVE DE ACESSO DA NFS-E")
	b.block = blockIdentification
	b.divider(rowAccessKey)
	b.fields(rowAccessKey, field{1, 3, "CHAVE DE ACESSO DA NFS-E", chaveAcesso})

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
	pdf.Image(qrBytes, cmToPt(qrX), cmToPt(qrTop), cmToPt(qrSide), cmToPt(qrSide))

	pdf.SetFont("LiberationSans", "", 6)
	for i, line := range []string{
		"A autenticidade desta NFS-e pode ser verificada",
		"pela leitura deste código QR ou pela consulta da",
		"chave de acesso no portal nacional da NFS-e",
	} {
		pdf.SetXY(cmToPt(authenticityX), cmToPt(authenticityTop+float64(i)*authenticityStep))
		pdf.Cell(line)
	}
}
