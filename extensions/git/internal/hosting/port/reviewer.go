package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
)

type Reviewer interface {
	PostComment(change request.Change) (
		comment record.Comment,
		err error,
	)
	PostReview(review request.Review) (
		posted record.Posted,
		err error,
	)
}
