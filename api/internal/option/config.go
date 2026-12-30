package option

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/core/logring"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type Config struct {
	HomeDir    string
	Logs       logring.Ring
	MigrateLog *slog.Logger
	Clock      Clock
	Budget     budget.Clock
	Alarms     func() (broker.AlarmTimer, error)
	CommitHook func(fact string)
	CrashBind  func(run func(ctx context.Context, id string) error)
	BindLeases func(count ExpiredLeases)
	BindIdle   func(
		idle BusIdle,
		rest BusIdle,
	)
}
