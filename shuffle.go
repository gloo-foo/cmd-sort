package command

import "math/rand"

// shuffle is the seam over math/rand.Shuffle, used by arrange's -R branch.
//
// Go offers no way to make the stdlib call deterministic at a direct call site,
// so that branch could be executed but never asserted — any expectation would
// have to accept whatever order the shuffle happened to produce, which pins
// nothing. Binding it here lets a test supply a known permutation and check
// what the branch actually promises: every input line survives exactly once,
// and the caller's slice is left untouched.
//
// It is a package-level var, so tests that substitute it cannot run in parallel
// with each other and must restore it (see shuffle_test.go).
var shuffle = rand.Shuffle
