package danfse

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// decimalPaths are the fields of NFSe that the national layout types as a
// decimal (TSDec* in tiposSimples). A field added to the structs whose name
// looks like one has to be added here as well.
var decimalPaths = strings.Fields(`
	infNFSe/valores/vLiq
	infNFSe/valores/vTotalRet
	infNFSe/valores/vCalcBM
	infNFSe/valores/vCalcDR
	infNFSe/valores/vCalcAjusteBCISSQN
	infNFSe/valores/vBC
	infNFSe/valores/pAliqAplic
	infNFSe/valores/vISSQN
	infNFSe/IBSCBS/valores/vBC
	infNFSe/IBSCBS/valores/vCalcAjusteBCLocImoveis
	infNFSe/IBSCBS/valores/vCalcAjusteBCIBSCBS
	infNFSe/IBSCBS/valores/vReceitaBrutaSN
	infNFSe/IBSCBS/valores/vCalcReeRepRes
	infNFSe/IBSCBS/valores/vCalcDedRedIBSCBS
	infNFSe/IBSCBS/valores/uf/pIBSUF
	infNFSe/IBSCBS/valores/uf/pRedAliqUF
	infNFSe/IBSCBS/valores/uf/pAliqEfetUF
	infNFSe/IBSCBS/valores/mun/pIBSMun
	infNFSe/IBSCBS/valores/mun/pRedAliqMun
	infNFSe/IBSCBS/valores/mun/pAliqEfetMun
	infNFSe/IBSCBS/valores/fed/pCBS
	infNFSe/IBSCBS/valores/fed/pRedAliqCBS
	infNFSe/IBSCBS/valores/fed/pAliqEfetCBS
	infNFSe/IBSCBS/totCIBS/vTotNF
	infNFSe/IBSCBS/totCIBS/gIBS/vIBSTot
	infNFSe/IBSCBS/totCIBS/gIBS/gIBSUFTot/vIBSUF
	infNFSe/IBSCBS/totCIBS/gIBS/gIBSMunTot/vIBSMun
	infNFSe/IBSCBS/totCIBS/gCBS/vCBS
	infNFSe/IBSCBS/totCIBS/gTribSN/pIBSSN
	infNFSe/IBSCBS/totCIBS/gTribSN/vIBSSN
	infNFSe/IBSCBS/totCIBS/gTribSN/pCBSSN
	infNFSe/IBSCBS/totCIBS/gTribSN/vCBSSN
	infNFSe/DPS/infDPS/IBSCBS/imovel/gLocacao/pCopropriedade
	infNFSe/DPS/infDPS/IBSCBS/imovel/gLocacao/vTotOper
	infNFSe/DPS/infDPS/IBSCBS/imovel/gLocacao/vDescIncondTot
	infNFSe/DPS/infDPS/IBSCBS/imovel/gLocacao/vDescCondTot
	infNFSe/DPS/infDPS/IBSCBS/condominios/gCobranca[1]/vCobranca
	infNFSe/DPS/infDPS/IBSCBS/condominios/gDesconto[1]/vDesconto
	infNFSe/DPS/infDPS/IBSCBS/valores/vDescIncond
	infNFSe/DPS/infDPS/IBSCBS/valores/vCalcReeRepRes
	infNFSe/DPS/infDPS/IBSCBS/valores/vBC
	infNFSe/DPS/infDPS/IBSCBS/valores/uf/pRedAliqUF
	infNFSe/DPS/infDPS/IBSCBS/valores/uf/pIBSUF
	infNFSe/DPS/infDPS/IBSCBS/valores/uf/pAliqEfetUF
	infNFSe/DPS/infDPS/IBSCBS/valores/mun/pRedAliqMun
	infNFSe/DPS/infDPS/IBSCBS/valores/mun/pIBSMun
	infNFSe/DPS/infDPS/IBSCBS/valores/mun/pAliqEfetMun
	infNFSe/DPS/infDPS/IBSCBS/valores/fed/pRedAliqCBS
	infNFSe/DPS/infDPS/IBSCBS/valores/fed/pCBS
	infNFSe/DPS/infDPS/IBSCBS/valores/fed/pAliqEfetCBS
	infNFSe/DPS/infDPS/IBSCBS/totCIBS/gIBS/gIBSMunTot/vIBSMun
	infNFSe/DPS/infDPS/IBSCBS/totCIBS/gIBS/gIBSUFTot/vIBSUF
	infNFSe/DPS/infDPS/IBSCBS/totCIBS/gIBS/vIBSTot
	infNFSe/DPS/infDPS/IBSCBS/totCIBS/gCBS/vCBS
	infNFSe/DPS/infDPS/IBSCBS/totCIBS/vTotNF
	infNFSe/DPS/infDPS/valores/vServPrest/vServ
	infNFSe/DPS/infDPS/valores/trib/totTrib/vTotTrib/vTotTribFed
	infNFSe/DPS/infDPS/valores/trib/totTrib/vTotTrib/vTotTribEst
	infNFSe/DPS/infDPS/valores/trib/totTrib/vTotTrib/vTotTribMun
	infNFSe/DPS/infDPS/valores/trib/totTrib/pTotTrib/pTotTribFed
	infNFSe/DPS/infDPS/valores/trib/totTrib/pTotTrib/pTotTribEst
	infNFSe/DPS/infDPS/valores/trib/totTrib/pTotTrib/pTotTribMun
	infNFSe/DPS/infDPS/valores/trib/totTrib/pTotTribSN
	infNFSe/DPS/infDPS/valores/trib/tribMun/BM/vRedBCBM
	infNFSe/DPS/infDPS/valores/trib/tribFed/vRetIRRF
	infNFSe/DPS/infDPS/valores/trib/tribFed/vRetCP
	infNFSe/DPS/infDPS/valores/trib/tribFed/vRetCSLL
	infNFSe/DPS/infDPS/valores/trib/tribFed/piscofins/vPis
	infNFSe/DPS/infDPS/valores/trib/tribFed/piscofins/vCofins
	infNFSe/DPS/infDPS/valores/vAjusteBC/pAjusteBCISSQN
	infNFSe/DPS/infDPS/valores/vAjusteBC/vAjusteBCISSQN
	infNFSe/DPS/infDPS/valores/vAjusteBC/vAjusteBCIBSCBSComExt
	infNFSe/DPS/infDPS/valores/vDedRed/pDR
	infNFSe/DPS/infDPS/valores/vDedRed/vDR
	infNFSe/DPS/infDPS/valores/vDescCondIncond/vDescIncond
	infNFSe/DPS/infDPS/valores/vDescCondIncond/vDescCond
`)

