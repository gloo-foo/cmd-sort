package command_test

import (
	"testing"

	command "github.com/gloo-foo/cmd-sort"
)

// -h on an empty key: the blank line parses as no size and falls back to
// lexical, so it sorts before "5". This exercises the empty-key suffix guard.
func TestSort_HumanNumericEmptyKey(t *testing.T) {
	sortLines(t, "5\n\n", []string{"", "5"}, command.SortHumanNumeric)
}
