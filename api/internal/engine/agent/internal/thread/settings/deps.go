package settings

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/contract"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type Deps struct {
	Permissions contract.Permissions
	Records     *store.Store
}
