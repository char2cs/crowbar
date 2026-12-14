//go:build testhooks

package main

import (
	"encoding/json"
	"net/http"
	"time"
)

const clockPath = "/testhooks/clock"

func advancesClock(
	next http.Handler,
	clock hookClock,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path != clockPath {
			next.ServeHTTP(w, r)
			return
		}
		var request advanceRequest
		decoded := json.NewDecoder(r.Body).Decode(&request) == nil
		accepted := r.Method == http.MethodPost && decoded
		if !accepted || request.Millis < 1 {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		clock.Advance(time.Duration(request.Millis) * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	})
}
