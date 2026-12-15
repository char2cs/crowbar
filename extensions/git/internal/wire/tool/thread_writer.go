package tool

import (
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"github.com/char2cs/crowbar/extensions/git/internal/tool"
)

type threadWriter struct {
	comments Comments
}

func (w threadWriter) Post(
	owner string,
	in tool.Posting,
) (
	thread tool.Thread,
	err error,
) {
	posted, err := w.comments.Post(owner, review.PostInput{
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

func (w threadWriter) Reply(
	owner string,
	id string,
	in tool.Comment,
) error {
	_, err := w.comments.Reply(owner, id, agentComment(in))
	return err
}

func (w threadWriter) Resolve(
	owner string,
	id string,
) error {
	_, err := w.comments.Resolve(owner, id)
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
