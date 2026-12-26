package command

import (
	"bytes"
	"cmp"
	"slices"
	"strings"
)

// comparison returns the order of two keys: negative if a is first, 0 if they
// are equal.
type comparison func(a, b []byte) int

// compare returns the comparison of the order, and whether the sorted keys get a
// random order.
func (v sortOrder) compare() (keys comparison, isRandom bool) {
	switch v {
	case SortNumeric:
		return func(a, b []byte) int { return parseDecimal(a).compare(parseDecimal(b)) }, false
	case SortHumanNumeric:
		return compareSizes, false
	case SortMonthSort:
		return func(a, b []byte) int { return cmp.Compare(month(a), month(b)) }, false
	case SortVersionSort:
		return compareVersions, false
	case SortRandom:
		return bytes.Compare, true
	case SortLexical:
	}
	return bytes.Compare, false
}

// compareSizes returns the order of two sizes such as 2K and 1M.
func compareSizes(a, b []byte) int {
	x, y := parseDecimal(a), parseDecimal(b)
	return cmp.Or(cmp.Compare(x.magnitude(), y.magnitude()), x.compare(y))
}

// decimal is the number at the start of a key. Its digits have no zeros that do
// not count.
type decimal struct {
	whole, fraction, rest []byte
	sign                  int
}

// parseDecimal returns the number at the start of key. Without a number, it
// returns 0.
func parseDecimal(key []byte) decimal {
	text, isNegative := bytes.CutPrefix(bytes.TrimLeft(key, blanks), []byte("-"))
	d := decimal{sign: 1}
	d.whole, d.rest = takeDigits(text)
	if after, hasFraction := bytes.CutPrefix(d.rest, []byte(".")); hasFraction {
		size := digits(after)
		d.fraction, d.rest = bytes.TrimRight(after[:size], "0"), after[size:]
	}
	switch {
	case len(d.whole)+len(d.fraction) == 0:
		d.sign = 0
	case isNegative:
		d.sign = -1
	}
	return d
}

// compare returns the order of two numbers.
func (d decimal) compare(other decimal) int {
	return cmp.Or(
		cmp.Compare(d.sign, other.sign),
		d.sign*cmp.Or(compareDigits(d.whole, other.whole), bytes.Compare(d.fraction, other.fraction)),
	)
}

// magnitude returns the place of the suffix after the number, with the sign of
// the number. It is 0 without a suffix.
func (d decimal) magnitude() int {
	if len(d.rest) == 0 {
		return 0
	}
	suffix := d.rest[0]
	if suffix == 'k' {
		suffix = 'K'
	}
	return d.sign * (strings.IndexByte("KMGTPEZYRQ", suffix) + 1)
}

// digits returns the number of digits at the start of text.
func digits(text []byte) int {
	size := slices.IndexFunc(text, func(c byte) bool { return !isDigit(character(c)) })
	if size < 0 {
		return len(text)
	}
	return size
}

// takeDigits returns the digits at the start of text without their leading
// zeros, and the text after them.
func takeDigits(text []byte) (number, rest []byte) {
	size := digits(text)
	return bytes.TrimLeft(text[:size], "0"), text[size:]
}

// compareDigits returns the order of two whole numbers without leading zeros.
func compareDigits(a, b []byte) int {
	return cmp.Or(cmp.Compare(len(a), len(b)), bytes.Compare(a, b))
}

// character is one byte of a key.
type character byte

// isDigit reports whether c is one of 0 to 9.
func isDigit(c character) bool { return '0' <= c && c <= '9' }

// month returns the number of the month that key starts with, or 0.
func month(key []byte) int {
	name := upper(bytes.TrimLeft(key, blanks))
	names := []string{"JAN", "FEB", "MAR", "APR", "MAY", "JUN", "JUL", "AUG", "SEP", "OCT", "NOV", "DEC"}
	return 1 + slices.IndexFunc(names, func(m string) bool { return bytes.HasPrefix(name, []byte(m)) })
}
