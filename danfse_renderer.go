package danfse

import (
	_ "embed"
	"fmt"
	"strings"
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
	// NFS-e — que vivem o cancelamento e a substituição que a NT 008/2026 v1.03.01
	// (itens 2.5.1 e 2.5.2) manda carimbar em marca d'água. Ver situacao.go.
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

// danfseModel is one of the documents of the technical note.
type danfseModel int

const (
	modelStandard danfseModel = iota // DANFSe Padrão v2.1
	modelSpecial                     // DANFSe Especial v1.0
)

// modelOf returns the model that prints the invoice: the special one is for the
// national codes that start with 99, which are outside the ISSQN. The code has to
// be normalized before, for a blank at its start would hide them.
func modelOf(nfse *NFSe) danfseModel {
	if strings.HasPrefix(nfse.InfNFSe.DPS.InfDPS.Serv.CServ.CTribNac, "99") {
		return modelSpecial
	}
	return modelStandard
}

func (m danfseModel) sheet() sheet {
	if m == modelSpecial {
		return specialSheet()
	}
	return standardSheet()
}

// operationTitle is the title of the block with the description.
func (m danfseModel) operationTitle() string {
	if m == modelSpecial {
		return "OPERAÇÃO / FORNECIMENTO"
	}
	return "SERVIÇO PRESTADO"
}

// complementaryItems is what the complementary information shows.
func (m danfseModel) complementaryItems() []infoItem {
	if m == modelSpecial {
		return specialItems()
	}
	return standardItems()
}

// blockContext is what a block needs to draw itself. Each Render builds its own
// and hands it over by value, so simultaneous renderings share nothing.
type blockContext struct {
	pdf   *pageWriter
	nfse  *NFSe
	model danfseModel
	calc  calculation
	page  pageLayout
	block blockID // block being drawn, set by open
}

// contentOf measures what the layout needs to know about the invoice. The sheet
// of a model ignores the blocks and the rows that it does not have.
func contentOf(pdf *pageWriter, nfse *NFSe, calc calculation) pageContent {
	serv := nfse.InfNFSe.DPS.InfDPS.Serv
	pdf.begin(modelOf(nfse).operationTitle()).SetFont("LiberationSans", "", 7)
	descriptionLines := countLines(pdf, serv.CServ.XDescServ, cmToPt(descriptionWidth))
	group := nfse.InfNFSe.DPS.InfDPS.IBSCBS
	property, goods, condominium := group.Imovel, group.BensMoveis, group.Condominios
	return pageContent{
		absentBlocks: map[blockID]bool{
			blockTaker:        !takerOf(nfse).identified(),
			blockRecipient:    recipientIsTaker(nfse) || !recipientOf(nfse).identified(),
			blockIntermediary: !intermediaryOf(nfse).identified(),
			blockISSQN:        !subjectToISSQN(nfse),
			blockSimples:      outsideSimples(nfse),
			blockProperty:     !hasProperty(property),
			blockGoods:        !anyFilled(goods),
			blockCondominium:  !hasCondominium(condominium),
		},
		absentRows: map[rowKey]bool{
			{blockService, rowActivity}:      serv.CServ.CAtvSN == "",
			{blockISSQN, rowSecond}:          !hasISSQNRegimeRow(nfse),
			{blockISSQN, rowThird}:           !hasISSQNAdjustmentRow(nfse, calc),
			{blockFederal, rowSecond}:        !calc.pisCOFINSRow,
			{blockSimples, rowSecond}:        !hasSimplesRateRow(nfse),
			{blockProperty, rowLease}:        !hasLeaseRow(property),
			{blockProperty, rowUnits}:        !anyFilled(property.GUnidImob),
			{blockCondominium, rowCharges}:   !anyFilled(condominium.GCobranca),
			{blockCondominium, rowDiscounts}: !anyFilled(condominium.GDesconto),
		},
		listLines: map[rowKey]int{
			{blockProperty, rowUnits}:        linesOf(len(property.GUnidImob), maxUnits),
			{blockGoods, rowGoods}:           linesOf(len(goods), maxGoods),
			{blockCondominium, rowCharges}:   linesOf(len(condominium.GCobranca), maxCharges),
			{blockCondominium, rowDiscounts}: linesOf(len(condominium.GDesconto), maxDiscounts),
		},
		descriptionLines: descriptionLines,
	}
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
	calc, err := calculate(nfse)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}
	sit, err := situacaoDosEventos(chaveAcesso, eventos)
	if err != nil {
		return nil, fmt.Errorf("pdf: %w", err)
	}

	pdf := newPageWriter()
	pdf.AddTTFFont("LiberationSans", r.fontRegData)
	pdf.AddTTFFont("LiberationSans-Bold", r.fontBoldData)

	model := modelOf(nfse)
	page := model.sheet().arrange(contentOf(pdf, nfse, calc))

	// Marca d'água da nota cancelada/substituída antes de todo o resto: o
	// conteúdo do DANFSe é impresso por cima dela (NT, item 2.5).
	drawMarcaDagua(pdf, sit.marcaDagua())

	// Borda da Página (1 pt)
	pdf.begin("borda da página")
	pdf.SetLineWidth(1.0)
	pdf.RectFromUpperLeftWithStyle(cmToPt(pageEdge), cmToPt(pageEdge), cmToPt(pageWidth), cmToPt(pageHeight), "D")

	// Linhas internas (0.5 pt)
	pdf.SetLineWidth(0.5)

	b := blockContext{pdf: pdf, nfse: nfse, model: model, calc: calc, page: page}
	drawHeaderBlock(b, r.logoData)
	drawAccessKeyBlock(b, chaveAcesso)
	drawIdentificationBlock(b)
	drawProviderBlock(b)
	drawTakerBlock(b)
	drawRecipientBlock(b)
	drawIntermediaryBlock(b)
	if model == modelSpecial {
		drawOperationBlock(b)
		drawPropertyBlock(b)
		drawGoodsBlock(b)
		drawCondominiumBlock(b)
	} else {
		drawServiceBlock(b)
		drawISSQNBlock(b)
	}
	drawFederalBlock(b)
	drawIBSCBSBlock(b)
	drawSimplesBlock(b)
	drawTotalsBlock(b)
	drawComplementaryBlock(b)
	drawReceiptBlock(b)

	return pdf.Bytes()
}

