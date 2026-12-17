//go:build testhooks

package main

import (
	"encoding/json"
	"net/http"
)

const exitPath = "/testhooks/exit"

func armsExit(
	next http.Handler,
	exit hookExit,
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
			exit.disarm()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var request exitRequest
		decoded := json.NewDecoder(r.Body).Decode(&request) == nil
		atCommit := request.Commit > 0
		atFact := request.Fact != ""
		if r.Method != http.MethodPost || !decoded || atCommit == atFact {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		arm(exit, request)
		w.WriteHeader(http.StatusNoContent)
	})
}

func arm(
	exit hookExit,
	request exitRequest,
) {
	if request.Commit > 0 {
		exit.armAtCommit(request.Commit)
		return
	}
	exit.armAtFact(request.Fact)
}
