package port

import "github.com/char2cs/crowbar/extensions/git/internal/hosting/record"

type Inspector interface {
	PullRequest(number int) (
		found record.PullRequest,
		err error,
	)
	Detail(number int) (
		detail record.Detail,
		err error,
	)
}
