package sort_test

import (
	"fmt"

	"github.com/gloo-foo/testable"

	command "github.com/gloo-foo/cmd-sort"
)

func ExampleSort_basic() {
	// echo "cherry\napple\nbanana" | sort
	output, _ := testable.Test(
		command.Sort(),
		"cherry\napple\nbanana",
	)
	fmt.Print(output)
	// Output:
	// apple
	// banana
	// cherry
}
