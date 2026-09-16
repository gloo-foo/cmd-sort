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

func assertSort(t *testing.T, input string, want []string, opts ...any) {
	t.Helper()
	got, err := testable.TestLines(sort.Sort(opts...), run.Input(input))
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
		sort.StableSort, sort.Field(1), sort.Delimiter(":"),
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

// Delimiter constants must each carry their literal separator. Sorting a
// two-field record on field 2 with each delimiter proves the constant's value.
func TestAlias_DelimiterConstants(t *testing.T) {
	cases := []struct {
		name string
		sep  sort.Delimiter
	}{
		{"colon", sort.DelimiterColon},
		{"comma", sort.DelimiterComma},
		{"dash", sort.DelimiterDash},
		{"dot", sort.DelimiterDot},
		{"hash", sort.DelimiterHash},
		{"semicolon", sort.DelimiterSemicolon},
		{"slash", sort.DelimiterSlash},
		{"space", sort.DelimiterSpace},
		{"tab", sort.DelimiterTab},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := string(c.sep)
			input := "x" + s + "3\n" + "y" + s + "1\n" + "z" + s + "2\n"
			want := []string{"y" + s + "1", "z" + s + "2", "x" + s + "3"}
			assertSort(t, input, want, sort.Field(2), c.sep)
		})
	}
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
		sort.NoReverse, sort.NoNumeric, sort.NoUnique, sort.CaseSensitive,
		sort.NoRandom, sort.NoIgnoreLeadingBlanks, sort.NoVersionSort,
		sort.NoHumanNumeric, sort.NoMonthSort, sort.NoStableSort,
	)
}
