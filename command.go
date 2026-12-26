// Package command provides sort, which sorts lines.
package command

import (
	"bytes"
	"math"
	"math/rand/v2"
	"slices"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// ErrField is the error of a run whose SortField or SortFieldEnd is below 1.
const ErrField gloo.Error = "sort: the field number is not positive"

// Sort sorts its input, as GNU sort does in the C locale.
//
//   - S1: Lines are compared by their keys. The key is the whole line, or the part
//     from SortField through SortFieldEnd. A missing field is an empty key.
//   - S2: With SortDelimiter, that text divides the fields. Without it, a field is
//     a run of blanks and the run of other bytes after it.
//   - S3: SortNumeric compares the number at the start of each key, with all its
//     digits. A key without a number counts as 0.
//   - S4: SortHumanNumeric compares first the sign and the suffix (K, M, G, T, P,
//     E, Z, Y, R, Q), and then the number.
//   - S5: SortMonthSort compares names of months. Another key comes before JAN.
//   - S6: SortVersionSort compares runs of digits as numbers, and names without
//     their file suffixes first.
//   - S7: SortRandom puts the keys in a random order. Lines with equal keys stay
//     together.
//   - S8: The last order option counts.
//   - S9: Whole lines are compared if keys are equal. With SortStableSort, those
//     lines keep their input order.
//   - S10: SortUnique outputs the first input line of each key.
//   - S11: SortReverse reverses the comparisons of S1 and S9.
//   - S12: SortField or SortFieldEnd below 1 fails with ErrField.
func Sort(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{shuffle: rand.Shuffle, field: 1, fieldEnd: math.MaxInt}, options...)
	if s.field < 1 || s.fieldEnd < 1 {
		return patterns.Fail[[]byte](ErrField.With(nil, "field", int(s.field), "end", int(s.fieldEnd)))
	}
	return patterns.Accumulate(func(lines [][]byte) ([][]byte, error) { return s.sorted(lines), nil })
}

// shuffle puts n elements in a random order, as [rand.Shuffle] does.
type shuffle func(n int, swap func(i, j int))

// entry is a line and its key.
type entry struct{ line, key []byte }

// sorted returns the output for lines.
func (s Settings) sorted(lines [][]byte) [][]byte {
	compareKeys, isRandom := s.order.compare()
	entries := make([]entry, len(lines))
	for i, line := range lines {
		entries[i] = entry{line: line, key: s.key(line)}
	}
	slices.SortStableFunc(entries, func(a, b entry) int { return s.compare(a, b, compareKeys) })
	groups := group(entries, compareKeys)
	if isRandom {
		s.shuffle(len(groups), func(i, j int) { groups[i], groups[j] = groups[j], groups[i] })
	}
	out := make([][]byte, 0, len(lines))
	for _, equal := range groups {
		if s.isUnique {
			equal = equal[:1]
		}
		for _, e := range equal {
			out = append(out, e.line)
		}
	}
	return out
}

// compare returns the order of two lines: negative if a is first.
func (s Settings) compare(a, b entry, compareKeys comparison) int {
	order := compareKeys(a.key, b.key)
	if order == 0 && !bool(s.isStable) && !bool(s.isUnique) {
		order = bytes.Compare(a.line, b.line)
	}
	if s.isReverse {
		return -order
	}
	return order
}

// group divides sorted entries into runs with equal keys.
func group(entries []entry, compareKeys comparison) [][]entry {
	var groups [][]entry
	start := 0
	for i := range entries {
		if i+1 == len(entries) || compareKeys(entries[i].key, entries[i+1].key) != 0 {
			groups = append(groups, entries[start:i+1])
			start = i + 1
		}
	}
	return groups
}
