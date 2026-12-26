package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Sort]. The options are the orders, such as
// [SortNumeric], and [SortField], [SortFieldEnd], [SortDelimiter],
// [SortReverse], [SortUnique], [SortIgnoreCase], [SortIgnoreLeadingBlanks] and
// [SortStableSort].
type Option = gloo.Option[Settings]

// SortField is the first field of the key (-k N). Default: 1.
type SortField int

// SortFieldEnd is the last field of the key (-k N,M). Default: the last field of
// the line.
type SortFieldEnd int

// SortDelimiter is the text between two fields (-t). Without it, or if it is
// empty, a field starts with the blanks before it.
type SortDelimiter string

type sortOrder int

const (
	// SortLexical is the default: compare the bytes of the keys.
	SortLexical sortOrder = iota
	// SortNumeric compares the numbers at the start of the keys (-n).
	SortNumeric
	// SortHumanNumeric compares sizes such as 2K and 1M (-h).
	SortHumanNumeric
	// SortMonthSort compares the names of months (-M).
	SortMonthSort
	// SortVersionSort compares the versions in names, such as a-1.10 (-V).
	SortVersionSort
	// SortRandom puts the keys in a random order (-R).
	SortRandom
)

type sortReverseFlag bool

const (
	// SortReverse reverses the order (-r).
	SortReverse sortReverseFlag = true
	// SortNoReverse is the default: do not reverse the order.
	SortNoReverse sortReverseFlag = false
)

type sortUniqueFlag bool

const (
	// SortUnique outputs only the first of the lines with equal keys (-u).
	SortUnique sortUniqueFlag = true
	// SortNoUnique is the default: output each line.
	SortNoUnique sortUniqueFlag = false
)

type sortIgnoreCaseFlag bool

const (
	// SortIgnoreCase compares the letters a to z as A to Z (-f).
	SortIgnoreCase sortIgnoreCaseFlag = true
	// SortCaseSensitive is the default: compare the letters as they are.
	SortCaseSensitive sortIgnoreCaseFlag = false
)

type sortIgnoreLeadingBlanksFlag bool

const (
	// SortIgnoreLeadingBlanks drops the blanks at the start of a key (-b).
	SortIgnoreLeadingBlanks sortIgnoreLeadingBlanksFlag = true
	// SortNoIgnoreLeadingBlanks is the default: keep the blanks.
	SortNoIgnoreLeadingBlanks sortIgnoreLeadingBlanksFlag = false
)

type sortStableSortFlag bool

const (
	// SortStableSort keeps the input order of lines with equal keys (-s).
	SortStableSort sortStableSortFlag = true
	// SortNoStableSort is the default: compare whole lines if keys are equal.
	SortNoStableSort sortStableSortFlag = false
)

// Settings is what the options of one [Sort] call select.
type Settings struct {
	shuffle      shuffle
	delimiter    SortDelimiter
	field        SortField
	fieldEnd     SortFieldEnd
	order        sortOrder
	isReverse    sortReverseFlag
	isUnique     sortUniqueFlag
	isIgnoreCase sortIgnoreCaseFlag
	isTrimmed    sortIgnoreLeadingBlanksFlag
	isStable     sortStableSortFlag
}

// Configure sets the first field of the key.
func (v SortField) Configure(s Settings) Settings { s.field = v; return s }

// Configure sets the last field of the key.
func (v SortFieldEnd) Configure(s Settings) Settings { s.fieldEnd = v; return s }

// Configure sets the text between two fields.
func (v SortDelimiter) Configure(s Settings) Settings { s.delimiter = v; return s }

// Configure selects how keys are compared.
func (v sortOrder) Configure(s Settings) Settings { s.order = v; return s }

// Configure selects whether the order is reversed.
func (v sortReverseFlag) Configure(s Settings) Settings { s.isReverse = v; return s }

// Configure selects whether lines with equal keys are dropped.
func (v sortUniqueFlag) Configure(s Settings) Settings { s.isUnique = v; return s }

// Configure selects how letters are compared.
func (v sortIgnoreCaseFlag) Configure(s Settings) Settings { s.isIgnoreCase = v; return s }

// Configure selects whether blanks at the start of a key count.
func (v sortIgnoreLeadingBlanksFlag) Configure(s Settings) Settings { s.isTrimmed = v; return s }

// Configure selects the order of lines with equal keys.
func (v sortStableSortFlag) Configure(s Settings) Settings { s.isStable = v; return s }
