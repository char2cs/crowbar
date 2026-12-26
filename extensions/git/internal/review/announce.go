package review

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/review/placement"
	"github.com/char2cs/crowbar/extensions/git/internal/review/record"
	"github.com/char2cs/crowbar/extensions/git/internal/review/render"
)

const changedEvent = "git.review-changed"

func (s *reviewService) committed(
	owner string,
	thread discussion.Thread,
	err error,
) (
	committed discussion.Thread,
	failure error,
) {
	if err != nil {
		return discussion.Thread{}, err
	}
	committed = placement.Threads(s.files, s.withAvatars([]discussion.Thread{thread}))[0]
	if err = s.announceThreads(owner); err != nil {
		return committed, fault.AnnounceError{Err: err}
	}
	return committed, nil
}

func (s *reviewService) announceThreads(owner string) error {
	marks, err := readViewed(s.records, owner)
	if err != nil {
		return errors.Join(err, s.wake(owner))
	}
	return errors.Join(s.emitChanged(owner, marks), s.wake(owner))
}

func (s *reviewService) emitChanged(
	owner string,
	marks map[string]string,
) error {
	payload, err := codec.EncodeJSON(render.ChangedFrame{Workspace: owner, Viewed: marks})
	if err != nil {
		return fmt.Errorf("review: encode %s: %w", changedEvent, err)
	}
	if err = s.events.Emit(changedEvent, string(payload)); err != nil {
		return fmt.Errorf("review: emit %s: %w", changedEvent, err)
	}
	return nil
}

func (s *reviewService) wake(owner string) error {
	threads, err := record.ListThreads(s.records, owner)
	if err != nil {
		return err
	}
	pending := record.NeedingAttention(threads)
	if len(pending) == 0 {
		return nil
	}
	result := render.ToolResult{Text: render.Pending(placement.Threads(s.files, pending))}
	var failures []error
	for _, waitID := range s.calls.List(owner) {
		failures = append(failures, s.complete(waitID, result))
	}
	return errors.Join(failures...)
}

func (s *reviewService) complete(
	waitID string,
	result render.ToolResult,
) error {
	if err := s.calls.Complete(waitID, result); err != nil {
		return fmt.Errorf("review: complete %s: %w", waitID, err)
	}
	return nil
}

func (s *reviewService) withAvatars(threads []discussion.Thread) []discussion.Thread {
	avatars := s.fetchAvatars(authorsOf(threads))
	for i := range threads {
		attachAvatars(threads[i].Messages, avatars)
	}
	return threads
}

func (s *reviewService) fetchAvatars(logins []string) (fetched map[string]string) {
	fetched = make(map[string]string, len(logins))
	for _, login := range logins {
		fetched[login] = s.avatarOrNone(login)
	}
	return fetched
}

func (s *reviewService) avatarOrNone(login string) string {
	dataURL, err := s.avatars.DataURL(login)
	if err != nil {
		return ""
	}
	return dataURL
}

func authorsOf(threads []discussion.Thread) []string {
	var logins []string
	for _, thread := range threads {
		logins = append(logins, peopleIn(thread.Messages)...)
	}
	slices.Sort(logins)
	return slices.Compact(logins)
}

func peopleIn(messages []discussion.Message) (logins []string) {
	for _, message := range messages {
		if isPerson(message) {
			logins = append(logins, message.Author)
		}
	}
	return logins
}

func attachAvatars(
	messages []discussion.Message,
	avatars map[string]string,
) {
	for i := range messages {
		if isPerson(messages[i]) {
			messages[i].AvatarURL = avatars[messages[i].Author]
		}
	}
}

func isPerson(message discussion.Message) bool {
	return !message.IsAgent && message.Author != ""
}
