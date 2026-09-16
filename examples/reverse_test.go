package sort_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-sort"
)

func ExampleSort_reverse() {
	// echo "apple\nbanana\ncherry" | sort -r
	output, _ := testable.Test(
		command.Sort(command.SortReverse),
		"apple\nbanana\ncherry",
	)
	fmt.Print(output)
	// Output:
	// cherry
	// banana
	// apple
}
