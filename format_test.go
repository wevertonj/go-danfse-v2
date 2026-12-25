package danfse

import (
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormatCurrency(t *testing.T) {
	valid := []struct{ text, want string }{
		{"", ""},
		{"-", "-"},
		{"0", "R$ 0,00"},
		{"10.5", "R$ 10,50"},
		{"14500.50", "R$ 14.500,50"},
		{"1234567.8", "R$ 1.234.567,80"},
		{"999999999999999.99", "R$ 999.999.999.999.999,99"},
	}
	for _, tc := range valid {
		t.Run("should print "+tc.text+" as "+tc.want+" (C3)", func(t *testing.T) {
			assert.Equal(t, tc.want, formatCurrency(tc.text))
		})
	}

	for _, text := range []string{
		"NaN", "Inf", "-Inf", "1e5", "1_000", "0x1", "-0.01", "-100.00", "10.555",
		"1000000000000000", "1.234,56", "١٢٣", "１２３", "não informado",
	} {
		t.Run("should return "+text+" as received (C3)", func(t *testing.T) {
			require.NotPanics(t, func() {
				assert.Equal(t, text, formatCurrency(text))
			})
		})
	}
}

// Most malformed values have the byte length of the expected format: length
// alone would let them be sliced, in the middle of a character when accented.
func TestDigitFormatters(t *testing.T) {
	cases := []struct {
		name      string
		contract  string
		format    func(string) string
		valid     map[string]string
		malformed []string
	}{
		{
			name:     "formatDoc",
			contract: " (C12)",
			format:   formatDoc,
			valid: map[string]string{
				"12345678000199": "12.345.678/0001-99",
				"58APBW6N000109": "58.APB.W6N/0001-09",
				"8BJSEBRKWX5Z54": "8B.JSE.BRK/WX5Z-54",
				"12345678909":    "123.456.789-09",
			},
			malformed: []string{
				"São José 123", "Não informado", "58apbw6n000109", "1234567800019 ", "12.345.678/000",
				"1234567890A", "Não inform", "çãoçãoe", "１２３45", "1234567890123", "123456789012345",
			},
		},
		{
			name:      "formatCEP",
			format:    formatCEP,
			valid:     map[string]string{"01310200": "01.310-200"},
			malformed: []string{"São Pau", "01310-20", "0131020A", "1３1020", "0131020", "013102000"},
		},
		{
			name:   "formatPhone",
			format: formatPhone,
			valid: map[string]string{
				"1133334444":  "(11) 3333-4444",
				"11999999999": "(11) 99999-9999",
			},
			malformed: []string{"açaíaçai", "çãoção", "ligar às 8", "1133-34444", "+5511999999", "119999999", "551199999999"},
		},
		{
			name:      "formatTribNac",
			format:    formatTribNac,
			valid:     map[string]string{"010101": "01.01.01"},
			malformed: []string{"ação", "çãé", "01.101", "0101A1", "01010", "0101011"},
		},
	}
	for _, tc := range cases {
		for text, want := range tc.valid {
			t.Run(tc.name+" should format "+text+tc.contract, func(t *testing.T) {
				assert.Equal(t, want, tc.format(text))
			})
		}
		for _, text := range append(tc.malformed, "") {
			t.Run(tc.name+" should return "+text+" whole"+tc.contract, func(t *testing.T) {
				got := tc.format(text)

				assert.Equal(t, text, got)
				assert.True(t, utf8.ValidString(got))
			})
		}
	}
}

func TestUFFromIBGEFormat(t *testing.T) {
	assert.Equal(t, "SP", ufFromIBGE("3550308"))
	for _, code := range []string{"35", "355030", "35503080", "35503083550308", "35A0308", "35 0308", "35ção", "3５503"} {
		t.Run("should not derive a state from "+code, func(t *testing.T) {
			assert.Empty(t, ufFromIBGE(code))
		})
	}

	t.Run("should keep a malformed city code whole and without state", func(t *testing.T) {
		assert.Equal(t, "35ção", formatMunUF("", "35ção", "").text())
		assert.Equal(t, "35503083550308", formatMunUF("", "35503083550308", "").text())
	})
}
