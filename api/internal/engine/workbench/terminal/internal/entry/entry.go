package entry

import (
	"sync"
	"sync/atomic"
	"time"

	domainterminal "github.com/char2cs/crowbar/api/internal/domain/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

const (
	nameActive    = "active"
	nameDetached  = "detached"
	nameSuspended = "suspended"
)

type Entry struct {
	ID         string
	Owner      domainterminal.Owner
	Command    bool
	Mu         sync.Mutex
	State      State
	Sess       atomic.Pointer[session.Session]
	Shell      string
	CWD        string
	ProfileID  string
	Blob       []byte
	OnExit     func(code int, screen string)
	LastActive time.Time
}

func (e *Entry) Live() *session.Session {
	return e.Sess.Load()
}

func (e *Entry) StateNameLocked() string {
	switch e.State {
	case Live:
		return liveName(e.Sess.Load())
	case Suspended:
		return nameSuspended
	case Exited, Removed:
		return ""
	}
	return ""
}

func liveName(
	s *session.Session,
) string {
	if s.AttachedCount() > 0 {
		return nameActive
	}
	return nameDetached
}
