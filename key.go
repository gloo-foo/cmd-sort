package command

import "bytes"

// keyFunc returns a transform that extracts the comparison key from a line,
// applying -k field selection, -b leading-blank trimming, and -f case folding
// in GNU sort order.
func keyFunc(f flags) func(line []byte) []byte {
	return func(line []byte) []byte {
		return fold(trimBlanks(field(line, f), f), f)
	}
}

// field returns the -k field of line, or the whole line when -k is unset or
// out of range.
func field(line []byte, f flags) []byte {
	if f.field <= 0 {
		return line
	}
	fields := bytes.Split(line, f.delimiter)
	idx := int(f.field) - 1
	if idx >= len(fields) {
		return line
	}
	return fields[idx]
}

// trimBlanks removes leading spaces and tabs when -b is set.
func trimBlanks(key []byte, f flags) []byte {
	if !bool(f.ignoreLeadingBlanksEnabled) {
		return key
	}
	return bytes.TrimLeft(key, " \t")
}

// fold lowercases the key when -f is set.
func fold(key []byte, f flags) []byte {
	if !bool(f.ignoreCaseEnabled) {
		return key
	}
	return bytes.ToLower(key)
}
