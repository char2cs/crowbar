package finding

import (
	"cmp"
	"slices"
)

func Compare(
	left Finding,
	right Finding,
) int {
	return cmp.Or(
		cmp.Compare(left.Path, right.Path),
		cmp.Compare(left.Line, right.Line),
		cmp.Compare(left.Rule, right.Rule),
		cmp.Compare(left.Message, right.Message),
	)
}

func Unique(findings []Finding) []Finding {
	slices.SortFunc(findings, Compare)
	return slices.Compact(findings)
}

func Strings(findings []Finding) (lines []string) {
	for _, found := range findings {
		lines = append(lines, found.String())
	}
	return lines
}
