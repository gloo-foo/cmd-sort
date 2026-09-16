package sort_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-sort"
)

func ExampleSort_numeric() {
	// echo "10\n2\n100\n20" | sort -n
	output, _ := testable.Test(
		command.Sort(command.SortNumeric),
		"10\n2\n100\n20",
	)
	fmt.Print(output)
	// Output:
	// 2
	// 10
	// 20
	// 100
}
