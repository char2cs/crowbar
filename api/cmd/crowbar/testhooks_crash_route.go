//go:build testhooks

package main

import (
	"net/http"
	"strings"
)

const (
	crashPrefix = "/testhooks/extensions/"
	crashSuffix = "/crash"
)

func crashesExtension(
	next http.Handler,
	crash hookCrash,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		id, matched := crashTarget(r.URL.Path)
		if !matched {
			next.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodPost || id == "" {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}
		if err := crash.crash(r.Context(), id); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func crashTarget(
	path string,
) (
	id string,
	matched bool,
) {
	rest, prefixed := strings.CutPrefix(path, crashPrefix)
	if !prefixed {
		return "", false
	}
	id, suffixed := strings.CutSuffix(rest, crashSuffix)
	return id, suffixed
}
