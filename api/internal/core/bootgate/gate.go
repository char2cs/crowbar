package bootgate

import (
	"net/http"
	"os"
	"strings"
	"sync/atomic"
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
) {
	if report == nil {
		panic("bootgate: New requires a Reporter")
	}
	if mw == nil {
		panic("bootgate: New requires a Middleware")
	}
	g = &Gate{version: version, report: report}
	g.own = mw(http.HandlerFunc(g.answer))
	return g
}

func (g *Gate) Open(
	h http.Handler,
) {
	if h == nil {
		panic("bootgate: Open requires a handler")
	}
	g.real.Store(&h)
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
		writePage(w, rep)
		return
	}
	if r.Method != http.MethodGet || r.URL.Path != healthPath {
		writeJSON(w, http.StatusServiceUnavailable, refusal{
			Success: false,
			Error:   rep.Message,
			Code:    refusalCodePrefix + string(rep.State),
		})
		return
	}
	writeJSON(w, http.StatusOK, healthBody{
		Success: true,
		Data: healthData{
			Status:  rep.State,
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
