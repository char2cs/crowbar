package review

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
)

const changedEvent = "git.review-changed"

func (s *Service) committed(
	owner string,
	thread Thread,
	err error,
) (
	committed Thread,
	failure error,
) {
	if err != nil {
		return Thread{}, err
	}
	committed = s.withAvatars([]Thread{thread})[0]
	if err = s.announceThreads(owner); err != nil {
		return committed, AnnounceError{Err: err}
	}
	return committed, nil
}

func (s *Service) announceThreads(owner string) error {
	marks, err := readViewed(s.records, owner)
	if err != nil {
		return errors.Join(err, s.wake(owner))
	}
	return errors.Join(s.emitChanged(owner, marks), s.wake(owner))
}

func (s *Service) emitChanged(
	owner string,
	marks map[string]string,
) error {
	payload, err := codec.EncodeJSON(changedFrame{Workspace: owner, Viewed: marks})
	if err != nil {
		return fmt.Errorf("review: encode %s: %w", changedEvent, err)
	}
	if err = s.events.Emit(changedEvent, string(payload)); err != nil {
		return fmt.Errorf("review: emit %s: %w", changedEvent, err)
	}
	return nil
}

func (s *Service) wake(owner string) error {
	threads, err := listThreads(s.records, owner)
	if err != nil {
		return err
	}
	pending := needingAttention(threads)
	if len(pending) == 0 {
		return nil
	}
	result := ToolResult{Text: renderPending(pending)}
	var failures []error
	for _, waitID := range s.calls.List(owner) {
		failures = append(failures, s.complete(waitID, result))
	}
	return errors.Join(failures...)
}

func (s *Service) complete(
	waitID string,
	result ToolResult,
) error {
	if err := s.calls.Complete(waitID, result); err != nil {
		return fmt.Errorf("review: complete %s: %w", waitID, err)
	}
	return nil
}
