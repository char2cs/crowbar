//go:build testhooks

package exit

import (
	"encoding/json"
	"net/http"
)

const exitPath = "/testhooks/exit"

func Route(
	next http.Handler,
	exit Controller,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path != exitPath {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodDelete {
			exit.Disarm()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var request Request
		decoded := json.NewDecoder(r.Body).Decode(&request) == nil
		atCommit := request.Commit > 0
		atFact := request.Fact != ""
		wellFormed := decoded && atCommit != atFact
		if r.Method != http.MethodPost || !wellFormed {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		exit.Arm(request)
		w.WriteHeader(http.StatusNoContent)
	})
}
