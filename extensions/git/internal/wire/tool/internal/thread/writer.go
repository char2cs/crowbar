package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	thread "github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

type writer struct {
	Comments Comments
}

func (w writer) Post(
	owner string,
	in thread.Posting,
) (
	thread thread.Thread,
	err error,
) {
	posted, err := w.Comments.Post(owner, discussion.PostInput{
		Comment:    agentComment(in.Comment),
		FilePath:   in.FilePath,
		LineNumber: in.EndLine,
		StartLine:  in.StartLine,
		EndLine:    in.EndLine,
		Side:       discussion.Side(in.Side),
	})
	if err != nil {
		return thread.Thread{}, err
	}
	return toolThread(posted), nil
}

func (w writer) Reply(
	owner string,
	id string,
	in thread.Comment,
) error {
	_, err := w.Comments.Reply(owner, id, agentComment(in))
	return err
}

func (w writer) Resolve(
	owner string,
	id string,
) error {
	_, err := w.Comments.Resolve(owner, id)
	return err
}

func agentComment(comment thread.Comment) discussion.Comment {
	return discussion.Comment{
		Author:     comment.Author,
		IsAgent:    true,
		ProviderID: comment.ProviderID,
		ChatID:     comment.ChatID,
		Body:       comment.Body,
	}
}
