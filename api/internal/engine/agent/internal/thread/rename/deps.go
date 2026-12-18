package rename

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

type Deps struct {
	Records *store.Store
	Runners Runners
}
