package recovery

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

type Deps struct {
	Operations Operations
	Records    *store.Store
	Failer     Failer
}
