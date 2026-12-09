package review

import "slices"

const (
	notOpen          = "thread is not open"
	notResolved      = "thread is not resolved"
	emptyBody        = "empty body"
	missingMessage   = "message not found"
	rootNotDeletable = "cannot delete the root comment"
)

func appendMessage(message Message) threadChange {
	return func(
		thread Thread,
	) (
		next Thread,
		err error,
	) {
		thread.Messages = append(thread.Messages, message)
		return thread, nil
	}
}

func resolve() threadChange {
	return func(
		thread Thread,
	) (
		next Thread,
		err error,
	) {
		if thread.Status != StatusOpen {
			return thread, InvalidError{Reason: notOpen}
		}
		thread.Status = StatusResolved
		return thread, nil
	}
}

func reopen() threadChange {
	return func(
		thread Thread,
	) (
		next Thread,
		err error,
	) {
		if thread.Status != StatusResolved {
			return thread, InvalidError{Reason: notResolved}
		}
		thread.Status = StatusOpen
		return thread, nil
	}
}

func rewriteBody(
	messageID string,
	body string,
) threadChange {
	return func(
		thread Thread,
	) (
		next Thread,
		err error,
	) {
		at := messageIndex(thread.Messages, messageID)
		if body == "" {
			return thread, InvalidError{Reason: emptyBody}
		}
		if at < 0 {
			return thread, InvalidError{Reason: missingMessage}
		}
		thread.Messages[at].Body = body
		return thread, nil
	}
}

func dropMessage(messageID string) threadChange {
	return func(
		thread Thread,
	) (
		next Thread,
		err error,
	) {
		at := messageIndex(thread.Messages, messageID)
		if at == 0 {
			return thread, InvalidError{Reason: rootNotDeletable}
		}
		if at < 0 {
			return thread, InvalidError{Reason: missingMessage}
		}
		thread.Messages = slices.Delete(thread.Messages, at, at+1)
		return thread, nil
	}
}

func messageIndex(
	messages []Message,
	id string,
) int {
	return slices.IndexFunc(messages, func(message Message) bool {
		return message.ID == id
	})
}
