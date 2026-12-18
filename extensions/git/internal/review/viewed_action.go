package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const markAndClear = "review: viewed takes marks or clears, not both"

func (s *Service) touchViewed(values viewedValues) (
	reply any,
	err error,
) {
	marking := len(values.Mark) > 0
	clearing := len(values.Clear) > 0
	switch {
	case marking && clearing:
		return nil, problem.Invalid(markAndClear)
	case marking:
		return s.MarkViewed(values.Workspace, values.Mark)
	case clearing:
		return s.ClearViewed(values.Workspace, values.Clear)
	}
	return s.Viewed(values.Workspace)
}
