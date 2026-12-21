package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/state"
)

type Writer interface {
	Create(spec state.Spec) (id string, err error)
	Post(id, text string) error
	Delete(id string) error
}