// leaf is a text field of NFSe, with its path in the XML.
type leaf struct {
	path  string
	value reflect.Value
}

// leavesOf lists the text fields of nfse and fails on a kind of field that
// normalizeInvoice would skip in silence.
func leavesOf(t *testing.T, nfse *NFSe) []leaf {
	t.Helper()
	var leaves []leaf
	var visit func(value reflect.Value, path string)
	visit = func(value reflect.Value, path string) {
		switch value.Kind() {
		case reflect.String:
			leaves = append(leaves, leaf{path, value})
		case reflect.Pointer:
			value.Set(reflect.New(value.Type().Elem()))
			visit(value.Elem(), path)
		case reflect.Slice:
			value.Set(reflect.MakeSlice(value.Type(), 1, 1))
			visit(value.Index(0), path+"[1]")
		case reflect.Struct:
			for i := range value.NumField() {
				field := value.Type().Field(i)
				if field.Type == reflect.TypeFor[xml.Name]() {
					continue
				}
				require.True(t, field.IsExported(), "%s/%s", path, field.Name)
				name, options, _ := strings.Cut(field.Tag.Get("xml"), ",")
				space, local, found := strings.Cut(name, " ")
				if options == "attr" {
					local = "@" + name
				} else {
					require.True(t, found, "%s/%s has no namespace in its tag", path, field.Name)
					require.Equal(t, nfseNamespace, space)
				}
				visit(value.Field(i), strings.TrimPrefix(path+"/"+local, "/"))
			}
		default:
			require.Fail(t, "field of a kind that is not normalized", "%s is a %s", path, value.Kind())
		}
	}
	visit(reflect.ValueOf(nfse).Elem(), "")
	return leaves
}

