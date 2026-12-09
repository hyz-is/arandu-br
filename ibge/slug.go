package ibge

import "strings"

// Slug is a place name written as an address: lower case ASCII letters and
// digits, joined by single hyphens.
//
// Accents are taken off the letter they sit on (São to sao, Guaçu to guacu),
// an apostrophe is dropped with nothing in its place (d'Oeste to doeste), and
// every other run of characters that is not a letter or a digit becomes one
// hyphen, never at either end:
//
//	Slug("São José dos Campos")   // "sao-jose-dos-campos"
//	Slug("Santa Bárbara d'Oeste") // "santa-barbara-doeste"
//	Slug("Embu-Guaçu")            // "embu-guacu"
//
// It is the slug stored for every municipality, and the key Find, Lookup and
// Search compare a typed name by, so a name typed with or without its
// accents, its apostrophe or its hyphen finds the same place.
func Slug(name string) string {
	var out strings.Builder
	out.Grow(len(name))
	pending := false
	for _, r := range name {
		if isApostrophe(r) {
			continue
		}
		folded := fold(r)
		if folded == 0 {
			pending = out.Len() > 0
			continue
		}
		if pending {
			out.WriteByte('-')
			pending = false
		}
		out.WriteByte(folded)
	}
	return out.String()
}

// isApostrophe reports whether r is one of the marks written for an elided
// vowel, which a slug drops rather than turning into a hyphen.
func isApostrophe(r rune) bool {
	switch r {
	case '\'', '’', '‘', '´', '`':
		return true
	}
	return false
}

// fold is the lower case ASCII letter or digit r is written with in a slug,
// or 0 when r is neither.
func fold(r rune) byte {
	switch {
	case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		return byte(r)
	case r >= 'A' && r <= 'Z':
		return byte(r - 'A' + 'a')
	}
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä', 'å', 'Á', 'À', 'Â', 'Ã', 'Ä', 'Å':
		return 'a'
	case 'é', 'è', 'ê', 'ë', 'É', 'È', 'Ê', 'Ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï', 'Í', 'Ì', 'Î', 'Ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö', 'Ó', 'Ò', 'Ô', 'Õ', 'Ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü', 'Ú', 'Ù', 'Û', 'Ü':
		return 'u'
	case 'ç', 'Ç':
		return 'c'
	case 'ñ', 'Ñ':
		return 'n'
	case 'ý', 'ÿ', 'Ý':
		return 'y'
	}
	return 0
}
