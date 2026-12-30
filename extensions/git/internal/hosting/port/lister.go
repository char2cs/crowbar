package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
)

type Lister interface {
	PullRequests(query request.Query) (
		list record.List[record.PullRequest],
		err error,
	)
	Issues(query request.Query) (
		list record.List[record.Issue],
		err error,
	)
	Comments(query request.Query) (
		list record.List[record.Comment],
		err error,
	)
}
