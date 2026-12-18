package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type ThreadReader struct {
	Reviews Reviews
}

func (r ThreadReader) List(owner string) (
	threads []tool.Thread,
	err error,
) {
	listed, err := r.Reviews.List(owner)
	if err != nil {
		return nil, err
	}
	threads = make([]tool.Thread, 0, len(listed))
	for _, thread := range listed {
		threads = append(threads, toolThread(thread))
	}
	return threads, nil
}

func toolThread(thread review.Thread) tool.Thread {
	messages := make([]tool.Message, 0, len(thread.Messages))
	for _, message := range thread.Messages {
		messages = append(messages, tool.Message{
			Author:  message.Author,
			IsAgent: message.IsAgent,
			Body:    message.Body,
		})
	}
	return tool.Thread{
		ID:         thread.ID,
		FilePath:   thread.FilePath,
		StartLine:  thread.StartLine,
		EndLine:    thread.EndLine,
		Side:       tool.Side(thread.Side),
		IsResolved: thread.IsResolved(),
		Messages:   messages,
	}
}
