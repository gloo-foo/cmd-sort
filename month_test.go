package command_test

import (
	"testing"

	command "github.com/gloo-foo/cmd-sort"
)

// -M with full month names: only the first three letters select the month, so
// "January" ranks as Jan and sorts before "February" (Feb) and "March" (Mar).
func TestSort_MonthSortFullNames(t *testing.T) {
	sortLines(
		t,
		"March\nJanuary\nFebruary\n",
		[]string{"January", "February", "March"},
		command.SortMonthSort,
	)
}
