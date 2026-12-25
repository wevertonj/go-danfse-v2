package danfse

import (
	"bytes"
	"fmt"
	"image/png"
	"strings"

	"github.com/skip2/go-qrcode"
)

const municipalityLabel = "Município: "

// drawHeaderBlock draws the grey strip at the top, as in items 2.4.3 and 2.4.5
// of NT 008/2026 v1.03.01: logo, titles, issuing municipality and environment.
func drawHeaderBlock(b blockContext, logo []byte) {
	pdf, nfse := b.pdf.begin("cabeçalho"), b.nfse

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(colX1), cmToPt(headerTop), cmToPt(fullWidth), cmToPt(headerHeight), "F")
	pdf.SetFillColor(0, 0, 0)

	// The logo keeps its proportion inside the box.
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

	pdf.SetFont("LiberationSans-Bold", "", 9)
	pdf.SetXY(cmToPt(colX2), cmToPt(headerTitleTop))
	pdf.CenteredCell(cmToPt(headerTitleWidth), cmToPt(headerTitleStep), "DANFSe v2.1")

	pdf.SetXY(cmToPt(colX2), cmToPt(headerTitleTop+headerTitleStep))
	pdf.CenteredCell(cmToPt(headerTitleWidth), cmToPt(headerTitleStep), "Documento Auxiliar da NFS-e")

	// The notice depends on the environment (tpAmb), not on the system that
	// generated the invoice (ambGer), which is 2 in production too.
	if nfse.InfNFSe.DPS.InfDPS.TpAmb == environmentTest {
		pdf.SetTextColor(255, 0, 0)
		pdf.SetXY(cmToPt(colX2), cmToPt(headerTitleTop+2*headerTitleStep))
		pdf.CenteredCell(cmToPt(headerTitleWidth), cmToPt(headerTitleStep), "NFS-e SEM VALIDADE JURÍDICA")
		pdf.SetTextColor(0, 0, 0)
	}

	drawIssuingMunicipality(b)

	// Label and value are a single text here, so the dash of an absent value goes
	// in before fitCell, which would only see the label.
	pdf.SetFont("LiberationSans", "", 6)
	pdf.SetXY(cmToPt(colX4), cmToPt(generatorTop))
	fitCell(pdf, colXEnd, "Ambiente Gerador: "+ouTraco(formatAmbGer(nfse.InfNFSe.AmbGer)))

	pdf.SetXY(cmToPt(colX4), cmToPt(environmentTypeTop))
	fitCell(pdf, colXEnd, "Tipo de Ambiente: "+ouTraco(formatTpAmb(nfse.InfNFSe.DPS.InfDPS.TpAmb)))
}

// drawIssuingMunicipality draws "Município: CCCC / CC" in one or two lines. The
// invoices of the national codes that start with 99 do not show it, so what is
// wrong with the UF of the issuer does not refuse them.
func drawIssuingMunicipality(b blockContext) {
	pdf, inf := b.pdf, b.nfse.InfNFSe
	if strings.HasPrefix(inf.DPS.InfDPS.Serv.CServ.CTribNac, "99") {
		return
	}
	address := inf.Emit.EnderNac
	uf := address.UF
	if uf == "" {
		uf = ufFromIBGE(address.CMun)
	}
	if uf == "" {
		pdf.fail(fmt.Errorf("pdf: infNFSe/emit/enderNac/UF: UF do emitente ausente ou vazia, e o cMun %s não corresponde a nenhuma UF; informe a UF ou um cMun com os 7 dígitos do IBGE",
			quoteReceived(address.CMun)))
		return
	}
	pdf.SetFont("LiberationSans", "", 8)
	for i, line := range municipalityLines(pdf, ouTraco(inf.XLocEmi), uf, cmToPt(colXEnd-colGutter-colX4)) {
		pdf.SetXY(cmToPt(colX4), cmToPt(headerTop+float64(i)*municipalityStep))
		pdf.Cell(line)
	}
}

// municipalityLines breaks the municipality between words, in two lines of maxW
// points at most. The UF stays beside the end of the name, even of a name cut
// for not fitting the second line.
func municipalityLines(pdf *pageWriter, name, uf string, maxW float64) []string {
	text, end := municipalityLabel+name, " / "+uf
	if _, whole := walkLines(pdf, text+end, maxW, 1); whole {
		return []string{text + end}
	}
	line, _ := walkLines(pdf, text, maxW, 1)
	fitting := text[:min(line.end()+1, len(text))]
	space := max(strings.LastIndexByte(fitting, ' '), len(municipalityLabel)-1)
	second := text[space+1:]
	if short := truncText(pdf, second, maxW-pdf.MeasureTextWidth(end)); short != "" {
		second = short
	}
	return []string{text[:space], truncText(pdf, second+end, maxW)}
}

// drawAccessKeyBlock draws the access key and the QR code that verifies it.
func drawAccessKeyBlock(b blockContext, chaveAcesso string) {
	pdf := b.pdf.begin("CHAVE DE ACESSO DA NFS-e")
	b.block = blockIdentification
	b.divider(rowAccessKey)
	b.fields(rowAccessKey, field{1, 3, "CHAVE DE ACESSO DA NFS-e", chaveAcesso})

	// Without the QR code nobody can verify the invoice: any failure refuses the
	// document instead of leaving it incomplete.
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
