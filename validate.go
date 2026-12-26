package danfse

import (
	"encoding/xml"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

const (
	environmentProduction = "1"
	environmentTest       = "2"
)

// normalizeInvoice prepares every field of nfse to be drawn: text is sanitized,
// and an amount, a percentage or an environment outside the layout is an error
// that names the field by its path in the XML.
//
// It walks the structs by reflection so that a field added to them is covered
// without being listed here. The access key has to be read before, because it is
// checked as it came.
func normalizeInvoice(nfse *NFSe) error {
	if err := normalizeFields(reflect.ValueOf(nfse).Elem(), ""); err != nil {
		return err
	}
	return checkEnvironment(nfse.InfNFSe.DPS.InfDPS.TpAmb)
}

func normalizeFields(value reflect.Value, path string) error {
	switch value.Kind() {
	case reflect.String:
		text, err := normalizeText(value.String(), path)
		if err != nil {
			return err
		}
		value.SetString(text)
	case reflect.Pointer:
		if !value.IsNil() {
			return normalizeFields(value.Elem(), path)
		}
	case reflect.Slice:
		for i := range value.Len() {
			if err := normalizeFields(value.Index(i), fmt.Sprintf("%s[%d]", path, i+1)); err != nil {
				return err
			}
		}
	case reflect.Struct:
		for i := range value.NumField() {
			field := value.Type().Field(i)
			if field.Type == reflect.TypeFor[xml.Name]() {
				continue
			}
			if err := normalizeFields(value.Field(i), strings.TrimPrefix(path+"/"+xmlFieldName(field), "/")); err != nil {
				return err
			}
		}
	}
	return nil
}

// xmlFieldName is the name of the field in the XML, with "@" before an attribute.
func xmlFieldName(field reflect.StructField) string {
	name, options, _ := strings.Cut(field.Tag.Get("xml"), ",")
	name = name[strings.LastIndex(name, " ")+1:]
	if options == "attr" {
		return "@" + name
	}
	return name
}

// normalizeText returns the text to draw. A field of blanks alone is an absent
// one, whatever its type.
func normalizeText(text, path string) (string, error) {
	clean := sanitizeText(text)
	name := path[strings.LastIndex(path, "/")+1:]
	if clean == "" || !isDecimalField(name) {
		return clean, nil
	}
	parse := parseCents
	if name == "vAjusteBCIBSCBSComExt" {
		parse = parseSignedCents
	}
	if _, _, err := parse(text); err != nil {
		// The quoted value is sanitized, which erases the blank that was refused.
		if errors.Is(err, errAmountFormat) && strings.ContainsFunc(text, isBlank) {
			return "", fmt.Errorf("%s: o valor %s tem espaço ou caractere invisível; remova-o", path, quoteReceived(text))
		}
		return "", fmt.Errorf("%s: o valor %s %w", path, quoteReceived(text), err)
	}
	return text, nil
}

// isDecimalField tells the amounts and percentages by the naming rule of the
// national layout: "v" or "p" followed by an upper case letter (vLiq, pIBSUF).
// Every simple element named so is a decimal there, and no other is.
func isDecimalField(name string) bool {
	return len(name) > 1 && (name[0] == 'v' || name[0] == 'p') && name[1] >= 'A' && name[1] <= 'Z'
}

func checkEnvironment(environment string) error {
	const field = "infNFSe/DPS/infDPS/tpAmb"
	const accepted = "informe 1 (produção) ou 2 (homologação)"
	switch environment {
	case environmentProduction, environmentTest:
		return nil
	case "":
		return fmt.Errorf("%s: tipo de ambiente ausente ou vazio; %s", field, accepted)
	default:
		return fmt.Errorf("%s: o tipo de ambiente %s não existe; %s", field, quoteReceived(environment), accepted)
	}
}
