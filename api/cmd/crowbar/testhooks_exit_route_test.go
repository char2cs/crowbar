//go:build testhooks

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestArmsExit(
	t *testing.T,
) {
	passthrough := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusTeapot)
	})
	tests := []struct {
		name       string
		method     string
		target     string
		body       string
		status     int
		wantCommit int64
		wantFact   string
		wantOff    bool
	}{
		{name: "arms at a commit", method: http.MethodPost, target: "/testhooks/exit", body: `{"commit":3}`, status: http.StatusNoContent, wantCommit: 3},
		{name: "arms at a fact type", method: http.MethodPost, target: "/testhooks/exit", body: `{"fact":"folder.created"}`, status: http.StatusNoContent, wantFact: "folder.created"},
		{name: "disarms", method: http.MethodPost, target: "/testhooks/exit", body: `{"disarm":true}`, status: http.StatusNoContent, wantOff: true},
		{name: "refuses disarm beside a fact", method: http.MethodPost, target: "/testhooks/exit", body: `{"disarm":true,"fact":"x"}`, status: http.StatusBadRequest},
		{name: "refuses both", method: http.MethodPost, target: "/testhooks/exit", body: `{"commit":1,"fact":"x"}`, status: http.StatusBadRequest},
		{name: "refuses neither", method: http.MethodPost, target: "/testhooks/exit", body: `{}`, status: http.StatusBadRequest},
		{name: "refuses garbage", method: http.MethodPost, target: "/testhooks/exit", body: `nope`, status: http.StatusBadRequest},
		{name: "needs post", method: http.MethodGet, target: "/testhooks/exit", body: `{"commit":1}`, status: http.StatusBadRequest},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			armed := &recordingExit{}
			rec := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, strings.NewReader(tt.body))

			armsExit(passthrough, armed).ServeHTTP(rec, request)

			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.wantCommit, armed.commit)
			assert.Equal(t, tt.wantFact, armed.fact)
			assert.Equal(t, tt.wantOff, armed.disarmed)
		})
	}
}

type recordingExit struct {
	commit   int64
	fact     string
	disarmed bool
}

func (r *recordingExit) disarm() {
	r.disarmed = true
}

func (*recordingExit) observe(string) {}

func (r *recordingExit) armAtCommit(
	n int64,
) {
	r.commit = n
}

func (r *recordingExit) armAtFact(
	fact string,
) {
	r.fact = fact
}
