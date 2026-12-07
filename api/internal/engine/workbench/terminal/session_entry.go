package terminal

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session"
)

type sessionEntry struct {
	id         string
	owner      Owner
	command    bool
	mu         sync.Mutex
	state      sessionState
	sess       atomic.Pointer[session.Session]
	shell      string
	cwd        string
	profileID  string
	blob       []byte
	onExit     func(code int, screen string)
	lastActive time.Time
}
