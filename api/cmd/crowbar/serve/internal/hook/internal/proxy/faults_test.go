//go:build testhooks

package proxy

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
		{name: "route and method", request: faultRequest{Op: "POST /v1/spaces", Status: 500, Times: 1}, want: true},
		{name: "no method", request: faultRequest{Op: "/v1/spaces", Status: 500, Times: 1}},
		{name: "no times", request: faultRequest{Op: "POST /v1/spaces", Status: 500}},
		{name: "success status", request: faultRequest{Op: "POST /v1/spaces", Status: 200, Times: 1}},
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
	assert.True(t, armed.arm(faultRequest{Op: "DELETE /v1/spaces/{spaceId}", Status: 502, Times: 1}))
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantHit    bool
	}{
		{name: "other route", method: http.MethodGet, path: "/v1/spaces/p1"},
		{name: "match", method: http.MethodDelete, path: "/v1/spaces/p1", wantStatus: 502, wantHit: true},
		{name: "spent", method: http.MethodDelete, path: "/v1/spaces/p1"},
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
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/spaces", http.NoBody))
	assert.Equal(t, http.StatusAccepted, recorder.Code)
}
