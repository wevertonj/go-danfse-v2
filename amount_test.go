package danfse

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	formatCause   = "não é um número decimal; use só algarismos de 0 a 9, com ponto antes das casas decimais (ex.: 1234.56)"
	integerCause  = "tem mais de 15 algarismos antes do ponto; informe no máximo 15"
	fractionCause = "tem mais de 2 casas decimais; informe no máximo 2"
	negativeCause = "é negativo, e este campo não aceita sinal; informe o valor sem o sinal"
)

func TestParseCents(t *testing.T) {
	valid := []struct {
		text string
		want int64
	}{
		{"0", 0},
		{"0.00", 0},
		{"0.01", 1},
		{"0.1", 10},
		{"10.5", 1050},
		{"10.05", 1005},
		{"1234567.8", 123456780},
		{"14500.50", 1450050},
		{"007.50", 750},
		{"999999999999999", 99999999999999900},
		{"999999999999999.99", 99999999999999999},
		// Nearest float64 values of these amounts are not the amounts.
		{"90071992547409.93", 9007199254740993},
		{"1.15", 115},
	}
	for _, tc := range valid {
		t.Run("should read "+tc.text+" exactly in cents (C3)", func(t *testing.T) {
			cents, present, err := parseCents(tc.text)

			require.NoError(t, err)
			assert.True(t, present)
			assert.Equal(t, tc.want, cents)
		})
	}

	t.Run("should report an empty value as absent, not as an error (C3)", func(t *testing.T) {
		cents, present, err := parseCents("")

		require.NoError(t, err)
		assert.False(t, present)
		assert.Zero(t, cents)
	})

	invalid := []struct {
		name, text, cause string
	}{
		{"NaN", "NaN", formatCause},
		{"Inf", "Inf", formatCause},
		{"-Inf", "-Inf", formatCause},
		{"exponent", "1e5", formatCause},
		{"digit separator", "1_000", formatCause},
		{"hexadecimal", "0x1", formatCause},
		{"plus sign", "+1.00", formatCause},
		{"lone minus sign", "-", formatCause},
		{"double minus sign", "--1", formatCause},
		{"minus sign in the cents", "1.-5", formatCause},
		{"lone point", ".", formatCause},
		{"no integer part", ".50", formatCause},
		{"no decimals after the point", "10.", formatCause},
		{"two points", "1.2.3", formatCause},
		{"decimal comma", "10,50", formatCause},
		{"Brazilian notation", "1.234,56", formatCause},
		{"surrounding space", " 1.00", formatCause},
		{"blank", " ", formatCause},
		{"line break at the end", "1.00\n", formatCause},
		{"Arabic digits", "١٢٣", formatCause},
		{"full-width digits", "１２３", formatCause},
		{"full-width decimals", "1.５", formatCause},
		{"16 integer digits", "1000000000000000", integerCause},
		{"16 integer digits with leading zero", "0999999999999999", integerCause},
		{"3 decimals", "10.555", fractionCause},
		{"negative", "-0.01", negativeCause},
		{"negative zero", "-0.00", negativeCause},
	}
	for _, tc := range invalid {
		t.Run("should refuse "+tc.name+" telling the cause (C3)", func(t *testing.T) {
			cents, present, err := parseCents(tc.text)

			require.EqualError(t, err, tc.cause)
			assert.True(t, present, "an invalid value was informed")
			assert.Zero(t, cents)
		})
	}
}

func TestParseSignedCents(t *testing.T) {
	valid := []struct {
		text string
		want int64
	}{
		{"-0.01", -1},
		{"-100.00", -10000},
		{"-10.5", -1050},
		{"-0.00", 0},
		{"100.00", 10000},
		{"-999999999999999.99", -99999999999999999},
	}
	for _, tc := range valid {
		t.Run("should accept "+tc.text+" where the sign is allowed (C3)", func(t *testing.T) {
			cents, present, err := parseSignedCents(tc.text)

			require.NoError(t, err)
			assert.True(t, present)
			assert.Equal(t, tc.want, cents)
		})
	}

	t.Run("should report an empty value as absent (C3)", func(t *testing.T) {
		_, present, err := parseSignedCents("")

		require.NoError(t, err)
		assert.False(t, present)
	})

	invalid := []struct{ text, cause string }{
		{"-", formatCause},
		{"--1", formatCause},
		{"+1", formatCause},
		{"-Inf", formatCause},
		{"-NaN", formatCause},
		{"-1e5", formatCause},
		{"-1000000000000000", integerCause},
		{"-1.234", fractionCause},
	}
	for _, tc := range invalid {
		t.Run("should still refuse "+tc.text+" (C3)", func(t *testing.T) {
			_, _, err := parseSignedCents(tc.text)

			require.EqualError(t, err, tc.cause)
		})
	}
}

