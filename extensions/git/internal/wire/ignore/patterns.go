package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/hosterr"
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
	if reason, denied := hosterr.Denial(err); denied {
		return ignore.RefusedError{Reason: reason}
	}
	return err
}
