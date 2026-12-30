//go:build testhooks

package clock

import (
	"encoding/json"
	"net/http"
	"time"
)

const (
	clockPath = "/testhooks/clock"
	sleepPath = "/testhooks/sleep"
)

func Route(
	next http.Handler,
	clock Advancer,
) http.Handler {
	moves := map[string]func(time.Duration){clockPath: clock.Advance, sleepPath: clock.Sleep}
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		move, hooked := moves[r.URL.Path]
		if !hooked {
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
		move(time.Duration(request.Millis) * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	})
}
