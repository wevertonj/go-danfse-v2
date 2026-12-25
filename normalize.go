package danfse

import (
	"reflect"
	"strings"
)

// adoptOlderNames fills what an older layout named or placed differently, so that
// the current name is the only one to be looked for. The older field keeps its
// value, and a current one that has a value always wins.
//
// Fields that make sense only together are taken together: a new amount beside
// an older one would be a calculation that no issuer declared.
func adoptOlderNames(info *InfNFSeNode) {
	dps := &info.DPS.InfDPS

	adoptText(&dps.FinNFSe, dps.IBSCBS.FinNFSe)
	adoptText(&dps.IndDest, dps.IBSCBS.IndDest)
	if lacks(dps.Dest, dps.IBSCBS.Dest) {
		dps.Dest = dps.IBSCBS.Dest
	}
	adoptText(&dps.Serv.ComExt.NDUIMP, dps.Serv.ComExt.NDI)
	adoptText(&dps.Serv.ComExt.NDUE, dps.Serv.ComExt.NRE)

	trib := &dps.IBSCBS.Valores.Trib
	// The class is a subdivision of the code.
	if isAbsent(trib.CST) && isAbsent(trib.CClassTrib) {
		adoptText(&trib.CST, trib.GIBSCBS.CST)
		adoptText(&trib.CClassTrib, trib.GIBSCBS.CClassTrib)
	}

	adoptDeduction(&dps.Valores, info.Valores.VCalcDR)
	adoptAmount(&info.Valores.VCalcAjusteBCISSQN, info.Valores.VCalcDR)
	adoptTaxGroup(&info.IBSCBS, &dps.IBSCBS)
}

// adoptDeduction leaves the declared amount out when the older layout also has the
// calculated one: they are alternatives, and both would count the same deduction
// twice in the adjustments of the ISSQN.
func adoptDeduction(valores *ValoresDPS, calculated string) {
	current, older := &valores.VAjusteBC, &valores.VDedRed
	if !lacks(*current, *older) {
		return
	}
	adoptAmount(&current.PAjusteBCISSQN, older.PDR)
	if isAbsent(calculated) {
		adoptAmount(&current.VAjusteBCISSQN, older.VDR)
	}
	for _, document := range older.Documentos.DocDedRed {
		// The codes of the older list kept their meaning in the current one.
		current.Documentos.DocAjusteBC = append(current.Documentos.DocAjusteBC,
			DocAjusteBCNode{TpAjusteBC: document.TpDedRed})
	}
}

// adoptTaxGroup completes the group of the invoice with its own older names and
// with what older documents bring in the one of the DPS.
func adoptTaxGroup(current *NFSeIBSCBSNode, older *IBSCBSNode) {
	// The code and the name are of the same city.
	if isAbsent(current.CLocalidadeIncid) && isAbsent(current.XLocalidadeIncid) {
		adoptText(&current.CLocalidadeIncid, older.CLocalidadeIncid)
		adoptText(&current.XLocalidadeIncid, older.XLocalidadeIncid)
	}

	valores, total := &current.Valores, &current.TotCIBS
	adoptAmount(&valores.VCalcAjusteBCIBSCBS, valores.VCalcReeRepRes)
	adoptAmount(&valores.VCalcAjusteBCLocImoveis, valores.VCalcDedRedIBSCBS)
	// The totals are the result of the base and the rates.
	if isAbsent(*valores) && isAbsent(*total) {
		adoptAmount(&valores.VBC, older.Valores.VBC)
		adoptAmount(&valores.VCalcAjusteBCIBSCBS, older.Valores.VCalcReeRepRes)
		adoptAmount(&valores.UF.PIBSUF, older.Valores.UF.PIBSUF)
		adoptAmount(&valores.UF.PRedAliqUF, older.Valores.UF.PRedAliqUF)
		adoptAmount(&valores.UF.PAliqEfetUF, older.Valores.UF.PAliqEfetUF)
		adoptAmount(&valores.Mun.PIBSMun, older.Valores.Mun.PIBSMun)
		adoptAmount(&valores.Mun.PRedAliqMun, older.Valores.Mun.PRedAliqMun)
		adoptAmount(&valores.Mun.PAliqEfetMun, older.Valores.Mun.PAliqEfetMun)
		adoptAmount(&valores.Fed.PCBS, older.Valores.Fed.PCBS)
		adoptAmount(&valores.Fed.PRedAliqCBS, older.Valores.Fed.PRedAliqCBS)
		adoptAmount(&valores.Fed.PAliqEfetCBS, older.Valores.Fed.PAliqEfetCBS)

		adoptAmount(&total.VTotNF, older.TotCIBS.VTotNF)
		adoptAmount(&total.GIBS.VIBSTot, older.TotCIBS.GIBS.VIBSTot)
		adoptAmount(&total.GIBS.GIBSUFTot.VIBSUF, older.TotCIBS.GIBS.GIBSUFTot.VIBSUF)
		adoptAmount(&total.GIBS.GIBSMunTot.VIBSMun, older.TotCIBS.GIBS.GIBSMunTot.VIBSMun)
		adoptAmount(&total.GCBS.VCBS, older.TotCIBS.GCBS.VCBS)
	}
}

func adoptText(current *string, older string) {
	if lacks(*current, older) {
		*current = older
	}
}

// adoptAmount leaves an invalid amount where it came from, to be refused later by
// the path it has in the XML and not by the one of a field that is not there.
func adoptAmount(current *string, older string) {
	if _, _, err := parseCents(older); err == nil {
		adoptText(current, older)
	}
}

// lacks tells whether current is absent and older has something to replace it.
func lacks(current, older any) bool {
	return isAbsent(current) && !isAbsent(older)
}

// isAbsent tells whether a field, or every field of a group, has nothing to be
// seen. A list with items is present even when none of what is read from them is.
func isAbsent(field any) bool {
	return isAbsentValue(reflect.ValueOf(field))
}

func isAbsentValue(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.String:
		return !strings.ContainsFunc(value.String(), func(r rune) bool { return !isBlank(r) })
	case reflect.Struct:
		for i := range value.NumField() {
			if !isAbsentValue(value.Field(i)) {
				return false
			}
		}
		return true
	default:
		return value.IsZero()
	}
}
