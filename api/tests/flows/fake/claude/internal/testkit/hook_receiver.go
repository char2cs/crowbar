package testkit

import (
	"io"
	"log/slog"
	"net/http"
	"path"
	"sync"
)

type HookReceiver struct {
	Mutex    sync.Mutex
	Routes   []string
	Bodies   []string
	Replies  map[string][]string
	Fallback string
	Status   int
	Seen     chan string
}

func (r *HookReceiver) ServeHTTP(
	w http.ResponseWriter,
	req *http.Request,
) {
	raw, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	r.Mutex.Lock()
	route := path.Base(req.URL.Path)
	r.Routes = append(r.Routes, req.URL.Path)
	r.Bodies = append(r.Bodies, string(raw))
	reply := r.Fallback
	if queued := r.Replies[route]; len(queued) > 0 {
		reply = queued[0]
		r.Replies[route] = queued[1:]
	}
	r.Mutex.Unlock()
	if r.Seen != nil {
		r.Seen <- route
	}
	if r.Status != 0 {
		w.WriteHeader(r.Status)
	}
	if _, err = w.Write([]byte(reply)); err != nil {
		slog.Debug("hook receiver: write reply: the client is gone", "error", err)
	}
}
