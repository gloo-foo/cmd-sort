package command

import (
	"bytes"
	"slices"
)

// blanks are the bytes between two fields without a SortDelimiter.
const blanks = " \t"

// key returns the part of line that is compared.
func (s Settings) key(line []byte) []byte {
	key := s.fields(line)
	if s.isTrimmed {
		key = bytes.TrimLeft(key, blanks)
	}
	if s.isIgnoreCase {
		key = upper(key)
	}
	return key
}

// fields returns the text of line from the first through the last field of the
// key.
func (s Settings) fields(line []byte) []byte {
	if int(s.fieldEnd) < int(s.field) {
		return nil
	}
	for n := SortField(1); n < s.field && len(line) > 0; n++ {
		_, line = s.cut(line)
	}
	rest := line
	for n := int(s.field); len(rest) > 0; n++ {
		field, after := s.cut(rest)
		if n == int(s.fieldEnd) {
			return line[:len(line)-len(rest)+len(field)]
		}
		rest = after
	}
	return line
}

// cut returns the first field of text, and the text after it.
func (s Settings) cut(text []byte) (field, rest []byte) {
	if s.delimiter != "" {
		field, rest, _ = bytes.Cut(text, []byte(s.delimiter))
		return field, rest
	}
	start := len(text) - len(bytes.TrimLeft(text, blanks))
	size := bytes.IndexAny(text[start:], blanks)
	if size < 0 {
		return text, nil
	}
	return text[:start+size], text[start+size:]
}

// upper returns a copy of text with the letters a to z as A to Z.
func upper(text []byte) []byte {
	text = slices.Clone(text)
	for i, c := range text {
		if 'a' <= c && c <= 'z' {
			text[i] = c - 'a' + 'A'
		}
	}
	return text
}
