package danfse

import (
	"errors"
	"math"
	"strconv"
	"strings"
)

const (
	maxIntegerDigits  = 15
	maxFractionDigits = 2
)

// The amount errors carry only the cause and what to do: the caller knows which
// field the value came from and adds its name.
var (
	errAmountFormat   = errors.New("não é um número decimal; use só algarismos de 0 a 9, com ponto antes das casas decimais (ex.: 1234.56)")
	errAmountInteger  = errors.New("tem mais de 15 algarismos antes do ponto; informe no máximo 15")
	errAmountFraction = errors.New("tem mais de 2 casas decimais; informe no máximo 2")
	errAmountNegative = errors.New("é negativo, e este campo não aceita sinal; informe o valor sem o sinal")
	errAmountOverflow = errors.New("a soma dos valores passa do limite que a biblioteca calcula; confira os valores informados")
)

// parseCents reads an unsigned decimal in hundredths, without floating point.
// An empty text is an absent value (present is false), not an error.
func parseCents(text string) (cents int64, present bool, err error) {
	cents, present, err = parseSignedCents(text)
	if err == nil && strings.HasPrefix(text, "-") {
		return 0, present, errAmountNegative
	}
	return cents, present, err
}

// parseSignedCents is parseCents for the fields whose layout allows a negative
// value.
func parseSignedCents(text string) (cents int64, present bool, err error) {
	if text == "" {
		return 0, false, nil
	}
	digits, negative := strings.CutPrefix(text, "-")
	integer, fraction, hasPoint := strings.Cut(digits, ".")
	if !isDigits(integer) || (hasPoint && !isDigits(fraction)) {
		return 0, true, errAmountFormat
	}
	if len(integer) > maxIntegerDigits {
		return 0, true, errAmountInteger
	}
	if len(fraction) > maxFractionDigits {
		return 0, true, errAmountFraction
	}

	// The limits above keep the result under 10^17, far from the int64 bounds.
	fraction += strings.Repeat("0", maxFractionDigits-len(fraction))
	for _, digit := range []byte(integer + fraction) {
		cents = cents*10 + int64(digit-'0')
	}
	if negative {
		cents = -cents
	}
	return cents, true, nil
}

// sumCents adds the terms and fails instead of wrapping around.
func sumCents(terms ...int64) (int64, error) {
	var total int64
	for _, term := range terms {
		if (term > 0 && total > math.MaxInt64-term) || (term < 0 && total < math.MinInt64-term) {
			return 0, errAmountOverflow
		}
		total += term
	}
	return total, nil
}

// formatCents prints cents as "R$ 1.234,56", or "-R$ 1.234,56" when negative.
func formatCents(cents int64) string {
	sign, magnitude := "", uint64(cents)
	if cents < 0 {
		// Negating after the conversion also holds for math.MinInt64.
		sign, magnitude = "-", -magnitude
	}
	return sign + "R$ " + formatHundredths(magnitude)
}

// formatPercent prints a percentage as "12,34%". A text that is absent or not
// valid comes back as received, as in formatCurrency.
func formatPercent(val string) string {
	hundredths, present, err := parseCents(val)
	if err != nil || !present {
		return val
	}
	return formatHundredths(uint64(hundredths)) + "%"
}

// formatHundredths prints 123456 as "1.234,56".
func formatHundredths(value uint64) string {
	integer := strconv.FormatUint(value/100, 10)
	for i := len(integer) - 3; i > 0; i -= 3 {
		integer = integer[:i] + "." + integer[i:]
	}
	return integer + "," + strconv.FormatUint(100+value%100, 10)[1:]
}
