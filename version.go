package command

import (
	"bytes"
	"cmp"
)

// compareVersions returns the order of two names. An empty name is first, then
// ".", "..", the other names that start with a dot, and all other names. Names
// are compared without their file suffixes first.
func compareVersions(a, b []byte) int {
	return cmp.Or(
		cmp.Compare(nameRank(a), nameRank(b)),
		compareParts(withoutSuffixes(a), withoutSuffixes(b)),
		compareParts(a, b),
	)
}

// nameRank returns the place of the kind of name.
func nameRank(name []byte) int {
	switch {
	case len(name) == 0:
		return 0
	case string(name) == ".":
		return 1
	case string(name) == "..":
		return 2
	case name[0] == '.':
		return 3
	}
	return 4
}

// withoutSuffixes returns name without the file suffixes at its end, such as
// ".tar.gz". A suffix is a dot, a letter or "~", and letters, digits or "~".
func withoutSuffixes(name []byte) []byte {
	for {
		dot := bytes.LastIndexByte(name, '.')
		if dot < 1 || !isSuffix(name[dot+1:]) {
			return name
		}
		name = name[:dot]
	}
}

// isSuffix reports whether text can follow the dot of a file suffix.
func isSuffix(text []byte) bool {
	if len(text) == 0 || isDigit(character(text[0])) {
		return false
	}
	for _, c := range text {
		if c != '~' && !isLetter(character(c)) && !isDigit(character(c)) {
			return false
		}
	}
	return true
}

// isLetter reports whether c is a letter of ASCII.
func isLetter(c character) bool { return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

// compareParts compares the runs of other bytes and the runs of digits of two
// names in turn.
func compareParts(a, b []byte) int {
	for len(a) > 0 || len(b) > 0 {
		if order := compareText(a, b); order != 0 {
			return order
		}
		numberA, restA := takeDigits(a[nonDigits(a):])
		numberB, restB := takeDigits(b[nonDigits(b):])
		if order := compareDigits(numberA, numberB); order != 0 {
			return order
		}
		a, b = restA, restB
	}
	return 0
}

// nonDigits returns the number of bytes before the first digit of text.
func nonDigits(text []byte) int {
	size := bytes.IndexAny(text, "0123456789")
	if size < 0 {
		return len(text)
	}
	return size
}

// compareText compares two names by the ranks of the bytes before their digits.
func compareText(a, b []byte) int {
	for i := range max(nonDigits(a), nonDigits(b)) {
		if order := cmp.Compare(rank(a[min(i, len(a)):]), rank(b[min(i, len(b)):])); order != 0 {
			return order
		}
	}
	return 0
}

// rank returns the place of the first byte of text: "~", then a digit or the end
// of the text, then letters, then all other bytes.
func rank(text []byte) int {
	if nonDigits(text) == 0 {
		return 0
	}
	switch c := character(text[0]); {
	case c == '~':
		return -1
	case isLetter(c):
		return int(c)
	default:
		return int(c) + 256
	}
}
