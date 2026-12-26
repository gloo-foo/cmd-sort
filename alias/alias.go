// Package alias provides unprefixed names for sort command flags.
//
//	import sort "github.com/gloo-foo/cmd-sort/alias"
//	sort.Sort(sort.Reverse, sort.Numeric)
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-sort"
)

// Option is one setting of [Sort].
type Option = command.Option

// Sort sorts lines; see the command package for the flag set.
func Sort(options ...Option) gloo.Command[[]byte, []byte] { return command.Sort(options...) }

// Field is the first field of the key (-k flag).
type Field = command.SortField

// FieldEnd is the last field of the key (-k flag, after the comma).
type FieldEnd = command.SortFieldEnd

// Delimiter is the text between two fields (-t flag).
type Delimiter = command.SortDelimiter

// The orders. The last one counts.
const (
	Lexical      = command.SortLexical      // compare bytes (default)
	Numeric      = command.SortNumeric      // -n flag: compare numbers
	HumanNumeric = command.SortHumanNumeric // -h flag: compare sizes such as 2K
	MonthSort    = command.SortMonthSort    // -M flag: compare names of months
	VersionSort  = command.SortVersionSort  // -V flag: compare versions
	Random       = command.SortRandom       // -R flag: random order of the keys
)

// -r flag: reverse the order
const Reverse = command.SortReverse

// default: normal order
const NoReverse = command.SortNoReverse

// -u flag: one line for each key
const Unique = command.SortUnique

// default: output each line
const NoUnique = command.SortNoUnique

// -f flag: ignore case
const IgnoreCase = command.SortIgnoreCase

// default: case sensitive
const CaseSensitive = command.SortCaseSensitive

// -b flag: ignore leading blanks
const IgnoreLeadingBlanks = command.SortIgnoreLeadingBlanks

// default: compare blanks
const NoIgnoreLeadingBlanks = command.SortNoIgnoreLeadingBlanks

// -s flag: keep the input order of equal keys
const StableSort = command.SortStableSort

// default: compare whole lines if keys are equal
const NoStableSort = command.SortNoStableSort
