package danfse

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

// infoItem is an entry of the complementary information: its label and where its
// values come from. The entries are those of item 2.4.5 of NT 008/2026 v1.03.01,
// notes 8 to 11.
type infoItem struct {
	label  string
	values func(*InfNFSeNode) []string
}

// Each model of DANFSe has its own list of these.
var (
	itemIssuerText = infoItem{"Inf. Cont.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.InfoCompl.XInfComp}
	}}
	itemReplacedInvoice = infoItem{"NFS-e Subst.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Subst.ChSubstda}
	}}
	itemReferencedDocument = infoItem{"Doc. Ref.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.InfoCompl.DocRef}
	}}
	itemWorkCode = infoItem{"Inf. Obra - Cód. Obra:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.Obra.CObra}
	}}
	itemWorkCIB = infoItem{"Inf. Obra - CIB:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.Obra.CCIB}
	}}
	itemWorkCEP = infoItem{"Inf. Obra - CEP:", func(inf *InfNFSeNode) []string {
		return []string{formatCEP(inf.DPS.InfDPS.Serv.Obra.End.CEP)}
	}}
	itemWorkForeignCEP = infoItem{"Inf. Obra - CEP Ext.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.Obra.End.EndExt.CEndPost}
	}}
	itemEstateCIB = infoItem{"Inf. Imóvel - CIB:", func(inf *InfNFSeNode) []string {
		return ofUnits(inf, func(unit UnidImobNode) string { return unit.CCIB })
	}}
	itemEstateCEP = infoItem{"Inf. Imóvel - CEP:", func(inf *InfNFSeNode) []string {
		return ofUnits(inf, func(unit UnidImobNode) string { return formatCEP(unit.End.CEP) })
	}}
	itemRealEstateRegistration = infoItem{"Insc. Imob.:", func(inf *InfNFSeNode) []string {
		return append([]string{inf.DPS.InfDPS.Serv.Obra.InscImobFisc},
			ofUnits(inf, func(unit UnidImobNode) string { return unit.InscImobFisc })...)
	}}
	itemEvent = infoItem{"Cod. Evt.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.AtvEvento.IDAtvEvt}
	}}
	itemTechnicalDocument = infoItem{"Doc. Tec.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.InfoCompl.IDDocTec}
	}}
	itemOrder = infoItem{"Núm. Ped.:", func(inf *InfNFSeNode) []string {
		return []string{inf.DPS.InfDPS.Serv.InfoCompl.XPed}
	}}
	itemOrderItems = infoItem{"Item Ped.:", func(inf *InfNFSeNode) []string {
		return inf.DPS.InfDPS.Serv.InfoCompl.GItemPed.XItemPed
	}}
	itemTaxAuthorityText = infoItem{"Inf. A. T. Mun.:", func(inf *InfNFSeNode) []string {
		return []string{cmp.Or(inf.XOutInf, inf.DPS.InfDPS.Serv.InfoCompl.XOutInf)}
	}}
)

// standardItems is in the order they are printed.
func standardItems() []infoItem {
	return []infoItem{
		itemIssuerText, itemReplacedInvoice, itemReferencedDocument,
		itemWorkCode, itemWorkCIB, itemWorkCEP, itemWorkForeignCEP,
		itemEstateCIB, itemEstateCEP, itemRealEstateRegistration,
		itemEvent, itemTechnicalDocument, itemOrder, itemOrderItems, itemTaxAuthorityText,
	}
}

// specialItems is in the order they are printed. What the DANFSe Especial shows in
// blocks of its own, or has no place for, is not here.
func specialItems() []infoItem {
	return []infoItem{
		itemIssuerText, itemReplacedInvoice, itemReferencedDocument,
		itemTechnicalDocument, itemOrder, itemOrderItems,
	}
}

func ofUnits(inf *InfNFSeNode, value func(UnidImobNode) string) []string {
	var values []string
	for _, unit := range inf.DPS.InfDPS.IBSCBS.Imovel.GUnidImob {
		values = append(values, value(unit))
	}
	return values
}

// entry returns the label with the values, or nothing without any value.
func (i infoItem) entry(values ...string) string {
	if text := joinFilled(", ", values...); text != "" {
		return i.label + " " + text
	}
	return ""
}

