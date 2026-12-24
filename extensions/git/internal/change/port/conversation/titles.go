package conversation

import (
	state "github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type Titles interface {
	Get(id string) (
		found state.Thread,
		err error,
	)
}
