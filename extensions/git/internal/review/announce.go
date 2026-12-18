package review

import (
	"errors"
	"fmt"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"slices"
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
	payload, err := guest.EncodeJSON(changedFrame{Workspace: owner, Viewed: marks})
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

func (s *Service) withAvatars(threads []Thread) []Thread {
	avatars := s.fetchAvatars(authorsOf(threads))
	for i := range threads {
		attachAvatars(threads[i].Messages, avatars)
	}
	return threads
}

func (s *Service) fetchAvatars(logins []string) (fetched map[string]string) {
	fetched = make(map[string]string, len(logins))
	for _, login := range logins {
		fetched[login] = s.avatarOrNone(login)
	}
	return fetched
}

func (s *Service) avatarOrNone(login string) string {
	dataURL, err := s.avatars.DataURL(login)
	if err != nil {
		return ""
	}
	return dataURL
}

func authorsOf(threads []Thread) []string {
	var logins []string
	for _, thread := range threads {
		logins = append(logins, peopleIn(thread.Messages)...)
	}
	slices.Sort(logins)
	return slices.Compact(logins)
}

func peopleIn(messages []Message) (logins []string) {
	for _, message := range messages {
		if isPerson(message) {
			logins = append(logins, message.Author)
		}
	}
	return logins
}

func attachAvatars(
	messages []Message,
	avatars map[string]string,
) {
	for i := range messages {
		if isPerson(messages[i]) {
			messages[i].AvatarURL = avatars[messages[i].Author]
		}
	}
}

func isPerson(message Message) bool {
	return !message.IsAgent && message.Author != ""
}
