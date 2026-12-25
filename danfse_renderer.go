package danfse

import (
	_ "embed"
	"fmt"
)

//go:embed fonts/LiberationSans-Regular.ttf
var embeddedFontReg []byte

//go:embed fonts/LiberationSans-Bold.ttf
var embeddedFontBold []byte

//go:embed assets/logo-nfse.png
var embeddedLogo []byte

type DanfseRenderer interface {
	// Render monta o DANFSe da NFS-e descrita em xmlData. Os eventos vinculados à
	// nota entram como documentos XML à parte porque é neles — e não no XML da
	// NFS-e — que vivem o cancelamento e a substituição que a NT 008/2026 v1.02
	// (item 2.5) manda carimbar em marca d'água. Ver situacao.go.
	Render(xmlData []byte, eventos ...[]byte) ([]byte, error)
}

type renderer struct {
	fontRegData  []byte
	fontBoldData []byte
	logoData     []byte
}

func NewDanfseRenderer() DanfseRenderer {
	return &renderer{
		fontRegData:  embeddedFontReg,
		fontBoldData: embeddedFontBold,
		logoData:     embeddedLogo,
	}
}

func cmToPt(cm float64) float64 {
	return cm * 28.34645669
}

// blockContext is what a block needs to draw itself. Each Render builds its own
// and hands it over by value, so simultaneous renderings share nothing.
type blockContext struct {
	pdf  *pageWriter
	nfse *NFSe
	// desloc is the growth (cm) of the service description, which pushes down
	// the blocks below it.
	desloc float64
}

// dy desloca uma coordenada Y do grid base pelo crescimento da descrição.
func (b blockContext) dy(cm float64) float64 {
	return cmToPt(cm + b.desloc)
}

func (r *renderer) Render(xmlData []byte, eventos ...[]byte) ([]byte, error) {
	nfse, err := ParseXML(xmlData)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}

	chaveAcesso, err := parseAccessKey(nfse.InfNFSe.ID)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	if err := normalizeInvoice(nfse); err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	sit, err := situacaoDosEventos(chaveAcesso, eventos)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}

	pdf := newPageWriter()
	pdf.AddTTFFont("LiberationSans", r.fontRegData)
	pdf.AddTTFFont("LiberationSans-Bold", r.fontBoldData)

	// Marca d'água da nota cancelada/substituída antes de todo o resto: o
	// conteúdo do DANFSe é impresso por cima dela (NT, item 2.5).
	drawMarcaDagua(pdf, sit.marcaDagua())

	// Borda da Página (1 pt)
	pdf.begin("borda da página")
	pdf.SetLineWidth(1.0)
	pdf.RectFromUpperLeftWithStyle(cmToPt(0.15), cmToPt(0.15), cmToPt(20.70), cmToPt(29.40), "D")

	// Linhas internas (0.5 pt)
	pdf.SetLineWidth(0.5)

	b := blockContext{pdf: pdf, nfse: nfse}
	drawHeaderBlock(b, r.logoData)
	drawAccessKeyBlock(b, chaveAcesso)
	drawIdentificationBlock(b)
	drawProviderBlock(b)
	drawTakerBlock(b)
	drawRecipientBlock(b)
	drawIntermediaryBlock(b)
	b.desloc = drawServiceBlock(b)
	drawISSQNBlock(b)
	drawFederalBlock(b)
	drawIBSCBSBlock(b)
	drawTotalsBlock(b)
	drawComplementaryBlock(b)
	drawReceiptBlock(b)

	return pdf.Bytes()
}
