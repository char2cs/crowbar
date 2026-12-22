package review

import (
	"fmt"
	"maps"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/change"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
)

func readViewed(
	rec record.Store,
	owner string,
) (
	marks map[string]string,
	err error,
) {
	key := record.ViewedKey(owner)
	entry, found, err := rec.Reader.Get(key)
	if err != nil {
		return nil, fmt.Errorf("review: get %s: %w", key, err)
	}
	if !found {
		return map[string]string{}, nil
	}
	decoded, err := record.Decode[map[string]string](key, entry.Value)
	if err != nil {
		return nil, err
	}
	return *decoded, nil
}

func (s *reviewService) Viewed(owner string) (
	marks map[string]string,
	err error,
) {
	return readViewed(s.records, owner)
}

func (s *reviewService) MarkViewed(
	owner string,
	marks []change.ViewedMark,
) (
	viewed map[string]string,
	err error,
) {
	return s.changeViewed(owner, func(current map[string]string) {
		for _, mark := range marks {
			current[mark.Path] = mark.Signature
		}
	})
}

func (s *reviewService) ClearViewed(
	owner string,
	paths []string,
) (
	viewed map[string]string,
	err error,
) {
	return s.changeViewed(owner, func(current map[string]string) {
		for _, path := range paths {
			delete(current, path)
		}
	})
}

func (s *reviewService) changeViewed(
	owner string,
	apply func(current map[string]string),
) (
	viewed map[string]string,
	err error,
) {
	if err = requireOwner(owner); err != nil {
		return nil, err
	}
	viewed, err = record.Modify(s.records, record.ViewedKey(owner), func(
		current *map[string]string,
	) (
		map[string]string,
		error,
	) {
		return applied(current, apply), nil
	})
	if err != nil {
		return nil, err
	}
	if err = s.emitChanged(owner, viewed); err != nil {
		return viewed, fault.AnnounceError{Err: err}
	}
	return viewed, nil
}

func applied(
	current *map[string]string,
	apply func(marks map[string]string),
) (marks map[string]string) {
	marks = map[string]string{}
	if current != nil {
		maps.Copy(marks, *current)
	}
	apply(marks)
	return marks
}

const markAndClear = "review: viewed takes marks or clears, not both"

func (s *reviewService) touchViewed(values input.ViewedValues) (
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
