package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	thread "github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

type reader struct {
	Reviews Reviews
}

func (r reader) List(owner string) (
	threads []thread.Thread,
	err error,
) {
	listed, err := r.Reviews.List(owner)
	if err != nil {
		return nil, err
	}
	threads = make([]thread.Thread, 0, len(listed))
	for _, thread := range listed {
		threads = append(threads, toolThread(thread))
	}
	return threads, nil
}

func toolThread(thread discussion.Thread) thread.Thread {
	messages := make([]thread.Message, 0, len(thread.Messages))
	for _, message := range thread.Messages {
		messages = append(messages, thread.Message{
			Author:  message.Author,
			IsAgent: message.IsAgent,
			Body:    message.Body,
		})
	}
	return thread.Thread{
		ID:         thread.ID,
		FilePath:   thread.FilePath,
		StartLine:  thread.StartLine,
		EndLine:    thread.EndLine,
		Side:       thread.Side(thread.Side),
		IsResolved: thread.IsResolved(),
		Messages:   messages,
	}
}
