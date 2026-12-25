package danfse

import (
	"fmt"
	"strings"
	"time"
)

// amount is a value in cents that may be absent, which is not the same as zero.
type amount struct {
	cents   int64
	present bool
}

// String prints the amount in reais, or a dash when it is absent.
func (a amount) String() string {
	if !a.present {
		return traco
	}
	return formatCents(a.cents)
}

// magnitude is the amount without its sign.
func (a amount) magnitude() amount {
	if a.cents < 0 {
		a.cents = -a.cents
	}
	return a
}

// calculation has what the page shows and no field of the XML brings ready.
type calculation struct {
	socialContributionsRetained amount
	ownPIS, ownCOFINS           amount
	// pisCOFINSRow tells whether the period of the invoice still has the row of
	// PIS and COFINS.
	pisCOFINSRow bool

	issqnAdjustments amount

	// The adjustments of the IBS and CBS base, without the sign. The special
	// model also counts the ones of the rent of real estate.
	baseAdjustments, baseAdjustmentsSpecial amount

	ibsCBSTotal   amount
	netWithIBSCBS amount
}

// retainedPISCOFINS is the only code of tpRetPisCofins that moves PIS and COFINS
// to the retained contributions. The technical note names no other, not even the
// ones whose description also says that they are retained.
const retainedPISCOFINS = "1"

// calculate does every sum of the page. The invoice has to be normalized before.
func calculate(nfse *NFSe) (calculation, error) {
	info := &nfse.InfNFSe
	dps := &info.DPS.InfDPS
	federal := &dps.Valores.Trib.TribFed
	group := &info.IBSCBS

	const (
		declared    = "infNFSe/DPS/infDPS/valores/"
		federalPath = declared + "trib/tribFed/"
		groupPath   = "infNFSe/IBSCBS/"
	)
	var r termReader
	csll := r.read(federalPath+"vRetCSLL", federal.VRetCSLL)
	pis := r.read(federalPath+"piscofins/vPis", federal.PisCofins.VPis)
	cofins := r.read(federalPath+"piscofins/vCofins", federal.PisCofins.VCofins)
	discount := r.read(declared+"vDescCondIncond/vDescIncond", dps.Valores.VDescCondIncond.VDescIncond)
	issqnDeclared := r.read(declared+"vAjusteBC/vAjusteBCISSQN", dps.Valores.VAjusteBC.VAjusteBCISSQN)
	foreignTrade := r.read(declared+"vAjusteBC/vAjusteBCIBSCBSComExt", dps.Valores.VAjusteBC.VAjusteBCIBSCBSComExt)
	issqnCalculated := r.read("infNFSe/valores/vCalcAjusteBCISSQN", info.Valores.VCalcAjusteBCISSQN)
	issqn := r.read("infNFSe/valores/vISSQN", info.Valores.VISSQN)
	net := r.read("infNFSe/valores/vLiq", info.Valores.VLiq)
	base := r.read(groupPath+"valores/vCalcAjusteBCIBSCBS", group.Valores.VCalcAjusteBCIBSCBS)
	rent := r.read(groupPath+"valores/vCalcAjusteBCLocImoveis", group.Valores.VCalcAjusteBCLocImoveis)
	ibs := r.read(groupPath+"totCIBS/gIBS/vIBSTot", group.TotCIBS.GIBS.VIBSTot)
	cbs := r.read(groupPath+"totCIBS/gCBS/vCBS", group.TotCIBS.GCBS.VCBS)
	invoiceTotal := r.read(groupPath+"totCIBS/vTotNF", group.TotCIBS.VTotNF)
	if r.err != nil {
		return calculation{}, r.err
	}

	result := calculation{
		ownPIS:        pis.amount,
		ownCOFINS:     cofins.amount,
		pisCOFINSRow:  hasPISCOFINSRow(dps.DCompet),
		netWithIBSCBS: invoiceTotal.amount,
	}
	if isAbsent(dps.IBSCBS) {
		result.netWithIBSCBS = net.amount
	}

	retained := []term{csll}
	if federal.PisCofins.TpRetPisCofins == retainedPISCOFINS {
		retained = append(retained, pis, cofins)
		result.ownPIS, result.ownCOFINS = amount{present: true}, amount{present: true}
	}
	issqnTerms := []term{issqnDeclared, issqnCalculated}
	if !isAbsent(info.Valores.VCalcDR) {
		// The older layout has the declared and the calculated deduction as
		// alternatives: adding them would count the same one twice.
		issqnTerms = []term{issqnCalculated}
	}
	baseTerms := []term{discount, base, issqn, pis, cofins, foreignTrade}

	for _, sum := range []struct {
		result *amount
		terms  []term
	}{
		{&result.socialContributionsRetained, retained},
		{&result.issqnAdjustments, issqnTerms},
		{&result.baseAdjustments, baseTerms},
		{&result.baseAdjustmentsSpecial, append(baseTerms, rent)},
		{&result.ibsCBSTotal, []term{ibs, cbs}},
	} {
		var err error
		if *sum.result, err = total(sum.terms...); err != nil {
			return calculation{}, err
		}
	}
	result.baseAdjustments = result.baseAdjustments.magnitude()
	result.baseAdjustmentsSpecial = result.baseAdjustmentsSpecial.magnitude()
	return result, nil
}

// hasPISCOFINSRow tells whether the period goes up to the end of 2026. The row
// stays when the date cannot be read, so that no tax is hidden because of it.
func hasPISCOFINSRow(period string) bool {
	date, err := time.Parse(time.DateOnly, period)
	return err != nil || date.Year() <= 2026
}

// term is an amount of a sum and the path it has in the XML.
type term struct {
	path string
	amount
}

// termReader reads terms and keeps the first error.
type termReader struct{ err error }

func (r *termReader) read(path, text string) term {
	if r.err != nil {
		return term{}
	}
	// normalizeText knows which fields take a sign and names the one it refuses.
	clean, err := normalizeText(text, path)
	var value amount
	if err == nil {
		value.cents, value.present, err = parseSignedCents(clean)
	}
	r.err = err
	return term{path, value}
}

// total adds the terms that are present. It is absent when all of them are.
func total(terms ...term) (amount, error) {
	var paths []string
	var cents []int64
	for _, t := range terms {
		if t.present {
			paths = append(paths, t.path)
			cents = append(cents, t.cents)
		}
	}
	sum, err := sumCents(cents...)
	if err != nil {
		return amount{}, fmt.Errorf("%s: %w", strings.Join(paths, " + "), err)
	}
	return amount{sum, len(cents) > 0}, nil
}
