package internal

import (
	"io/fs"
	"log/slog"
	"net/http"

	"github.com/char2cs/crowbar/api/internal/core/exposure"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/perf"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/budget"
)

type env struct {
	cfg        rootOpts
	home       home.Home
	address    string
	version    string
	exposure   *exposure.Exposure
	crowbarBin string
	clock      Clock
	budget     budget.Clock
	logger     *slog.Logger
	perf       *perf.Ring
	gate       http.Handler
	staticFS   fs.FS
	migration  migrate.PostOpenRunner
}
