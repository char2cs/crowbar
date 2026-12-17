//go:build testhooks

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
)

const (
	readyLineFormat = "crowbar: ready address=%s\n"
	segidPath       = "/testhooks/segid"
	chatQuery       = "chat"
	versionPrefix   = "/v1/"
	chatsSegment    = "/threads/"
	segidField      = "segid"
)

func announceReady(
	ctx context.Context,
	w io.Writer,
	address string,
	clock hookClock,
	exit hookExit,
	crash hookCrash,
	leases hookLeases,
) error {
	announced, err := interpose(ctx, address, clock, exit, crash, leases)
	if err != nil {
		return fmt.Errorf("announce ready: %w", err)
	}
	if _, err = fmt.Fprintf(w, readyLineFormat, announced); err != nil {
		return fmt.Errorf("announce ready: %w", err)
	}
	return nil
}

func readsSegid(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path != segidPath {
			next.ServeHTTP(w, r)
			return
		}
		segid, status := runnerOf(next, r)
		if status != http.StatusOK {
			http.Error(w, http.StatusText(status), status)
			return
		}
		writeField(w, segidField, segid)
	})
}

func runnerOf(
	next http.Handler,
	r *http.Request,
) (
	segid string,
	status int,
) {
	chat := r.URL.Query().Get(chatQuery)
	if r.Method != http.MethodGet || !isChatPath(chat) {
		return "", http.StatusBadRequest
	}
	read := r.Clone(r.Context())
	read.URL.Path = chat
	read.URL.RawPath = ""
	read.URL.RawQuery = ""
	recorded := httptest.NewRecorder()
	next.ServeHTTP(recorded, read)
	var found struct {
		Data struct {
			LiveRunnerID string `json:"liveRunnerId"`
		} `json:"data"`
	}
	if recorded.Code != http.StatusOK || json.Unmarshal(recorded.Body.Bytes(), &found) != nil {
		return "", http.StatusBadGateway
	}
	return found.Data.LiveRunnerID, http.StatusOK
}

func writeField(
	w http.ResponseWriter,
	field string,
	value string,
) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{field: value}); err != nil {
		slog.Error("testhooks: reply not written", "field", field, "err", err)
	}
}

func isChatPath(
	path string,
) bool {
	versioned := strings.HasPrefix(path, versionPrefix)
	return versioned && strings.Contains(path, chatsSegment)
}