// open names the block being drawn and draws its title cell: the shading, the
// line above it and the title. A collapsed block has none of them: sentence draws
// all of it. open returns the context the block draws with.
func (b blockContext) open(block blockID, title string) blockContext {
	b.pdf.begin(title)
	b.block = block
	if b.collapsed() {
		return b
	}
	width := columnWidth
	if block == blockComplementary {
		width = fullWidth
	}
	b.shade(rowTitle, 1, width)
	b.divider(rowTitle)
	if row, printed := b.row(rowTitle); printed {
		b.pdf.SetFont("LiberationSans-Bold", "", 7)
		b.pdf.SetXY(cmToPt(textX(1)), cmToPt(row.top+labelOffset))
		b.pdf.Cell(title)
	}
	return b
}

// row returns the place of a row of the block, false when it is not printed.
func (b blockContext) row(row rowID) (placedRow, bool) {
	placed, printed := b.page.rows[rowKey{b.block, row}]
	return placed, printed
}

// collapsed tells whether the block is absent and has a single line.
func (b blockContext) collapsed() bool {
	return b.page.collapsed[b.block]
}

// sentence draws a collapsed block: the line on top and text across the page.
func (b blockContext) sentence(text string) {
	b.divider(rowTitle)
	if row, printed := b.row(rowTitle); printed {
		b.pdf.SetFont("LiberationSans", "", 7)
		b.pdf.SetXY(cmToPt(colX1), cmToPt(row.top+labelOffset))
		b.pdf.CenteredCell(cmToPt(fullWidth), cmToPt(row.height-labelOffset), text)
	}
}

// shade fills a row with the 5% grey, from a column on, for width cm at most.
func (b blockContext) shade(row rowID, column int, width float64) {
	if placed, printed := b.row(row); printed {
		x := columnX(column)
		b.pdf.SetFillColor(242, 242, 242)
		b.pdf.RectFromUpperLeftWithStyle(cmToPt(x), cmToPt(placed.top), cmToPt(min(width, rightEdge-x)), cmToPt(placed.height), "F")
		b.pdf.SetFillColor(0, 0, 0)
	}
}

