package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	port "github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	toolthread "github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

type reader struct {
	Reviews Reviews
}

func (r reader) List(
	owner string,
	withResolved bool,
) (
	threads []toolthread.Thread,
	err error,
) {
	listed, err := r.Reviews.List(owner, withResolved)
	if err != nil {
		return nil, err
	}
	threads = make([]toolthread.Thread, 0, len(listed))
	for _, item := range listed {
		threads = append(threads, toolThread(item))
	}
	return threads, nil
}

func toolThread(item discussion.Thread) toolthread.Thread {
	messages := make([]toolthread.Message, 0, len(item.Messages))
	for _, message := range item.Messages {
		messages = append(messages, toolthread.Message{
			Author:  message.Author,
			IsAgent: message.IsAgent,
			Body:    message.Body,
		})
	}
	return toolthread.Thread{
		ID:         item.ID,
		FilePath:   item.FilePath,
		StartLine:  item.StartLine,
		EndLine:    item.EndLine,
		Side:       toolthread.Side(item.Side),
		IsResolved: item.IsResolved(),
		Messages:   messages,
	}
}

func NewReader(
	reviews Reviews,
) port.ThreadReader {
	return reader{
		Reviews: reviews,
	}
}
