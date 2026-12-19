package exclusion

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/failure"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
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
	var failure guest.Error
	if !errors.As(err, &failure) {
		return "", false
	}
	denied = failure.Kind == guest.KindRefused || failure.Kind == guest.KindNeedsApproval
	return failure.Message, denied
}
