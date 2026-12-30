package stack

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
	"github.com/char2cs/crowbar/api/internal/option"
)

type Env struct {
	Config     option.Config
	Home       home.Home
	Address    string
	Version    string
	Exposure   *exposure.Exposure
	Listeners  broker.Engine
	CrowbarBin string
	Clock      option.Clock
	Budget     budget.Clock
	Alarms     func() (broker.AlarmTimer, error)
	Logger     *slog.Logger
	Perf       *perf.Ring
	Gate       http.Handler
	StaticFS   fs.FS
	Migration  migrate.PostOpenRunner
}
