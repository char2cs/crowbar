package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/record"
	"github.com/char2cs/crowbar/extensions/git/internal/hosting/request"
)

type Triage interface {
	SetLabels(change request.Change) (
		posted record.Posted,
		err error,
	)
	CloseIssue(number int) (
		posted record.Posted,
		err error,
	)
}
