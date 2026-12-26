//go:build testhooks

package proxy

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
)

const (
	faultPath   = "/testhooks/fault"
	opSeparator = " "
)

type faults struct {
	guard sync.Mutex
	rules []*faultRule
}

func (f *faults) arm(
	request faultRequest,
) bool {
	method, path, found := strings.Cut(request.Op, opSeparator)
	unfireable := request.Times < 1 || request.Status < http.StatusBadRequest
	if !found || unfireable {
		return false
	}
	f.guard.Lock()
	defer f.guard.Unlock()
	f.rules = append(f.rules, &faultRule{
		method:    method,
		segments:  strings.Split(path, pathSplitter),
		status:    request.Status,
		remaining: request.Times,
	})
	return true
}

func (f *faults) take(
	method string,
	path string,
) (
	status int,
	hit bool,
) {
	f.guard.Lock()
	defer f.guard.Unlock()
	for _, rule := range f.rules {
		if rule.matches(method, path) {
			rule.remaining--
			return rule.status, true
		}
	}
	return 0, false
}

func (f *faults) wrap(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == faultPath {
			f.serveArm(w, r)
			return
		}
		if status, hit := f.take(r.Method, r.URL.Path); hit {
			http.Error(w, http.StatusText(status), status)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (f *faults) serveArm(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request faultRequest
	decoded := json.NewDecoder(r.Body).Decode(&request) == nil
	armed := decoded && f.arm(request)
	if r.Method != http.MethodPost || !armed {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
