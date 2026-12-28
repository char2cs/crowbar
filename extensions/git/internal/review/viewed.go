package review

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/viewed"
	"github.com/char2cs/crowbar/extensions/git/internal/review/render"
)

const markAndClear = "review: viewed takes marks or clears, not both"

func (s *reviewService) Viewed(
	owner string,
	from string,
) (
	page viewed.Page,
	err error,
) {
	return s.viewed.Page(owner, from)
}

func (s *reviewService) MarkViewed(
	owner string,
	marks []change.ViewedMark,
) error {
	if err := requireOwner(owner); err != nil {
		return err
	}
	if err := s.viewed.Mark(owner, marks); err != nil {
		return err
	}
	marked := make(map[string]string, len(marks))
	for _, mark := range marks {
		marked[mark.Path] = mark.Signature
	}
	return announced(s.emitChanged(render.ChangedFrame{Workspace: owner, Marked: marked}))
}

func (s *reviewService) ClearViewed(
	owner string,
	paths []string,
) error {
	if err := requireOwner(owner); err != nil {
		return err
	}
	if err := s.viewed.Clear(owner, paths); err != nil {
		return err
	}
	return announced(s.emitChanged(render.ChangedFrame{Workspace: owner, Cleared: paths}))
}

func announced(err error) error {
	if err == nil {
		return nil
	}
	return fault.AnnounceError{Err: err}
}

func (s *reviewService) touchViewed(
	owner string,
	values input.ViewedValues,
) (
	reply any,
	err error,
) {
	marking := len(values.Mark) > 0
	clearing := len(values.Clear) > 0
	switch {
	case marking && clearing:
		return nil, problem.Invalid(markAndClear)
	case marking:
		return nil, s.MarkViewed(owner, values.Mark)
	case clearing:
		return nil, s.ClearViewed(owner, values.Clear)
	}
	return s.Viewed(owner, values.From)
}