// divider draws the line across the page on top of a row.
func (b blockContext) divider(row rowID) {
	if placed, printed := b.row(row); printed {
		b.pdf.Line(cmToPt(colX1), cmToPt(placed.top), cmToPt(rightEdge), cmToPt(placed.top))
	}
}

// field is a label and, under it, its value, cut at the end of the last of the
// columns it spans.
type field struct {
	column, span int
	label, value string
}

// placeValue is the value of a field that shows a place, already with the width
// the field has for it.
func (b blockContext) placeValue(column, span int, p place) string {
	b.pdf.SetFont("LiberationSans", "", 7)
	return p.fit(b.pdf, cmToPt(textLimit(column+span-1)-colGutter)-cmToPt(textX(column)))
}

// fields draws the fields of a row, or nothing when the row is not printed.
func (b blockContext) fields(row rowID, fields ...field) {
	placed, printed := b.row(row)
	if !printed {
		return
	}
	labelSize := 6.0
	if b.block == blockIdentification {
		labelSize = 7
	}
	b.pdf.SetFont("LiberationSans-Bold", "", labelSize)
	for _, f := range fields {
		b.pdf.SetXY(cmToPt(textX(f.column)), cmToPt(placed.top+labelOffset))
		b.pdf.Cell(f.label)
	}
	b.pdf.SetFont("LiberationSans", "", 7)
	for _, f := range fields {
		b.pdf.SetXY(cmToPt(textX(f.column)), cmToPt(placed.top+valueOffset))
		fitCell(b.pdf, textLimit(f.column+f.span-1), f.value)
	}
}

// unlabeled draws the values of a row that has no labels, at its very top.
func (b blockContext) unlabeled(row rowID, fields ...field) {
	placed, printed := b.row(row)
	if !printed {
		return
	}
	b.pdf.SetFont("LiberationSans", "", 7)
	for _, f := range fields {
		b.pdf.SetXY(cmToPt(textX(f.column)), cmToPt(placed.top))
		fitCell(b.pdf, textLimit(f.column+f.span-1), f.value)
	}
}

// listColumn is a label and, under it, one value for each record of a list.
type listColumn struct {
	column, span int
	label        string
	value        func(record int) string
}

// list draws a row that has a record in each line, limit at most, the same one
// across its columns. Only the records that are shown are read.
func (b blockContext) list(row rowID, records, limit int, columns ...listColumn) {
	placed, printed := b.row(row)
	if !printed {
		return
	}
	shown := recordsIn(linesAt(b.page.listLines, rowKey{b.block, row}), records, limit)
	b.pdf.SetFont("LiberationSans-Bold", "", 6)
	for _, c := range columns {
		b.pdf.SetXY(cmToPt(textX(c.column)), cmToPt(placed.top+labelOffset))
		b.pdf.Cell(c.label)
	}
	b.pdf.SetFont("LiberationSans", "", 7)
	line := func(i int, value func(c listColumn) string) {
		for _, c := range columns {
			b.pdf.SetXY(cmToPt(textX(c.column)), cmToPt(placed.top+valueOffset+float64(i)*lineStep))
			fitCell(b.pdf, textLimit(c.column+c.span-1), value(c))
		}
	}
	for i := range shown {
		line(i, func(c listColumn) string { return c.value(i) })
	}
	if shown < records {
		line(shown, func(listColumn) string { return moreRecords })
	}
}

// paragraph writes text from top (cm) down, cut at the given number of lines.
func (b blockContext) paragraph(top, width float64, lines int, text string) {
	b.pdf.SetFont("LiberationSans", "", 7)
	b.pdf.SetXY(cmToPt(textX(1)), cmToPt(top))
	height := cmToPt(float64(lines) * lineStep)
	b.pdf.MultiCell(cmToPt(width), height, limitLines(b.pdf, ouTraco(text), cmToPt(width), lines))
}
