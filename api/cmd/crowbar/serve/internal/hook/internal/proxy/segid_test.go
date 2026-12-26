//go:build testhooks

package proxy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func chatUpstream(
	w http.ResponseWriter,
	r *http.Request,
) {
	switch r.URL.Path {
	case "/v1/spaces/p/threads/live":
		_, _ = w.Write([]byte(`{"success":true,"data":{"id":"live","liveRunnerId":"seg-1"}}`))
	case "/v1/spaces/p/threads/gone":
		http.NotFound(w, r)
	case "/v1/spaces/p/threads/garbled":
		_, _ = w.Write([]byte(`nope`))
	default:
		w.WriteHeader(http.StatusTeapot)
	}
}

func TestReadsSegid(
	t *testing.T,
) {
	upstream := http.HandlerFunc(chatUpstream)
	tests := []struct {
		name   string
		method string
		target string
		status int
		body   string
	}{
		{name: "live chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces/p/threads/live", status: http.StatusOK, body: `{"segid":"seg-1"}`},
		{name: "unknown chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces/p/threads/gone", status: http.StatusBadGateway, body: "Bad Gateway"},
		{name: "unreadable chat", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces/p/threads/garbled", status: http.StatusBadGateway, body: "Bad Gateway"},
		{name: "not a chat path", method: http.MethodGet, target: "/testhooks/segid?chat=/v1/spaces", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "outside the api", method: http.MethodGet, target: "/testhooks/segid?chat=/other/chats/x", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "needs get", method: http.MethodPost, target: "/testhooks/segid?chat=/v1/spaces/p/threads/live", status: http.StatusBadRequest, body: "Bad Request"},
		{name: "other routes pass through", method: http.MethodGet, target: "/v1/spaces", status: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			readsSegid(upstream).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tt.method, tt.target, nil))
			assert.Equal(t, tt.status, rec.Code)
			assert.Equal(t, tt.body, strings.TrimSpace(rec.Body.String()))
		})
	}
}
