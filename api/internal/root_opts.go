package internal

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/logring"
)

type rootOpts struct {
	homeDir    string
	logs       logring.Ring
	migrateLog *slog.Logger
	clock      Clock
	commitHook func(fact string)
	crashBind  func(run func(ctx context.Context, id string) error)
	bindLeases func(count ExpiredLeases)
	bindIdle   func(idle BusIdle)
}
