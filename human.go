package command

import (
	"bytes"
	"strconv"
)

// siSuffixes maps GNU -h size suffixes to their power-of-1024 multipliers,
// ordered so the index doubles as the exponent.
var siSuffixes = []byte{'K', 'M', 'G', 'T', 'P', 'E'}

// humanLess compares human-readable sizes like 2K < 1M (-h), falling back to
// lexical order when either key is not a size.
func humanLess(a, b []byte) bool {
	va, oka := parseHuman(a)
	vb, okb := parseHuman(b)
	if oka && okb {
		return va < vb
	}
	return lexicalLess(a, b)
}

// parseHuman parses a number with an optional SI suffix into its scaled value.
func parseHuman(key []byte) (float64, bool) {
	digits, scale := splitSuffix(bytes.TrimSpace(key))
	n, err := strconv.ParseFloat(string(digits), 64)
	if err != nil {
		return 0, false
	}
	return n * scale, true
}

// splitSuffix separates a trailing SI suffix from the numeric part and returns
// the numeric bytes plus the suffix multiplier (1 when absent).
func splitSuffix(key []byte) ([]byte, float64) {
	if len(key) == 0 {
		return key, 1
	}
	exp := bytes.IndexByte(siSuffixes, key[len(key)-1])
	if exp < 0 {
		return key, 1
	}
	return key[:len(key)-1], pow1024(siExponent(exp + 1))
}

// siExponent is the power of 1024 an SI size suffix scales its number by:
// K is 1, M is 2, and so on up the siSuffixes table.
type siExponent int

// pow1024 returns 1024 raised to exp.
func pow1024(exp siExponent) float64 {
	scale := 1.0
	for range int(exp) {
		scale *= 1024
	}
	return scale
}
