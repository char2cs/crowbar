package start

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

type Deps struct {
	Prompts Prompts
	Records *store.Store
	Failer  Failer
}
