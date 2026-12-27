package command_test

import (
	"errors"
	"slices"
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-sort"
)

func TestSort(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "S1 whole lines", input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "\nB 2\na 10\na 9\nb 2\nc\n"},
		{name: "S1 from a field", options: []command.Option{command.SortField(2)}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "\nc\na 10\nB 2\nb 2\na 9\n"},
		{name: "S1 one field", options: []command.Option{command.SortField(1), command.SortFieldEnd(1)}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "\nB 2\na 10\na 9\nb 2\nc\n"},
		{name: "S1 two fields", options: []command.Option{command.SortField(1), command.SortFieldEnd(2), command.SortStableSort}, input: "a b 2\na b 1\na a 3\n", want: "a a 3\na b 2\na b 1\n"},
		{name: "S1 an empty field before a delimiter", options: []command.Option{command.SortField(2), command.SortFieldEnd(2), command.SortDelimiter(","), command.SortStableSort}, input: "a,,\nb,\n", want: "a,,\nb,\n"},
		{name: "S1 one middle field", options: []command.Option{command.SortField(2), command.SortFieldEnd(2), command.SortDelimiter(","), command.SortStableSort}, input: "x,2,b\ny,10,a\nz\nw,2,a\nv,,c\nu,2\n", want: "z\nv,,c\ny,10,a\nx,2,b\nw,2,a\nu,2\n"},
		{name: "S1 a missing field", options: []command.Option{command.SortField(3), command.SortStableSort}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "b 2\na 10\n\nB 2\nc\na 9\n"},
		{name: "S1 the end before the start", options: []command.Option{command.SortField(2), command.SortFieldEnd(1), command.SortStableSort}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "b 2\na 10\n\nB 2\nc\na 9\n"},
		{name: "S1 through a missing field", options: []command.Option{command.SortField(2), command.SortFieldEnd(5), command.SortDelimiter(","), command.SortStableSort}, input: "a,1,\nb,1\nc,1,,\n", want: "b,1\na,1,\nc,1,,\n"},
		{name: "S1 a far field", options: []command.Option{command.SortField(1 << 60), command.SortStableSort}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "b 2\na 10\n\nB 2\nc\na 9\n"},
		{name: "S2 a delimiter", options: []command.Option{command.SortField(2), command.SortDelimiter(",")}, input: "x,2,b\ny,10,a\nz\nw,2,a\nv,,c\nu,2\n", want: "z\nv,,c\ny,10,a\nu,2\nw,2,a\nx,2,b\n"},
		{name: "S2 blanks are part of the next field", options: []command.Option{command.SortField(2), command.SortStableSort}, input: "a  b\na c\na\tb\n x y\n", want: "a\tb\na  b\na c\n x y\n"},
		{name: "S2 the last field ends before a blank", options: []command.Option{command.SortField(1), command.SortFieldEnd(1), command.SortStableSort}, input: "ab z\na z\na y\n a q\n", want: " a q\na z\na y\nab z\n"},
		{name: "S2 an empty delimiter", options: []command.Option{command.SortField(2), command.SortDelimiter("")}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "\nc\na 10\nB 2\nb 2\na 9\n"},
		{name: "S3 numbers", options: []command.Option{command.SortNumeric}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "-10\n-1.5\n-1\n+3\n--1\n-0\n0\nx\n00.49\n.5\n0.50\n1.\n1e3\n 2\n9\n10\n12345678901234567890\n12345678901234567891\n"},
		{name: "S3 equal numbers", options: []command.Option{command.SortNumeric, command.SortStableSort}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "-10\n-1.5\n-1\n-0\n0\n+3\n--1\nx\n00.49\n.5\n0.50\n1e3\n1.\n 2\n9\n10\n12345678901234567890\n12345678901234567891\n"},
		{name: "S3 a number in a field", options: []command.Option{command.SortField(2), command.SortNumeric}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "\nc\nB 2\nb 2\na 9\na 10\n"},
		{name: "S4 sizes", options: []command.Option{command.SortHumanNumeric, command.SortStableSort}, input: "1K\n1025\n1k\n-1K\n-1M\n-2\n0G\n1M\n2Ki\n1.5G\n1m\n1Q\n1R\n1Y\n1Z\n1E\n1P\n1T\n 3K\n9\nx\n", want: "-1M\n-1K\n-2\n0G\nx\n1m\n9\n1025\n1K\n1k\n2Ki\n 3K\n1M\n1.5G\n1T\n1P\n1E\n1Z\n1Y\n1R\n1Q\n"},
		{name: "S5 months", options: []command.Option{command.SortMonthSort, command.SortStableSort}, input: "mar\nJanuary\n feb\nxyz\nDEC\nja\n\nnov\nOct\nsep\naug\njul\njun\nmay\napr\n", want: "xyz\nja\n\nJanuary\n feb\nmar\napr\nmay\njun\njul\naug\nsep\nOct\nnov\nDEC\n"},
		{name: "S6 versions", options: []command.Option{command.SortVersionSort, command.SortStableSort}, input: "a1b\n.z\n.a-\na.b~\na-1.10\na-1.9\na-1.9.tar.gz\na-1.10.tar.gz\na1\na01\na\na~\nab\na_\n\n.\n..\n.x\n1.0~rc1\n1.0\n1.0.1\na.b.c\na.b\na.1\na.b1\na.b-\n10\n9\n", want: "\n.\n..\n.a-\n.x\n.z\n1.0~rc1\n1.0\n1.0.1\n9\n10\na~\na\na.b~\na.b\na.b1\na.b.c\na1\na01\na1b\nab\na-1.9\na-1.9.tar.gz\na-1.10\na-1.10.tar.gz\na.1\na.b-\na_\n"},
		{name: "S6 versions with equal numbers", options: []command.Option{command.SortVersionSort}, input: "a1\na01\na001\n", want: "a001\na01\na1\n"},
		{name: "S6 letters before other characters", options: []command.Option{command.SortVersionSort}, input: "x-\nx[\nxz\nxa\nxZ\nxA\n", want: "xA\nxZ\nxa\nxz\nx-\nx[\n"},
		{name: "S6 one more character", options: []command.Option{command.SortVersionSort, command.SortUnique}, input: "1x\n1\n1x\n", want: "1\n1x\n"},
		{name: "S8 the last order", options: []command.Option{command.SortMonthSort, command.SortVersionSort, command.SortNumeric}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "-10\n-1.5\n-1\n+3\n--1\n-0\n0\nx\n00.49\n.5\n0.50\n1.\n1e3\n 2\n9\n10\n12345678901234567890\n12345678901234567891\n"},
		{name: "S8 the default order", options: []command.Option{command.SortNumeric, command.SortLexical}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: " 2\n+3\n--1\n-0\n-1\n-1.5\n-10\n.5\n0\n0.50\n00.49\n1.\n10\n12345678901234567890\n12345678901234567891\n1e3\n9\nx\n"},
		{name: "S9 whole lines for equal keys", options: []command.Option{command.SortField(2), command.SortFieldEnd(2), command.SortDelimiter(",")}, input: "x,2,b\ny,10,a\nz\nw,2,a\nv,,c\nu,2\n", want: "v,,c\nz\ny,10,a\nu,2\nw,2,a\nx,2,b\n"},
		{name: "S9 the default", options: []command.Option{command.SortNumeric, command.SortStableSort, command.SortNoStableSort}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "-10\n-1.5\n-1\n+3\n--1\n-0\n0\nx\n00.49\n.5\n0.50\n1.\n1e3\n 2\n9\n10\n12345678901234567890\n12345678901234567891\n"},
		{name: "S10 unique lines", options: []command.Option{command.SortUnique}, input: "b\na\nb\na\n", want: "a\nb\n"},
		{name: "S10 the first line of a key", options: []command.Option{command.SortUnique, command.SortField(2), command.SortFieldEnd(2), command.SortDelimiter(",")}, input: "x,2,b\ny,10,a\nz\nw,2,a\nv,,c\nu,2\n", want: "z\ny,10,a\nx,2,b\n"},
		{name: "S10 unique numbers", options: []command.Option{command.SortUnique, command.SortNumeric}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "-10\n-1.5\n-1\n-0\n00.49\n.5\n1e3\n 2\n9\n10\n12345678901234567890\n12345678901234567891\n"},
		{name: "S10 the default", options: []command.Option{command.SortUnique, command.SortNoUnique}, input: "b\na\nb\na\n", want: "a\na\nb\nb\n"},
		{name: "S10 unique in reverse", options: []command.Option{command.SortUnique, command.SortReverse, command.SortNumeric}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "12345678901234567891\n12345678901234567890\n10\n9\n 2\n1e3\n.5\n00.49\n-0\n-1\n-1.5\n-10\n"},
		{name: "S11 reverse", options: []command.Option{command.SortReverse}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "c\nb 2\na 9\na 10\nB 2\n\n"},
		{name: "S11 reverse with equal keys", options: []command.Option{command.SortReverse, command.SortNumeric}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "12345678901234567891\n12345678901234567890\n10\n9\n 2\n1e3\n1.\n0.50\n.5\n00.49\nx\n0\n-0\n--1\n+3\n-1\n-1.5\n-10\n"},
		{name: "S11 reverse and stable", options: []command.Option{command.SortReverse, command.SortNumeric, command.SortStableSort}, input: ".5\n0.50\n-0\n0\n+3\n 2\n1e3\n1.\n00.49\n--1\n-1\n-1.5\n-10\nx\n12345678901234567891\n12345678901234567890\n10\n9\n", want: "12345678901234567891\n12345678901234567890\n10\n9\n 2\n1e3\n1.\n.5\n0.50\n00.49\n-0\n0\n+3\n--1\nx\n-1\n-1.5\n-10\n"},
		{name: "S11 the default", options: []command.Option{command.SortReverse, command.SortNoReverse}, input: "b 2\na 10\n\nB 2\nc\na 9\n", want: "\nB 2\na 10\na 9\nb 2\nc\n"},
		{name: "S1 ignore case", options: []command.Option{command.SortIgnoreCase}, input: "b\nB\na\nC\n_\nc\nz\nZ\n{\n@\n", want: "@\na\nB\nb\nC\nc\nZ\nz\n_\n{\n"},
		{name: "S1 ignore case and unique", options: []command.Option{command.SortIgnoreCase, command.SortUnique}, input: "b\nB\na\n_\nz\nZ\n", want: "a\nb\nz\n_\n"},
		{name: "S1 case sensitive", options: []command.Option{command.SortIgnoreCase, command.SortCaseSensitive}, input: "b\nB\na\n", want: "B\na\nb\n"},
		{name: "S1 ignore blanks", options: []command.Option{command.SortIgnoreLeadingBlanks, command.SortStableSort}, input: "  b\n\ta\nb\n a\n", want: "\ta\n a\n  b\nb\n"},
		{name: "S1 ignore blanks of a field", options: []command.Option{command.SortIgnoreLeadingBlanks, command.SortField(2), command.SortStableSort}, input: "x   b\nx a\nx\t\tc\n", want: "x a\nx   b\nx\t\tc\n"},
		{name: "S1 keep blanks", options: []command.Option{command.SortIgnoreLeadingBlanks, command.SortNoIgnoreLeadingBlanks}, input: "  b\na\n", want: "  b\na\n"},
		{name: "S12 the field 0", options: []command.Option{command.SortField(0)}, input: "b 2\na 10\n\nB 2\nc\na 9\n", wantErr: command.ErrField},
		{name: "S12 the last field 0", options: []command.Option{command.SortFieldEnd(0)}, input: "b 2\na 10\n\nB 2\nc\na 9\n", wantErr: command.ErrField},
		{name: "no input"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Sort(tt.options...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestSortRandom(t *testing.T) {
	const input = "b 1\na 2\nB 3\nc 4\nb 5\n"
	for _, tt := range []struct {
		name    string
		orders  []string
		options []command.Option
	}{
		{
			name: "S7 equal keys stay together",
			orders: []string{
				"a 2\nB 3\nb 1\nb 5\nc 4\n", "a 2\nc 4\nB 3\nb 1\nb 5\n", "B 3\nb 1\nb 5\na 2\nc 4\n",
				"B 3\nb 1\nb 5\nc 4\na 2\n", "c 4\na 2\nB 3\nb 1\nb 5\n", "c 4\nB 3\nb 1\nb 5\na 2\n",
			},
		},
		{
			name:    "S7 with one line of each key",
			options: []command.Option{command.SortUnique},
			orders: []string{
				"a 2\nb 1\nc 4\n", "a 2\nc 4\nb 1\n", "b 1\na 2\nc 4\n",
				"b 1\nc 4\na 2\n", "c 4\na 2\nb 1\n", "c 4\nb 1\na 2\n",
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			options := slices.Concat(
				tt.options,
				[]command.Option{command.SortRandom, command.SortFieldEnd(1), command.SortIgnoreCase},
			)
			counts := map[string]int{}
			for range 1200 {
				got, err := testable.Test(command.Sort(options...), input)
				if err != nil {
					t.Fatal(err)
				}
				counts[got]++
			}
			for _, order := range tt.orders {
				if counts[order] < 100 {
					t.Errorf("the order %q came %d times in 1200 runs, want about 200", order, counts[order])
				}
				delete(counts, order)
			}
			if len(counts) != 0 {
				t.Errorf("got other orders: %v", counts)
			}
		})
	}
}

func TestSortLeavesTheInputUnchanged(t *testing.T) {
	lines := [][]byte{[]byte("b"), []byte("a")}
	source := gloo.SliceSource(lines).Stream(t.Context())
	sorted, err := gloo.Collect(t.Context(), command.Sort(command.SortIgnoreCase).Execute(t.Context(), source))
	if err != nil || len(sorted) != 2 || string(sorted[0]) != "a" || string(lines[0]) != "b" {
		t.Errorf("got %q, %v, and the input is %q", sorted, err, lines)
	}
}
