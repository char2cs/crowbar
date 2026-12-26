package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type ThreadRelocator struct {
	thread.Reader
	thread.Mover
}