func TestNormalizeInvoice_Coverage(t *testing.T) {
	const environmentPath = "infNFSe/DPS/infDPS/tpAmb"
	decimals := map[string]bool{}
	for _, path := range decimalPaths {
		decimals[path] = true
	}

	t.Run("should sanitize every text field (C4)", func(t *testing.T) {
		nfse := &NFSe{}
		leaves := leavesOf(t, nfse)
		require.Greater(t, len(leaves), 100)
		for _, field := range leaves {
			switch {
			case decimals[field.path]:
				field.value.SetString("1.00")
			case field.path == environmentPath:
				field.value.SetString("1")
			default:
				field.value.SetString("\n a\u200b\t b\xff ")
			}
		}

		require.NoError(t, normalizeInvoice(nfse))

		for _, field := range leaves {
			if !decimals[field.path] && field.path != environmentPath {
				assert.Equal(t, "a b\uFFFD", field.value.String(), field.path)
			}
		}
	})

	t.Run("should refuse an invalid amount in every decimal field and only there (C3, C10)", func(t *testing.T) {
		nfse := &NFSe{}
		leaves := leavesOf(t, nfse)
		found := 0
		for _, field := range leaves {
			nfse.InfNFSe.DPS.InfDPS.TpAmb = "1"
			if field.path == environmentPath {
				continue
			}
			field.value.SetString("1e5")
			err := normalizeInvoice(nfse)
			field.value.SetString("")
			if decimals[field.path] {
				found++
				assert.EqualError(t, err, field.path+": o valor '1e5' "+errAmountFormat.Error())
			} else {
				assert.NoError(t, err, "%s: list it in decimalPaths if the layout types it as a decimal", field.path)
			}
		}
		assert.Equal(t, len(decimalPaths), found)
	})

	t.Run("should reach lists and optional groups (C4)", func(t *testing.T) {
		type item struct {
			Text   string `xml:"http://www.sped.fazenda.gov.br/nfse xTexto"`
			Amount string `xml:"http://www.sped.fazenda.gov.br/nfse vItem"`
		}
		document := struct {
			Items  []item `xml:"http://www.sped.fazenda.gov.br/nfse item"`
			Group  *item  `xml:"http://www.sped.fazenda.gov.br/nfse grupo"`
			Absent *item  `xml:"http://www.sped.fazenda.gov.br/nfse ausente"`
		}{Items: []item{{Text: " a "}, {Text: " b "}}, Group: &item{Text: " c "}}
		value := reflect.ValueOf(&document).Elem()

		require.NoError(t, normalizeFields(value, "raiz"))
		assert.Equal(t, []item{{Text: "a"}, {Text: "b"}}, document.Items)
		assert.Equal(t, "c", document.Group.Text)

		document.Items[1].Amount = "x"
		assert.EqualError(t, normalizeFields(value, "raiz"), "raiz/item[2]/vItem: o valor 'x' "+errAmountFormat.Error())
		document.Items[1].Amount, document.Group.Amount = "", "x"
		assert.EqualError(t, normalizeFields(value, "raiz"), "raiz/grupo/vItem: o valor 'x' "+errAmountFormat.Error())
	})

	t.Run("should accept a sign only in the foreign trade adjustment (C3)", func(t *testing.T) {
		text, err := normalizeText("-10.00", "valores/vAjusteBCIBSCBSComExt")
		require.NoError(t, err)
		assert.Equal(t, "-10.00", text)

		_, err = normalizeText("-10.00", "valores/vLiq")
		assert.EqualError(t, err, "valores/vLiq: o valor '-10.00' "+errAmountNegative.Error())
	})
}

