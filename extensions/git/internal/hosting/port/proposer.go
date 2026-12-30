package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
)

type Proposer interface {
	OpenIssue(opening request.Opening) (
		posted record.Posted,
		err error,
	)
	OpenPullRequest(opening request.Opening) (
		posted record.Posted,
		err error,
	)
	Merge(change request.Change) (
		posted record.Posted,
		err error,
	)
}
