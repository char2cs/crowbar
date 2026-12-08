package conform

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	recorderDirPerm     = 0o750
	recorderScriptPerm  = 0o700
	recorderScript      = "#!/bin/sh\nexit 1\n"
	recorderListen      = "127.0.0.1:0"
	recorderHeaderLimit = 10 * time.Second
	recorderShutdown    = time.Second
	recordTempPattern   = "h.*.tmp"
	recordTempSuffix    = ".tmp"
	recordSuffix        = ".rec"
)

type recorder struct {
	path   string
	dir    string
	url    string
	server *http.Server
}

func newRecorder(
	ctx context.Context,
	dir string,
) (
	r recorder,
	err error,
) {
	r = recorder{path: filepath.Join(dir, "hook"), dir: filepath.Join(dir, "hooks")}
	if err = os.MkdirAll(r.dir, recorderDirPerm); err != nil {
		return recorder{}, fmt.Errorf("hook recorder: %w", err)
	}
	if err = os.WriteFile(r.path, []byte(recorderScript), recorderScriptPerm); err != nil {
		return recorder{}, fmt.Errorf("hook recorder: %w", err)
	}
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", recorderListen)
	if err != nil {
		return recorder{}, fmt.Errorf("hook recorder: %w", err)
	}
	r.url = "http://" + listener.Addr().String()
	r.server = &http.Server{Handler: http.HandlerFunc(r.record), ReadHeaderTimeout: recorderHeaderLimit}
	go serveRecorder(r.server, listener)
	return r, nil
}

func serveRecorder(
	server *http.Server,
	listener net.Listener,
) {
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		slog.Warn("conform: the hook recorder stopped", "err", err)
	}
}

func (r recorder) record(
	w http.ResponseWriter,
	req *http.Request,
) {
	payload, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := r.persist(path.Base(req.URL.Path), payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (r recorder) persist(
	event string,
	payload []byte,
) error {
	file, err := os.CreateTemp(r.dir, recordTempPattern)
	if err != nil {
		return fmt.Errorf("record hook: %w", err)
	}
	_, writeErr := fmt.Fprintf(file, "%s\n%s", event, payload)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return fmt.Errorf("record hook: %w", err)
	}
	if err := os.Rename(file.Name(), strings.TrimSuffix(file.Name(), recordTempSuffix)+recordSuffix); err != nil {
		return fmt.Errorf("record hook: %w", err)
	}
	return nil
}

func (r recorder) close(ctx context.Context) {
	if r.server == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recorderShutdown)
	defer cancel()
	if err := r.server.Shutdown(ctx); err != nil {
		slog.WarnContext(ctx, "conform: stop the hook recorder", "err", err)
	}
}

func (r recorder) records() (records []hookRecord) {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		slog.Warn("conform: read the hook records", "dir", r.dir, "err", err)
		return nil
	}
	records = make([]hookRecord, 0, len(entries))
	for _, entry := range entries {
		if record, ok := r.read(entry.Name()); ok {
			records = append(records, record)
		}
	}
	slices.SortStableFunc(records, byArrival)
	return records
}

func byArrival(
	left hookRecord,
	right hookRecord,
) int {
	return cmp.Compare(left.at, right.at)
}

func (r recorder) read(name string) (
	hookRecord,
	bool,
) {
	if !strings.HasSuffix(name, recordSuffix) {
		return hookRecord{}, false
	}
	files := os.DirFS(r.dir)
	raw, readErr := fs.ReadFile(files, name)
	info, statErr := fs.Stat(files, name)
	if readErr != nil || statErr != nil {
		return hookRecord{}, false
	}
	event, payload, _ := strings.Cut(string(raw), "\n")
	return hookRecord{event: event, payload: bytes.TrimSpace([]byte(payload)), at: info.ModTime().UnixNano()}, true
}

func (r recorder) has(event string) bool {
	return slices.ContainsFunc(r.records(), func(record hookRecord) bool {
		return record.event == event
	})
}
