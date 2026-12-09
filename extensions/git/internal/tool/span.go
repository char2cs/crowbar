package tool

import (
	"strconv"
	"strings"
)

type span struct {
	lo    int
	count int
}

func (s span) hi() int {
	return s.lo + s.count - 1
}

func (s span) String() string {
	return strconv.Itoa(s.lo) + "-" + strconv.Itoa(s.hi())
}

func (s span) gap(
	start int,
	end int,
) int {
	if start > s.hi() {
		return start - s.hi()
	}
	if end < s.lo {
		return s.lo - end
	}
	return 0
}

func joinSpans(spans []span) string {
	out := make([]string, 0, len(spans))
	for _, found := range spans {
		out = append(out, found.String())
	}
	return strings.Join(out, ", ")
}
