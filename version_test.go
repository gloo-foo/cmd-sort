package command_test

import (
	"testing"

	command "github.com/gloo-foo/cmd-sort"
)

// -V with a digit run longer than the pad width must still compare by magnitude:
// a 21-digit number is larger than a 1-digit number.
func TestSort_VersionSortVeryLongNumber(t *testing.T) {
	big := "123456789012345678901" // 21 digits
	sortLines(t, big+"\n9\n", []string{"9", big}, command.SortVersionSort)
}