func TestRender_Amounts(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	const format = "não é um número decimal; use só algarismos de 0 a 9, com ponto antes das casas decimais (ex.: 1234.56)"
	const blank = "tem espaço ou caractere invisível; remova-o"

	for _, tc := range []struct{ value, quoted, cause string }{
		{"NaN", "NaN", format},
		{"Inf", "Inf", format},
		{"-Inf", "-Inf", format},
		{"1e5", "1e5", format},
		{"1_000", "1_000", format},
		{"0x1", "0x1", format},
		{"+1.00", "+1.00", format},
		{"1.234,56", "1.234,56", format},
		{".50", ".50", format},
		{"1.", "1.", format},
		{" 1.00", "1.00", blank},
		{"1.00\n", "1.00", blank},
		{"1\u200b.00", "1.00", blank},
		{"-1.00", "-1.00", "é negativo, e este campo não aceita sinal; informe o valor sem o sinal"},
		{"1.234", "1.234", "tem mais de 2 casas decimais; informe no máximo 2"},
		{"1234567890123456", "1234567890123456", "tem mais de 15 algarismos antes do ponto; informe no máximo 15"},
		{strings.Repeat("x", 400), strings.Repeat("x", 37) + "...", format},
	} {
		t.Run("should refuse the amount "+tc.quoted+" with "+tc.cause[:10]+" (C3, C10)", func(t *testing.T) {
			t.Parallel()
			pdf, err := NewDanfseRenderer().Render([]byte(changed(t, mock, "<vLiq>14500.50<", "<vLiq>"+tc.value+"<")))

			require.EqualError(t, err, "pdf: infNFSe/valores/vLiq: o valor '"+tc.quoted+"' "+tc.cause)
			assert.Nil(t, pdf)
		})
	}

	t.Run("should refuse an invalid percentage (C3, C10)", func(t *testing.T) {
		t.Parallel()
		_, err := NewDanfseRenderer().Render([]byte(changed(t, mock, ">6.00<", ">6%<")))
		require.EqualError(t, err, "pdf: infNFSe/DPS/infDPS/valores/trib/totTrib/pTotTribSN: o valor '6%' "+format)
	})

	for _, value := range []string{"", " \n ", "0", "0.00", "1.5", "999999999999999.99"} {
		t.Run("should accept the amount '"+strings.TrimSpace(value)+"' (C3)", func(t *testing.T) {
			t.Parallel()
			assertAccepted(t, changed(t, mock, "<vLiq>14500.50<", "<vLiq>"+value+"<"))
		})
	}
}

func TestRender_Environment(t *testing.T) {
	t.Parallel()
	mock := readFixture(t, "mock_danfse.xml")
	const absent = "pdf: infNFSe/DPS/infDPS/tpAmb: tipo de ambiente ausente ou vazio; informe 1 (produção) ou 2 (homologação)"
	unknown := func(value string) string {
		return "pdf: infNFSe/DPS/infDPS/tpAmb: o tipo de ambiente '" + value + "' não existe; informe 1 (produção) ou 2 (homologação)"
	}

	for _, tc := range []struct{ name, element, want string }{
		{"02", "<tpAmb>02</tpAmb>", unknown("02")},
		{"0", "<tpAmb>0</tpAmb>", unknown("0")},
		{"3", "<tpAmb>3</tpAmb>", unknown("3")},
		{"1 2", "<tpAmb>1 2</tpAmb>", unknown("1 2")},
		{"a long text", "<tpAmb>" + strings.Repeat("2", 400) + "</tpAmb>", unknown(strings.Repeat("2", 37) + "...")},
		{"empty", "<tpAmb></tpAmb>", absent},
		{"blank", "<tpAmb> \n </tpAmb>", absent},
		{"absent", "", absent},
	} {
		t.Run("should refuse the environment: "+tc.name+" (C9, C10)", func(t *testing.T) {
			t.Parallel()
			pdf, err := NewDanfseRenderer().Render([]byte(changed(t, mock, "<tpAmb>1</tpAmb>", tc.element)))

			require.EqualError(t, err, tc.want)
			assert.Nil(t, pdf)
		})
	}

	for _, value := range []string{" 1 ", "2", " 2 "} {
		t.Run("should accept the environment '"+value+"' (C9)", func(t *testing.T) {
			t.Parallel()
			assertAccepted(t, changed(t, mock, "<tpAmb>1</tpAmb>", "<tpAmb>"+value+"</tpAmb>"))
		})
	}
}

