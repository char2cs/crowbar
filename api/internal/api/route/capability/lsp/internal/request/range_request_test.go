package request_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
)

func TestRangeRequestBinding(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"path and range", `{"path":"a.go","range":{"start":{"line":0,"character":0},"end":{"line":2,"character":0}}}`, http.StatusOK},
		{"path is required", `{"range":{}}`, http.StatusBadRequest},
		{"malformed body", `{"path":`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, bindStatus[request.Range](t, tt.body))
		})
	}
}