// complementaryInfo is what the block shows: the items in one text and, on a line
// of its own, the approximate total of the taxes, which the law requires.
type complementaryInfo struct {
	text, totals           string
	textLines, totalsLines int
}

// composeInfo composes the items for a block of the given number of lines.
//
// The total of the taxes is never cut. The rest has what is left of the lines and
// maxTextChars, and is empty when no line is left. Only the text of the issuer
// gives up its end, as the technical note asks. The end of the other items is cut
// when they alone do not fit, for the page is a single one.
func composeInfo(pdf *pageWriter, nfse *NFSe, items []infoItem, lines int) complementaryInfo {
	pdf.SetFont("LiberationSans", "", 7)
	width := cmToPt(complementaryWidth)
	info := complementaryInfo{totals: approximateTaxes(nfse)}
	info.totalsLines = countLines(pdf, info.totals, width)
	room := lines - info.totalsLines
	if room < 1 {
		return info
	}
	fits := func(text string) bool {
		return utf8.RuneCountInString(text) <= maxTextChars && countLines(pdf, text, width) <= room
	}

	inf := &nfse.InfNFSe
	entries := make([]string, len(items))
	for i, item := range items {
		entries[i] = item.entry(item.values(inf)...)
	}
	info.text = joinFilled(" | ", entries...)
	if !fits(info.text) {
		info.text = shortenItems(items, entries, inf.DPS.InfDPS.Serv.InfoCompl.XInfComp, fits)
	}
	info.textLines = countLines(pdf, info.text, width)
	return info
}

// shortenItems returns the entries, which do not fit whole, with as much of the
// text of the issuer as fits, be it only the ellipsis. Without room for that the
// entry leaves, and the ellipsis at the end of the others tells there was more.
func shortenItems(items []infoItem, entries []string, issuerText string, fits func(string) bool) string {
	others := slices.Clone(entries)
	position := slices.IndexFunc(items, func(item infoItem) bool { return item.label == itemIssuerText.label })
	if position >= 0 && entries[position] != "" {
		with := func(shorter string) string {
			others[position] = itemIssuerText.entry(shorter)
			return joinFilled(" | ", others...)
		}
		if fits(with(ellipsis)) {
			return with(longestCut(issuerText, func(shorter string) bool { return fits(with(shorter)) }))
		}
		others[position] = ""
	}
	return longestCut(joinFilled(" | ", others...), fits)
}

// longestCut returns the longest beginning of text that fits followed by the
// ellipsis. What comes after the cut may move up a line when the text grows, since
// words are not broken: at such a point the result still fits, but may be part of a
// line short of the longest.
func longestCut(text string, fits func(string) bool) string {
	chars := []rune(text)
	cut := func(kept int) string { return strings.TrimRight(string(chars[:kept]), " ") + ellipsis }
	return cut(sort.Search(len(chars), func(kept int) bool { return !fits(cut(kept + 1)) }))
}

// approximateTaxes is the line of note 12. The layout has the forms as
// alternatives, and the first one with any value is printed.
func approximateTaxes(nfse *NFSe) string {
	total := nfse.InfNFSe.DPS.InfDPS.Valores.Trib.TotTrib
	amounts, percentages := total.VTotTrib, total.PTotTrib
	spheres := [3]string{}
	switch {
	case !isAbsent(amounts):
		spheres = [3]string{formatCurrency(amounts.VTotTribFed), formatCurrency(amounts.VTotTribEst), formatCurrency(amounts.VTotTribMun)}
	case !isAbsent(percentages):
		spheres = [3]string{formatPercent(percentages.PTotTribFed), formatPercent(percentages.PTotTribEst), formatPercent(percentages.PTotTribMun)}
	case total.PTotTribSN != "":
		return "Alíquota no Simples Nacional: " + formatPercent(total.PTotTribSN)
	}
	return "Totais Aproximados dos Tributos cfe. Lei nº 12.741/2012: Federais: " + ouTraco(spheres[0]) +
		" ; Estaduais: " + ouTraco(spheres[1]) + " ; Municipais: " + ouTraco(spheres[2])
}
