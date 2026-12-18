package remove

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/running"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type Deps struct {
	Records *store.Store
	Running *running.Running
	Stopper Stopper
	Subtree Subtree
}
