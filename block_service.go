package danfse

import (
	"github.com/signintech/gopdf"
)

// drawServiceBlock draws the service and returns how far (cm) its description
// grew past one line, which is how much every block below has to move down.
func drawServiceBlock(b blockContext) float64 {
	pdf, nfse := b.pdf, b.nfse

	serv := nfse.InfNFSe.DPS.InfDPS.Serv

	pdf.SetFillColor(242, 242, 242)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.30), cmToPt(12.74), cmToPt(4.90), cmToPt(0.64), "F")
	pdf.SetFillColor(0, 0, 0)

	// LINHA DIVISÓRIA ABAIXO DO INTERMEDIÁRIO (já sobrepõe fundos anteriores e o atual)
	pdf.Line(cmToPt(0.30), cmToPt(12.74), cmToPt(20.70), cmToPt(12.74))

	pdf.SetFont("LiberationSans-Bold", "", 7)
	pdf.SetY(cmToPt(12.81))
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "SERVIÇO PRESTADO")

	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(12.81))
	pdf.SetX(cmToPt(5.41))
	pdf.Cell(nil, "Código de Tributação Nacional / Municipal")

	pdf.SetX(cmToPt(10.51))
	pdf.Cell(nil, "Código da NBS")

	pdf.SetX(cmToPt(15.62))
	pdf.Cell(nil, "Local da Prestação / Sigla UF / País")

	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(13.11))

	tribNac := serv.CServ.CTribNac
	tribMun := serv.CServ.CTribMun
	tribCode := formatTribNac(tribNac)
	if tribMun != "" {
		tribCode += " / " + tribMun
	}
	if tribCode == "" {
		tribCode = "-"
	}
	pdf.SetX(cmToPt(5.41))
	fitCell(pdf, colX3, tribCode)

	nbs := serv.CServ.CNBS
	if nbs == "" {
		nbs = "-"
	}
	pdf.SetX(cmToPt(10.51))
	fitCell(pdf, colX4, nbs)

	// O local da prestação na NFS-e autorizada vem do nível infNFSe
	// (<xLocPrestacao>, preenchido pela SEFIN); o <serv><locPrest> da DPS
	// normalmente só traz <cLocPrestacao>.
	loc := nfse.InfNFSe.XLocPrestacao
	if loc == "" {
		loc = serv.LocPrest.XMun
	}
	if loc == "" {
		loc = ibgeCities[serv.LocPrest.CMun]
	}
	if loc == "" {
		loc = serv.LocPrest.CMun
	}
	if loc != "" {
		// Coluna "Local da Prestação / Sigla UF / País": a UF é derivada do código
		// IBGE do local de incidência do ISSQN (a NFS-e não traz a sigla direta).
		if uf := ufFromIBGE(nfse.InfNFSe.CLocIncid); uf != "" {
			loc += " / " + uf
		}
		if serv.LocPrest.CPaisPrestacao != "" {
			loc += " / " + serv.LocPrest.CPaisPrestacao
		}
	} else {
		loc = "-"
	}
	pdf.SetX(cmToPt(15.62))
	fitCell(pdf, colXEnd, loc)

	// Descrição do Código de Tributação (Y=13.39 no PDF original)
	pdf.SetFont("LiberationSans", "", 7)
	pdf.SetY(cmToPt(13.46)) // 13.39 + 0.07
	pdf.SetX(cmToPt(0.40))
	descTrib := serv.CServ.XTribMun
	if descTrib == "" {
		descTrib = serv.CServ.XTribNac
	}
	if descTrib == "" {
		// Na NFS-e autorizada, a descrição do código de tributação nacional é
		// preenchida pela SEFIN no nível infNFSe (<xTribNac>), não no <serv>.
		descTrib = nfse.InfNFSe.XTribNac
	}
	if descTrib == "" {
		descTrib = "-"
	}
	fitCell(pdf, colXEnd, descTrib)

	// Descrição do Serviço (Y=13.79 no PDF original)
	pdf.SetFont("LiberationSans-Bold", "", 6)
	pdf.SetY(cmToPt(13.86)) // 13.79 + 0.07
	pdf.SetX(cmToPt(0.40))
	pdf.Cell(nil, "Descrição do Serviço")

	pdf.SetFont("LiberationSans", "", 7)
	descServ := serv.CServ.XDescServ
	// Campo elástico (NT, item 2.1: mais de uma linha é permitido): cresce até
	// maxLinhasDescServ linhas — o orçamento de 1.297 chars da tabela 2.4.5 —
	// e o que passar disso sai com as reticências. Cada linha além da primeira
	// desloca em um passoLinha tudo entre o bloco ISSQN (Y=14,43) e o canhoto,
	// que é fixo (yCanhoto): o saldo volta às informações complementares.
	descW := cmToPt(colXEnd - colGutter - 0.40)
	linhasDesc := 1
	if linhas, err := pdf.SplitText(descServ, descW); err == nil && len(linhas) > 1 {
		linhasDesc = len(linhas)
		if linhasDesc > maxLinhasDescServ {
			linhasDesc = maxLinhasDescServ
			descServ = limitLines(pdf, descServ, descW, maxLinhasDescServ)
		}
	}
	desloc := float64(linhasDesc-1) * passoLinha

	pdf.SetY(cmToPt(14.16))
	pdf.SetX(cmToPt(0.40))
	if linhasDesc == 1 {
		fitCell(pdf, colXEnd, descServ)
	} else {
		pdf.MultiCell(&gopdf.Rect{W: descW, H: cmToPt(14.43+desloc) - cmToPt(14.16)}, descServ)
	}

	return desloc
}
