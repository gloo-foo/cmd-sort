package command

type (
	SortField     int
	SortDelimiter string
)

const (
	SortDelimiterColon     SortDelimiter = ":"
	SortDelimiterComma     SortDelimiter = ","
	SortDelimiterDash      SortDelimiter = "-"
	SortDelimiterDot       SortDelimiter = "."
	SortDelimiterHash      SortDelimiter = "#"
	SortDelimiterSemicolon SortDelimiter = ";"
	SortDelimiterSlash     SortDelimiter = "/"
	SortDelimiterSpace     SortDelimiter = " "
	SortDelimiterTab       SortDelimiter = "\t"
)

type sortReverseFlag bool

const (
	SortReverse   sortReverseFlag = true
	SortNoReverse sortReverseFlag = false
)

type sortNumericFlag bool

const (
	SortNumeric   sortNumericFlag = true
	SortNoNumeric sortNumericFlag = false
)

type sortUniqueFlag bool

const (
	SortUnique   sortUniqueFlag = true
	SortNoUnique sortUniqueFlag = false
)

type sortIgnoreCaseFlag bool

const (
	SortIgnoreCase    sortIgnoreCaseFlag = true
	SortCaseSensitive sortIgnoreCaseFlag = false
)

type sortRandomFlag bool

const (
	SortRandom   sortRandomFlag = true
	SortNoRandom sortRandomFlag = false
)

type sortIgnoreLeadingBlanksFlag bool

const (
	SortIgnoreLeadingBlanks   sortIgnoreLeadingBlanksFlag = true
	SortNoIgnoreLeadingBlanks sortIgnoreLeadingBlanksFlag = false
)

type sortVersionSortFlag bool

const (
	SortVersionSort   sortVersionSortFlag = true
	SortNoVersionSort sortVersionSortFlag = false
)

type sortHumanNumericFlag bool

const (
	SortHumanNumeric   sortHumanNumericFlag = true
	SortNoHumanNumeric sortHumanNumericFlag = false
)

type sortMonthSortFlag bool

const (
	SortMonthSort   sortMonthSortFlag = true
	SortNoMonthSort sortMonthSortFlag = false
)

type sortStableSortFlag bool

const (
	SortStableSort   sortStableSortFlag = true
	SortNoStableSort sortStableSortFlag = false
)

type flags struct {
	delimiter                  []byte
	field                      SortField
	reverseEnabled             sortReverseFlag
	numericEnabled             sortNumericFlag
	uniqueEnabled              sortUniqueFlag
	ignoreCaseEnabled          sortIgnoreCaseFlag
	randomEnabled              sortRandomFlag
	ignoreLeadingBlanksEnabled sortIgnoreLeadingBlanksFlag
	versionSortEnabled         sortVersionSortFlag
	humanNumericEnabled        sortHumanNumericFlag
	monthSortEnabled           sortMonthSortFlag
	stableSortEnabled          sortStableSortFlag
}

// sortOption is implemented by every recognized sort option value; apply folds
// the option into a flags value and returns the updated copy.
type sortOption interface {
	apply(f flags) flags
}

// with folds one option value into f, returning the updated flags and whether
// the value was a recognized sort option. Unrecognized values are left for
// positional classification by the framework.
func (f flags) with(o any) (flags, bool) {
	opt, isOption := o.(sortOption)
	if !isOption {
		return f, false
	}
	return opt.apply(f), true
}

func (v SortField) apply(f flags) flags {
	f.field = v
	return f
}

func (v SortDelimiter) apply(f flags) flags {
	f.delimiter = []byte(v)
	return f
}

func (v sortReverseFlag) apply(f flags) flags {
	f.reverseEnabled = v
	return f
}

func (v sortNumericFlag) apply(f flags) flags {
	f.numericEnabled = v
	return f
}

func (v sortUniqueFlag) apply(f flags) flags {
	f.uniqueEnabled = v
	return f
}

func (v sortIgnoreCaseFlag) apply(f flags) flags {
	f.ignoreCaseEnabled = v
	return f
}

func (v sortRandomFlag) apply(f flags) flags {
	f.randomEnabled = v
	return f
}

func (v sortIgnoreLeadingBlanksFlag) apply(f flags) flags {
	f.ignoreLeadingBlanksEnabled = v
	return f
}

func (v sortVersionSortFlag) apply(f flags) flags {
	f.versionSortEnabled = v
	return f
}

func (v sortHumanNumericFlag) apply(f flags) flags {
	f.humanNumericEnabled = v
	return f
}

func (v sortMonthSortFlag) apply(f flags) flags {
	f.monthSortEnabled = v
	return f
}

func (v sortStableSortFlag) apply(f flags) flags {
	f.stableSortEnabled = v
	return f
}
