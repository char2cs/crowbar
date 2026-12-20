package thread

import (
	discussion "github.com/char2cs/crowbar/extensions/git/internal/review/discussion"
	port "github.com/char2cs/crowbar/extensions/git/internal/tool/port"
	toolthread "github.com/char2cs/crowbar/extensions/git/internal/tool/thread"
)

type writer struct {
	Comments Comments
}

func (w writer) Post(
	owner string,
	in toolthread.Posting,
) (
	item toolthread.Thread,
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
		return toolthread.Thread{}, err
	}
	return toolThread(posted), nil
}

func (w writer) Reply(
	owner string,
	id string,
	in toolthread.Comment,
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

func agentComment(comment toolthread.Comment) discussion.Comment {
	return discussion.Comment{
		Author:     comment.Author,
		IsAgent:    true,
		ProviderID: comment.ProviderID,
		ChatID:     comment.ChatID,
		Body:       comment.Body,
	}
}

func NewWriter(
	comments Comments,
) port.ThreadWriter {
	return writer{
		Comments: comments,
	}
}
