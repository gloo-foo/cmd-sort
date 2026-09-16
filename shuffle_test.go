package command

import (
	"slices"
	"testing"
)

// The -R branch promises two things that have nothing to do with randomness:
// the result is a PERMUTATION of the input (no line invented, dropped or
// duplicated), and the caller's slice is not mutated. Both are checkable only
// against a deterministic swap sequence, which is what the shuffle seam
// supplies — math/rand.Shuffle at a direct call site can be executed but never
// asserted, since any expectation would have to accept whatever order it
// happened to produce.
//
// These tests share the package-level seam, so they must not run t.Parallel
// against each other; each restores it through t.Cleanup.

// withShuffle substitutes a deterministic shuffle for the duration of a test.
func withShuffle(t *testing.T, stub func(int, func(int, int))) {
	t.Helper()
	original := shuffle
	shuffle = stub
	t.Cleanup(func() { shuffle = original })
}

// reverseAll is a shuffle stub that reverses the slice — a permutation every
// element takes part in, so a branch that dropped or duplicated a line cannot
// produce it.
func reverseAll(n int, swap func(i, j int)) {
	for i := range n / 2 {
		swap(i, n-1-i)
	}
}

// linesOf renders byte-slice lines as comparable strings.
func linesOf(lines [][]byte) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = string(line)
	}
	return out
}

// sortedLinesOf renders lines as strings in sorted order, so a comparison sees
// membership and multiplicity without regard to ordering.
func sortedLinesOf(lines [][]byte) []string {
	out := linesOf(lines)
	slices.Sort(out)
	return out
}

func TestArrangeRandomAppliesTheShuffleItIsGiven(t *testing.T) {
	withShuffle(t, reverseAll)

	input := [][]byte{[]byte("a"), []byte("b"), []byte("c"), []byte("d")}
	want := []string{"d", "c", "b", "a"}

	if got := linesOf(arrange(input, flags{randomEnabled: true})); !slices.Equal(got, want) {
		t.Fatalf("arrange(-R) = %q, want %q", got, want)
	}
}

// TestArrangeRandomLeavesTheCallersSliceUntouched pins arrange's documented
// promise to own a copy — the -R path returns early, so it has its own chance
// to violate it.
func TestArrangeRandomLeavesTheCallersSliceUntouched(t *testing.T) {
	withShuffle(t, reverseAll)

	input := [][]byte{[]byte("a"), []byte("b"), []byte("c")}
	before := linesOf(input)

	got := linesOf(arrange(input, flags{randomEnabled: true}))

	if slices.Equal(got, before) {
		t.Fatalf("the stub did not reorder anything (%q), so this test proves nothing", got)
	}
	if after := linesOf(input); !slices.Equal(after, before) {
		t.Fatalf("caller's slice mutated: %q, want %q", after, before)
	}
}

// TestArrangeRandomIsAPermutationOfItsInput asserts the property independently
// of WHICH order comes out, duplicates included.
func TestArrangeRandomIsAPermutationOfItsInput(t *testing.T) {
	withShuffle(t, func(n int, swap func(i, j int)) {
		for i := range n - 1 {
			swap(i, i+1) // rotate: touches every position
		}
	})

	input := [][]byte{[]byte("one"), []byte("two"), []byte("two"), []byte("three")}
	want := sortedLinesOf(input)

	if got := sortedLinesOf(arrange(input, flags{randomEnabled: true})); !slices.Equal(got, want) {
		t.Fatalf("arrange(-R) = %q, want a permutation of %q", got, want)
	}
}

// TestArrangeRandomSkipsSortingAndDeduping pins that -R takes the early return.
// The non-random path would de-duplicate these lines, so an unsorted, still
// duplicated result is what proves the branch was taken rather than merely
// producing a coincidentally similar answer.
func TestArrangeRandomSkipsSortingAndDeduping(t *testing.T) {
	withShuffle(t, func(int, func(int, int)) {}) // identity: isolate the branch, not the reorder

	input := [][]byte{[]byte("b"), []byte("a"), []byte("a")}
	want := []string{"b", "a", "a"}

	got := linesOf(arrange(input, flags{randomEnabled: true, uniqueEnabled: true}))
	if !slices.Equal(got, want) {
		t.Fatalf("arrange(-R -u) = %q, want %q — -R must return before dedupe/sort", got, want)
	}
}

func TestArrangeRandomOnEmptyInputYieldsEmpty(t *testing.T) {
	called := false
	withShuffle(t, func(n int, _ func(int, int)) {
		called = true
		if n != 0 {
			t.Fatalf("shuffle(%d), want shuffle(0) for empty input", n)
		}
	})

	got := arrange(nil, flags{randomEnabled: true})

	if !called {
		t.Fatal("the -R branch was not taken for empty input")
	}
	if got == nil {
		t.Fatal("arrange returned nil; it always allocates a result slice")
	}
	if len(got) != 0 {
		t.Fatalf("arrange(nil, -R) = %q, want empty", linesOf(got))
	}
}

// TestShuffleSeamDefaultsToTheStdlib guards the wiring itself. Every test above
// runs against a stub, so if the seam were left unbound or pointed somewhere
// else they would all still pass while the real -R flag panicked or silently
// did nothing.
func TestShuffleSeamDefaultsToTheStdlib(t *testing.T) {
	if shuffle == nil {
		t.Fatal("the shuffle seam is nil; it must default to math/rand.Shuffle")
	}

	input := [][]byte{[]byte("x"), []byte("y"), []byte("z")}
	want := sortedLinesOf(input)

	got := arrange(input, flags{randomEnabled: true})

	if have := sortedLinesOf(got); !slices.Equal(have, want) {
		t.Fatalf("real shuffle produced %q, want a permutation of %q", have, want)
	}
	if string(input[0]) != "x" {
		t.Fatalf("caller's slice mutated by the real shuffle: %q", linesOf(input))
	}
}
