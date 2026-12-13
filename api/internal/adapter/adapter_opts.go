package adapter

import (
	"time"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

type adapterOpts struct {
	homeDir    string
	clock      func() time.Time
	commitHook func(fact string)
}

func (o adapterOpts) storeOptions() []storesqlite.Option {
	if o.commitHook == nil {
		return nil
	}
	return []storesqlite.Option{storesqlite.WithCommitHook(o.commitHook)}
}
