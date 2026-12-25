package danfse

import (
	"bytes"
	"fmt"
	"image/png"

	"github.com/signintech/gopdf"
	"github.com/skip2/go-qrcode"
)

// drawHeaderBlock draws the grey strip at the top: logo, titles, issuing
// municipality and environment.
func drawHeaderBlock(b blockContext, logo []byte) error {
	pdf, nfse := b.pdf, b.nfse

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
	logoHolder, err := gopdf.ImageHolderByBytes(logo)
	if err != nil {
		return err
	}
	err = pdf.ImageByHolder(logoHolder, cmToPt(0.49), logoY, &gopdf.Rect{W: logoW, H: logoH})
	if err != nil {
		return err
	}

	// Textos Centrais
	pdf.SetFont("LiberationSans-Bold", "", 9)
	pdf.SetX(cmToPt(5.41))
	pdf.SetY(cmToPt(0.35))
	pdf.CellWithOption(&gopdf.Rect{W: cmToPt(10.19), H: cmToPt(0.35)}, "DANFSe v2.0", gopdf.CellOption{Align: gopdf.Center | gopdf.Top})

	pdf.SetY(cmToPt(0.65))
	pdf.SetX(cmToPt(5.41))
	pdf.CellWithOption(&gopdf.Rect{W: cmToPt(10.19), H: cmToPt(0.35)}, "Documento Auxiliar da NFS-e", gopdf.CellOption{Align: gopdf.Center | gopdf.Top})

	// Homologação: o aviso "SEM VALIDADE JURÍDICA" depende do TIPO DE AMBIENTE
	// (tpAmb: 1=produção, 2=homologação), NÃO do AmbGer (1=Prefeitura, 2=SEFIN
	// Nacional, que é 2 também em produção).
	if nfse.InfNFSe.DPS.InfDPS.TpAmb == "2" {
		pdf.SetTextColor(255, 0, 0)
		pdf.SetY(cmToPt(0.95))
		pdf.SetX(cmToPt(5.41))
		pdf.CellWithOption(&gopdf.Rect{W: cmToPt(10.19), H: cmToPt(0.35)}, "NFS-e SEM VALIDADE JURÍDICA", gopdf.CellOption{Align: gopdf.Center | gopdf.Top})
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
		return fmt.Errorf("pdf: UF do emitente ausente e não derivável do cMun %q", nfse.InfNFSe.Emit.EnderNac.CMun)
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
	return nil
}

// drawAccessKeyBlock draws the access key and the QR code that verifies it.
func drawAccessKeyBlock(b blockContext, chaveAcesso string) error {
	pdf := b.pdf

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(1.55))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "CHAVE DE ACESSO DA NFS-E")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(1.90))
	pdf.SetX(cmToPt(0.40))
	fitCell(pdf, colXQR, chaveAcesso)

	// QR Code (Sem borda)
	qrUrl := "https://www.nfse.gov.br/ConsultaPublica/?tpc=1&chave=" + chaveAcesso
	// Sem o QR não há como verificar a autenticidade da NFS-e: qualquer falha da
	// cadeia aborta a geração em vez de emitir um DANFSe incompleto.
	q, err := qrcode.New(qrUrl, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("pdf: qrcode: %w", err)
	}
	q.DisableBorder = true
	qrBytes, err := q.PNG(256)
	if err != nil {
		return fmt.Errorf("pdf: qrcode: %w", err)
	}
	imgH, err := gopdf.ImageHolderByBytes(qrBytes)
	if err != nil {
		return fmt.Errorf("pdf: qrcode: %w", err)
	}
	// Y ajustado para 1.50 (encosta levemente mais no topo para dar respiro embaixo)
	err = pdf.ImageByHolder(imgH, cmToPt(17.48), cmToPt(1.60), &gopdf.Rect{W: cmToPt(1.90), H: cmToPt(1.90)})
	if err != nil {
		return fmt.Errorf("pdf: qrcode: %w", err)
	}

	// A autenticidade...
	pdf.SetFont("LiberationSans", "", 6)
	// Textos descem mais 0.10cm para afastar do QR Code (ficam em 3.65, 3.85 e 4.05)
	pdf.SetY(cmToPt(3.65))
	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "A autenticidade desta NFS-e pode ser verificada")

	pdf.SetY(cmToPt(3.85))
	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "pela leitura deste código QR ou pela consulta da")

	pdf.SetY(cmToPt(4.05)) // Base fica em ~4.26, mantendo margem da linha 4.34
	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "chave de acesso no portal nacional da NFS-e")
	return nil
}
