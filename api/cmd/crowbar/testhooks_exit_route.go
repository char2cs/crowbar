//go:build testhooks

package main

import (
	"encoding/json"
	"net/http"
	"slices"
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
		var request exitRequest
		decoded := json.NewDecoder(r.Body).Decode(&request) == nil
		atCommit := request.Commit > 0
		atFact := request.Fact != ""
		accepted := r.Method == http.MethodPost && decoded && exactlyOne(atCommit, atFact, request.Disarm)
		if !accepted {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		arm(exit, request)
		w.WriteHeader(http.StatusNoContent)
	})
}

func exactlyOne(
	choices ...bool,
) bool {
	return len(slices.DeleteFunc(slices.Clone(choices), func(chosen bool) bool { return !chosen })) == 1
}

func arm(
	exit hookExit,
	request exitRequest,
) {
	if request.Disarm {
		exit.disarm()
		return
	}
	if request.Commit > 0 {
		exit.armAtCommit(request.Commit)
		return
	}
	exit.armAtFact(request.Fact)
}
