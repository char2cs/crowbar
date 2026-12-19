package exclusion

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

type Patterns struct {
	pusher Pusher
}

func NewPatterns(pusher Pusher) Patterns {
	return Patterns{pusher: pusher}
}

func (p Patterns) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	err := p.pusher.SetIgnorePatterns(space, key, patterns)
	if reason, denied := refusal(err); denied {
		return failure.RefusedError{Reason: reason}
	}
	return err
}

func refusal(err error) (
	reason string,
	denied bool,
) {
	var failure problem.Error
	if !errors.As(err, &failure) {
		return "", false
	}
	denied = failure.Kind == problem.KindRefused || failure.Kind == problem.KindNeedsApproval
	return failure.Message, denied
}
