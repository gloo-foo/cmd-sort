package alias_test

import (
	"slices"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	sort "github.com/gloo-foo/cmd-sort/alias"
)

// The alias package re-exports the constructor and flag constants under
// unprefixed names. A mis-wired re-export (say, Numeric bound to the disabled
// constant, or Sort bound to the wrong function) compiles cleanly, so only
// behavior can prove the wiring. Each test exercises one re-export and asserts
// the GNU sort output it must produce.

func assertSort(t *testing.T, input string, want []string, options ...sort.Option) {
	t.Helper()
	got, err := testable.TestLines(sort.Sort(options...), run.Input(input))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestAlias_DefaultLexical(t *testing.T) {
	assertSort(t, "c\na\nb\n", []string{"a", "b", "c"})
}

func TestAlias_Reverse(t *testing.T) {
	assertSort(t, "a\nb\nc\n", []string{"c", "b", "a"}, sort.Reverse)
}

func TestAlias_Numeric(t *testing.T) {
	// -n orders by magnitude (9 < 10 < 100), unlike the lexical default.
	assertSort(t, "10\n9\n100\n", []string{"9", "10", "100"}, sort.Numeric)
}

func TestAlias_Unique(t *testing.T) {
	assertSort(t, "a\nb\na\n", []string{"a", "b"}, sort.Unique)
}

func TestAlias_IgnoreCase(t *testing.T) {
	assertSort(t, "C\nB\na\n", []string{"a", "B", "C"}, sort.IgnoreCase)
}

func TestAlias_IgnoreLeadingBlanks(t *testing.T) {
	assertSort(t, "  c\n b\na\n", []string{"a", " b", "  c"}, sort.IgnoreLeadingBlanks)
}

func TestAlias_VersionSort(t *testing.T) {
	assertSort(t, "v1.10\nv1.2\nv1.9\n", []string{"v1.2", "v1.9", "v1.10"}, sort.VersionSort)
}

func TestAlias_HumanNumeric(t *testing.T) {
	assertSort(t, "1M\n2K\n3G\n", []string{"2K", "1M", "3G"}, sort.HumanNumeric)
}

func TestAlias_MonthSort(t *testing.T) {
	assertSort(t, "Mar\nJan\nFeb\n", []string{"Jan", "Feb", "Mar"}, sort.MonthSort)
}

func TestAlias_StableSort(t *testing.T) {
	assertSort(
		t,
		"b:2\na:3\nb:1\na:1\n",
		[]string{"a:3", "a:1", "b:2", "b:1"},
		sort.StableSort, sort.Field(1), sort.FieldEnd(1), sort.Delimiter(":"),
	)
}

func TestAlias_FieldWithDelimiter(t *testing.T) {
	assertSort(
		t,
		"x,3\ny,1\nz,2\n",
		[]string{"y,1", "z,2", "x,3"},
		sort.Field(2), sort.Delimiter(","),
	)
}

func TestAlias_FieldEnd(t *testing.T) {
	// -k 1,1: the second field does not count, so the input order stays.
	assertSort(t, "a 2\na 1\n", []string{"a 2", "a 1"}, sort.FieldEnd(1), sort.StableSort)
}

func TestAlias_LexicalReplacesAnOrder(t *testing.T) {
	assertSort(t, "9\n10\n", []string{"10", "9"}, sort.Numeric, sort.Lexical)
}

func TestAlias_Random(t *testing.T) {
	got, err := testable.TestLines(sort.Sort(sort.Random), "a\nb\nc\n")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a", "b", "c"}
	sorted := slices.Clone(got)
	slices.Sort(sorted)
	if !slices.Equal(sorted, want) {
		t.Fatalf("random output %q is not a permutation of %q", got, want)
	}
}

// The No* / CaseSensitive disabled constants must behave exactly like passing
// no flag at all: a plain lexical sort.
func TestAlias_DisabledFlagsMatchDefault(t *testing.T) {
	assertSort(
		t,
		"10\nB\na\n9\n",
		[]string{"10", "9", "B", "a"},
		sort.NoReverse, sort.NoUnique, sort.CaseSensitive,
		sort.NoIgnoreLeadingBlanks, sort.NoStableSort,
	)
}
