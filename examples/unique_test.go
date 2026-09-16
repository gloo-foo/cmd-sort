package sort_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-sort"
)

func ExampleSort_unique() {
	// echo "apple\nbanana\napple\ncherry\nbanana" | sort -u
	output, _ := testable.Test(
		command.Sort(command.SortUnique),
		"apple\nbanana\napple\ncherry\nbanana",
	)
	fmt.Print(output)
	// Output:
	// apple
	// banana
	// cherry
}
