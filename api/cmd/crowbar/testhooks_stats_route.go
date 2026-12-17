//go:build testhooks

package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"runtime"
	"runtime/debug"
)

const statsPath = "/testhooks/stats"

type statsReply struct {
	Goroutines    int `json:"goroutines"`
	ExpiredLeases int `json:"expiredLeases"`
}

func readsStats(
	next http.Handler,
	stats hookStats,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path != statsPath {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		if err := stats.idle(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		expired, err := stats.expired(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		debug.FreeOSMemory()
		w.Header().Set("Content-Type", "application/json")
		reply := statsReply{Goroutines: runtime.NumGoroutine(), ExpiredLeases: expired}
		if err = json.NewEncoder(w).Encode(reply); err != nil {
			slog.Error("testhooks: stats reply not written", "err", err)
		}
	})
}
