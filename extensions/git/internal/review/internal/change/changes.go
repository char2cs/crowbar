package change

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/discussion"
	"github.com/char2cs/crowbar/extensions/git/internal/review/internal/fault"
)

const (
	notOpen          = "thread is not open"
	notResolved      = "thread is not resolved"
	emptyBody        = "empty body"
	missingMessage   = "message not found"
	rootNotDeletable = "cannot delete the root comment"
)

func AppendMessage(message discussion.Message) ThreadChange {
	return func(
		thread discussion.Thread,
	) (
		next discussion.Thread,
		err error,
	) {
		thread.Messages = append(thread.Messages, message)
		return thread, nil
	}
}

func Resolve() ThreadChange {
	return func(
		thread discussion.Thread,
	) (
		next discussion.Thread,
		err error,
	) {
		if thread.Status != discussion.StatusOpen {
			return thread, fault.InvalidError{Reason: notOpen}
		}
		thread.Status = discussion.StatusResolved
		return thread, nil
	}
}

func Reopen() ThreadChange {
	return func(
		thread discussion.Thread,
	) (
		next discussion.Thread,
		err error,
	) {
		if thread.Status != discussion.StatusResolved {
			return thread, fault.InvalidError{Reason: notResolved}
		}
		thread.Status = discussion.StatusOpen
		return thread, nil
	}
}

func RewriteBody(
	messageID string,
	body string,
) ThreadChange {
	return func(
		thread discussion.Thread,
	) (
		next discussion.Thread,
		err error,
	) {
		at := messageIndex(thread.Messages, messageID)
		if body == "" {
			return thread, fault.InvalidError{Reason: emptyBody}
		}
		if at < 0 {
			return thread, fault.InvalidError{Reason: missingMessage}
		}
		thread.Messages[at].Body = body
		return thread, nil
	}
}

func DropMessage(messageID string) ThreadChange {
	return func(
		thread discussion.Thread,
	) (
		next discussion.Thread,
		err error,
	) {
		at := messageIndex(thread.Messages, messageID)
		if at == 0 {
			return thread, fault.InvalidError{Reason: rootNotDeletable}
		}
		if at < 0 {
			return thread, fault.InvalidError{Reason: missingMessage}
		}
		thread.Messages = slices.Delete(thread.Messages, at, at+1)
		return thread, nil
	}
}

func messageIndex(
	messages []discussion.Message,
	id string,
) int {
	return slices.IndexFunc(messages, func(message discussion.Message) bool {
		return message.ID == id
	})
}
