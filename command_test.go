package command_test

import (
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/assertion"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-sort"
)

// sortLines runs Sort with opts over input and asserts the exact output order.
func sortLines(t *testing.T, input string, want []string, opts ...any) {
	t.Helper()
	lines, err := testable.TestLines(command.Sort(opts...), run.Input(input))
	assertion.NoError(t, err)
	assertion.Lines(t, lines, want)
}

func TestSort_LexicalDefault(t *testing.T) {
	sortLines(t, "c\na\nb\n", []string{"a", "b", "c"})
}

// Values that are not sort options are left to the framework's positional
// classification and do not disturb the sort itself.
func TestSort_UnrecognizedOptionsLeftPositional(t *testing.T) {
	sortLines(t, "b\na\n", []string{"a", "b"}, "ignored")
}

// Lexical order is byte order: "10" sorts before "100" before "9".
func TestSort_LexicalBeatsNumericIntuition(t *testing.T) {
	sortLines(t, "9\n10\n100\n", []string{"10", "100", "9"})
}

func TestSort_Reverse(t *testing.T) {
	sortLines(t, "a\nb\nc\n", []string{"c", "b", "a"}, command.SortReverse)
}

// -n compares numeric magnitude, so 9 < 10 < 100 — the opposite of lexical.
func TestSort_Numeric(t *testing.T) {
	sortLines(t, "10\n9\n100\n2\n", []string{"2", "9", "10", "100"}, command.SortNumeric)
}

func TestSort_NumericReverse(t *testing.T) {
	sortLines(t, "1\n10\n2\n", []string{"10", "2", "1"}, command.SortNumeric, command.SortReverse)
}

// Non-numeric keys under -n fall back to lexical order.
func TestSort_NumericNonNumericFallsBackToLexical(t *testing.T) {
	sortLines(t, "banana\napple\ncherry\n", []string{"apple", "banana", "cherry"}, command.SortNumeric)
}

func TestSort_Unique(t *testing.T) {
	sortLines(t, "a\nb\na\nc\nb\n", []string{"a", "b", "c"}, command.SortUnique)
}

// -u with -f de-duplicates case-insensitively: "A" and "a" share a key.
func TestSort_UniqueFoldsCase(t *testing.T) {
	sortLines(t, "A\na\nB\n", []string{"A", "B"}, command.SortUnique, command.SortIgnoreCase)
}

// -f folds case: "a" sorts next to "A", so the order is a/A, B, c/C.
func TestSort_IgnoreCase(t *testing.T) {
	sortLines(t, "C\nB\na\n", []string{"a", "B", "C"}, command.SortIgnoreCase)
}

func TestSort_IgnoreLeadingBlanks(t *testing.T) {
	sortLines(t, "  c\n b\na\n", []string{"a", " b", "  c"}, command.SortIgnoreLeadingBlanks)
}

// -k sorts on the chosen field; field 2 of "x,3"/"y,1"/"z,2" is 3/1/2.
func TestSort_Field(t *testing.T) {
	sortLines(
		t,
		"x,3\ny,1\nz,2\n",
		[]string{"y,1", "z,2", "x,3"},
		command.SortField(2), command.SortDelimiter(","),
	)
}

// A field index past the last field falls back to comparing the whole line.
func TestSort_FieldOutOfRangeUsesWholeLine(t *testing.T) {
	sortLines(
		t,
		"b\na\nc\n",
		[]string{"a", "b", "c"},
		command.SortField(5), command.SortDelimiter(","),
	)
}

func TestSort_StableSort(t *testing.T) {
	// Stable sort by field 1 keeps equal keys in input order: the two "a" rows
	// stay a:3 before a:1, and the two "b" rows stay b:2 before b:1.
	sortLines(
		t,
		"b:2\na:3\nb:1\na:1\n",
		[]string{"a:3", "a:1", "b:2", "b:1"},
		command.SortStableSort, command.SortField(1), command.SortDelimiter(":"),
	)
}

// -V orders version strings naturally: v1.2 < v1.9 < v1.10.
func TestSort_VersionSort(t *testing.T) {
	sortLines(t, "v1.10\nv1.2\nv1.9\n", []string{"v1.2", "v1.9", "v1.10"}, command.SortVersionSort)
}

// -V tie-breaks equal numeric prefixes by suffix length, e.g. 1 < 1a.
func TestSort_VersionSortPrefixTie(t *testing.T) {
	sortLines(t, "1a\n1\n", []string{"1", "1a"}, command.SortVersionSort)
}

// -h scales SI suffixes: 500 < 2K < 1M < 3G.
func TestSort_HumanNumeric(t *testing.T) {
	sortLines(t, "1M\n2K\n3G\n500\n", []string{"500", "2K", "1M", "3G"}, command.SortHumanNumeric)
}

// Non-size keys under -h fall back to lexical order.
func TestSort_HumanNumericNonSizeFallsBackToLexical(t *testing.T) {
	sortLines(t, "bb\naa\n", []string{"aa", "bb"}, command.SortHumanNumeric)
}

// -M orders by calendar month, independent of alphabetical order.
func TestSort_MonthSort(t *testing.T) {
	sortLines(t, "Mar\nJan\nDec\nFeb\n", []string{"Jan", "Feb", "Mar", "Dec"}, command.SortMonthSort)
}

// Unknown months share rank 0 and fall back to lexical order, before January.
func TestSort_MonthSortUnknownSortsFirst(t *testing.T) {
	sortLines(t, "Jan\nzzz\naaa\n", []string{"aaa", "zzz", "Jan"}, command.SortMonthSort)
}

func TestSort_EmptyInput(t *testing.T) {
	lines, err := testable.TestLines(command.Sort(), "")
	assertion.NoError(t, err)
	assertion.Empty(t, lines)
}

func TestSort_SingleLine(t *testing.T) {
	sortLines(t, "only\n", []string{"only"})
}

// -R shuffles rather than orders: every input line survives exactly once.
func TestSort_RandomPreservesAllLines(t *testing.T) {
	lines, err := testable.TestLines(command.Sort(command.SortRandom), "a\nb\nc\n")
	assertion.NoError(t, err)
	assertion.Count(t, lines, 3)
	assertion.Contains(t, lines, "a", "b", "c")
}