func TestSumCents(t *testing.T) {
	const overflowCause = "a soma dos valores passa do limite que a biblioteca calcula; confira os valores informados"

	valid := []struct {
		name  string
		terms []int64
		want  int64
	}{
		{"no terms", nil, 0},
		{"mixed signs", []int64{1050, -50, 1}, 1001},
		{"exactly the largest total", []int64{math.MaxInt64 - 1, 1}, math.MaxInt64},
		{"exactly the smallest total", []int64{math.MinInt64 + 1, -1}, math.MinInt64},
		{"opposite extremes", []int64{math.MaxInt64, math.MinInt64}, -1},
	}
	for _, tc := range valid {
		t.Run("should add "+tc.name+" (C3)", func(t *testing.T) {
			total, err := sumCents(tc.terms...)

			require.NoError(t, err)
			assert.Equal(t, tc.want, total)
		})
	}

	overflow := []struct {
		name  string
		terms []int64
	}{
		{"above the largest total", []int64{math.MaxInt64, 1}},
		{"below the smallest total", []int64{math.MinInt64, -1}},
		{"two largest values", []int64{math.MaxInt64, math.MaxInt64}},
		{"two smallest values", []int64{math.MinInt64, math.MinInt64}},
	}
	for _, tc := range overflow {
		t.Run("should refuse a sum "+tc.name+" (C3)", func(t *testing.T) {
			total, err := sumCents(tc.terms...)

			require.EqualError(t, err, overflowCause)
			assert.Zero(t, total)
		})
	}
}

func TestFormatCents(t *testing.T) {
	cases := []struct {
		cents int64
		want  string
	}{
		{0, "R$ 0,00"},
		{5, "R$ 0,05"},
		{-5, "-R$ 0,05"},
		{99999, "R$ 999,99"},
		{100000, "R$ 1.000,00"},
		{123456, "R$ 1.234,56"},
		{-10000, "-R$ 100,00"},
		{-123456789, "-R$ 1.234.567,89"},
		{99999999999999999, "R$ 999.999.999.999.999,99"},
		{math.MaxInt64, "R$ 92.233.720.368.547.758,07"},
		{math.MinInt64, "-R$ 92.233.720.368.547.758,08"},
	}
	for _, tc := range cases {
		t.Run("should print "+tc.want+" (C3)", func(t *testing.T) {
			assert.Equal(t, tc.want, formatCents(tc.cents))
		})
	}
}

func TestFormatPercent(t *testing.T) {
	cases := []struct{ name, text, want string }{
		{"zero", "0", "0,00%"},
		{"an integer", "5", "5,00%"},
		{"two decimals", "12.34", "12,34%"},
		{"one decimal", "12.3", "12,30%"},
		{"less than one", "0.05", "0,05%"},
		{"the whole", "100.00", "100,00%"},
		{"a thousand", "1234.56", "1.234,56%"},
		{"a value that float64 rounds", "90071992547409.93", "90.071.992.547.409,93%"},
		{"the largest value of the layout", "999999999999999.99", "999.999.999.999.999,99%"},
		{"an absent value as received", "", ""},
		{"a word as received", "NaN", "NaN"},
		{"an exponent as received", "1e5", "1e5"},
		{"a decimal comma as received", "12,34", "12,34"},
		{"the symbol as received", "12%", "12%"},
		{"three decimals as received", "1.234", "1.234"},
		{"a negative value as received", "-5.00", "-5.00"},
	}
	for _, tc := range cases {
		t.Run("should print "+tc.name+" (C3)", func(t *testing.T) {
			assert.Equal(t, tc.want, formatPercent(tc.text))
		})
	}

	t.Run("should treat an absent or invalid value as formatCurrency does (C3)", func(t *testing.T) {
		for _, text := range []string{"", " ", "NaN", "1e5", "-5.00", "1.234", "1000000000000000"} {
			assert.Equal(t, formatCurrency(text), formatPercent(text))
		}
	})
}
