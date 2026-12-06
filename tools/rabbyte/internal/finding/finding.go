package finding

import (
	"cmp"
	"fmt"
	"slices"
)

type Finding struct {
	Path    string
	Line    int
	Rule    int
	Message string
}

func (finding Finding) String() string {
	return fmt.Sprintf("%s:%d  rule %d  %s", finding.Path, finding.Line, finding.Rule, finding.Message)
}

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
