package bootgate

import (
	"net/http"
	"os"
	"strings"
	"sync/atomic"

	"github.com/char2cs/crowbar/api/internal/core/bootgate/internal/response"
)

const (
	healthPath        = "/v1/health"
	refusalCodePrefix = "daemon_"
)

type Gate struct {
	version string
	report  Reporter
	own     http.Handler
	real    atomic.Pointer[http.Handler]
}

func New(
	version string,
	report Reporter,
	mw Middleware,
) (
	g *Gate,
	err error,
) {
	if report == nil {
		return nil, ErrNoReporter
	}
	if mw == nil {
		return nil, ErrNoMiddleware
	}
	g = &Gate{version: version, report: report}
	g.own = mw(http.HandlerFunc(g.answer))
	return g, nil
}

func (g *Gate) Open(
	h http.Handler,
) error {
	if h == nil {
		return ErrNoHandler
	}
	g.real.Store(&h)
	return nil
}

func (g *Gate) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	if h := g.real.Load(); h != nil {
		(*h).ServeHTTP(w, r)
		return
	}
	g.own.ServeHTTP(w, r)
}

func (g *Gate) answer(
	w http.ResponseWriter,
	r *http.Request,
) {
	rep := g.report()
	if navigation(r) {
		response.Page(w, rep.State.words(), rep.Message)
		return
	}
	if r.Method != http.MethodGet || r.URL.Path != healthPath {
		response.JSON(w, http.StatusServiceUnavailable, response.Refusal{
			Success: false,
			Error:   rep.Message,
			Code:    refusalCodePrefix + string(rep.State),
		})
		return
	}
	response.JSON(w, http.StatusOK, response.HealthBody{
		Success: true,
		Data: response.HealthData{
			Status:  string(rep.State),
			Version: g.version,
			PID:     os.Getpid(),
			Detail:  rep.Detail,
		},
	})
}

func navigation(
	r *http.Request,
) bool {
	if r.Method != http.MethodGet || strings.HasPrefix(r.URL.Path, "/v1/") {
		return false
	}
	accept := r.Header.Get("Accept")
	htmlAt, jsonAt := strings.Index(accept, "text/html"), strings.Index(accept, "application/json")
	return htmlAt >= 0 && (jsonAt < 0 || htmlAt < jsonAt)
}
