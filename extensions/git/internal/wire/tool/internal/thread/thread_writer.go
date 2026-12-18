package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type ThreadWriter struct {
	Comments Comments
}

func (w ThreadWriter) Post(
	owner string,
	in tool.Posting,
) (
	thread tool.Thread,
	err error,
) {
	posted, err := w.Comments.Post(owner, review.PostInput{
		Comment:    agentComment(in.Comment),
		FilePath:   in.FilePath,
		LineNumber: in.EndLine,
		StartLine:  in.StartLine,
		EndLine:    in.EndLine,
		Side:       review.Side(in.Side),
	})
	if err != nil {
		return tool.Thread{}, err
	}
	return toolThread(posted), nil
}

func (w ThreadWriter) Reply(
	owner string,
	id string,
	in tool.Comment,
) error {
	_, err := w.Comments.Reply(owner, id, agentComment(in))
	return err
}

func (w ThreadWriter) Resolve(
	owner string,
	id string,
) error {
	_, err := w.Comments.Resolve(owner, id)
	return err
}

func agentComment(comment tool.Comment) review.Comment {
	return review.Comment{
		Author:     comment.Author,
		IsAgent:    true,
		ProviderID: comment.ProviderID,
		ChatID:     comment.ChatID,
		Body:       comment.Body,
	}
}