func TestRender_RefusalOrder(t *testing.T) {
	mock := readFixture(t, "mock_danfse.xml")
	badEvent := []byte("not xml")
	render := func(document string) error {
		_, err := NewDanfseRenderer().Render([]byte(document), badEvent)
		return err
	}
	// Each document carries every fault that comes later than its own.
	events := mock
	amounts := changed(t, events, "<vLiq>14500.50<", "<vLiq>NaN<")
	key := changed(t, amounts, `<infNFSe Id="NFS`, `<infNFSe Id="`)
	structure := key + "lixo"

	t.Run("should refuse structure, key, amounts and events in this order (C10)", func(t *testing.T) {
		assert.ErrorContains(t, render(structure), "texto depois do fim do elemento raiz")
		assert.ErrorContains(t, render(key), "chave de acesso (infNFSe/@Id)")
		assert.ErrorContains(t, render(amounts), "infNFSe/valores/vLiq")
		assert.ErrorContains(t, render(events), "evento 1")
	})
}

func TestRender_Concurrent(t *testing.T) {
	t.Parallel()
	t.Run("should let one renderer draw the same bytes at the same time (C2)", func(t *testing.T) {
		t.Parallel()
		document := []byte(readFixture(t, "mock_danfse.xml"))
		renderer := NewDanfseRenderer()
		want, err := renderer.Render(document)
		require.NoError(t, err)

		var group sync.WaitGroup
		for range 8 {
			group.Go(func() {
				got, err := renderer.Render(document)
				assert.NoError(t, err)
				assert.True(t, bytes.Equal(want, got))
			})
		}
		group.Wait()
	})

	t.Run("should let one renderer draw 12 documents at the same time as if each were alone (C2)", func(t *testing.T) {
		t.Parallel()
		mock := readFixture(t, "mock_danfse.xml")
		cancelled := []byte(readFixture(t, "evento_cancelamento.xml"))
		replacement := []byte(readFixture(t, "evento_substituicao.xml"))
		type job struct {
			invoice []byte
			events  [][]byte
			want    []byte
		}
		jobs := []job{
			{invoice: []byte(readFixture(t, "mock_danfse_minimo.xml"))},
			{invoice: []byte(readFixture(t, "mock_danfse_textos_longos.xml"))},
			{invoice: []byte(mock), events: [][]byte{cancelled}},
			{invoice: []byte(mock), events: [][]byte{replacement}},
		}
		for i := len(jobs); i < 12; i++ {
			invoice := changed(t, mock, "<nNFSe>459123<", fmt.Sprintf("<nNFSe>%d<", 1000+i))
			invoice = changed(t, invoice, "<xDescServ>", "<xDescServ>"+strings.Repeat("servico ", 5*i))
			jobs = append(jobs, job{invoice: []byte(invoice)})
		}
		distinct := map[string]bool{}
		for i := range jobs {
			alone, err := NewDanfseRenderer().Render(jobs[i].invoice, jobs[i].events...)
			require.NoError(t, err)
			jobs[i].want = alone
			distinct[string(alone)] = true
		}
		require.Len(t, distinct, 12, "a document drawn in place of another has to show")

		renderer := NewDanfseRenderer()
		start := make(chan struct{})
		var group sync.WaitGroup
		for i, job := range jobs {
			group.Go(func() {
				<-start
				got, err := renderer.Render(job.invoice, job.events...)
				assert.NoError(t, err)
				assert.True(t, bytes.Equal(job.want, got), "document %d differs from the one drawn alone", i)
			})
		}
		close(start)
		group.Wait()
	})
}
