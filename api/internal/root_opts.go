package internal

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type rootOpts struct {
	homeDir    string
	logs       logring.Ring
	migrateLog *slog.Logger
	clock      Clock
	budget     budget.Clock
	commitHook func(fact string)
	crashBind  func(run func(ctx context.Context, id string) error)
	bindLeases func(count ExpiredLeases)
	bindIdle   func(idle BusIdle)
}
