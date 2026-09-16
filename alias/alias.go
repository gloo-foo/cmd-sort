// Package alias provides unprefixed type aliases for sort command flags.
// This allows users to import and use shorter names:
//
//	import "github.com/gloo-foo/cmd-sort/alias"
//	sort.Sort(alias.Reverse, alias.Numeric)
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-sort"
)

// Sort returns a Command that sorts input lines, GNU sort style. It forwards
// to command.Sort.
func Sort(opts ...any) gloo.Command[[]byte, []byte] {
	return command.Sort(opts...)
}

// -k flag: field to sort on
type Field = command.SortField

// -t flag: field delimiter
type Delimiter = command.SortDelimiter

// common delimiters
const (
	DelimiterColon     = command.SortDelimiterColon
	DelimiterComma     = command.SortDelimiterComma
	DelimiterDash      = command.SortDelimiterDash
	DelimiterDot       = command.SortDelimiterDot
	DelimiterHash      = command.SortDelimiterHash
	DelimiterSemicolon = command.SortDelimiterSemicolon
	DelimiterSlash     = command.SortDelimiterSlash
	DelimiterSpace     = command.SortDelimiterSpace
	DelimiterTab       = command.SortDelimiterTab
)

// -r flag: reverse sort
const Reverse = command.SortReverse

// default: normal order
const NoReverse = command.SortNoReverse

// -n flag: numeric sort
const Numeric = command.SortNumeric

// default: lexicographic sort
const NoNumeric = command.SortNoNumeric

// -u flag: unique lines only
const Unique = command.SortUnique

// default: allow duplicates
const NoUnique = command.SortNoUnique

// -f flag: ignore case
const IgnoreCase = command.SortIgnoreCase

// default: case sensitive
const CaseSensitive = command.SortCaseSensitive

// -R flag: random sort
const Random = command.SortRandom

// default: deterministic
const NoRandom = command.SortNoRandom

// -b flag: ignore leading blanks
const IgnoreLeadingBlanks = command.SortIgnoreLeadingBlanks

// default: consider blanks
const NoIgnoreLeadingBlanks = command.SortNoIgnoreLeadingBlanks

// -V flag: version sort
const VersionSort = command.SortVersionSort

// default: no version sort
const NoVersionSort = command.SortNoVersionSort

// -h flag: human-numeric sort
const HumanNumeric = command.SortHumanNumeric

// default: no human-numeric
const NoHumanNumeric = command.SortNoHumanNumeric

// -M flag: month sort
const MonthSort = command.SortMonthSort

// default: no month sort
const NoMonthSort = command.SortNoMonthSort

// -s flag: stable sort
const StableSort = command.SortStableSort

// default: unstable sort
const NoStableSort = command.SortNoStableSort
