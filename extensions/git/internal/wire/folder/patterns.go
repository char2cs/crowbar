package folder

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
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
	var failure guest.Error
	if errors.As(err, &failure) && isDenial(failure) {
		return folder.RefusedError{Reason: failure.Message}
	}
	return err
}

func isDenial(failure guest.Error) bool {
	return failure.Kind == guest.KindRefused || failure.Kind == guest.KindNeedsApproval
}
