package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread"
)

type ThreadEditor struct {
	thread.Reader
	thread.Writer
}
