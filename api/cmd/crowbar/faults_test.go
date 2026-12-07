//go:build testhooks

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFaults_Arm(
	t *testing.T,
) {
	tests := []struct {
		name    string
		request faultRequest
		want    bool
	}{
		{name: "route and method", request: faultRequest{Op: "POST /v0/projects", Status: 500, Times: 1}, want: true},
		{name: "no method", request: faultRequest{Op: "/v0/projects", Status: 500, Times: 1}},
		{name: "no times", request: faultRequest{Op: "POST /v0/projects", Status: 500}},
		{name: "success status", request: faultRequest{Op: "POST /v0/projects", Status: 200, Times: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, new(faults).arm(tt.request))
		})
	}
}

func TestFaults_Take(
	t *testing.T,
) {
	armed := &faults{}
	assert.True(t, armed.arm(faultRequest{Op: "DELETE /v0/projects/{projectId}", Status: 502, Times: 1}))
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantHit    bool
	}{
		{name: "other route", method: http.MethodGet, path: "/v0/projects/p1"},
		{name: "match", method: http.MethodDelete, path: "/v0/projects/p1", wantStatus: 502, wantHit: true},
		{name: "spent", method: http.MethodDelete, path: "/v0/projects/p1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, hit := armed.take(tt.method, tt.path)
			assert.Equal(t, tt.wantStatus, status)
			assert.Equal(t, tt.wantHit, hit)
		})
	}
}

func TestFaults_Wrap(
	t *testing.T,
) {
	next := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		w.WriteHeader(http.StatusAccepted)
	})
	handler := new(faults).wrap(next)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v0/projects", http.NoBody))
	assert.Equal(t, http.StatusAccepted, recorder.Code)
}
