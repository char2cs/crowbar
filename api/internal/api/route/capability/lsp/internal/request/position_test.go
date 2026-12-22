package request_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
)

func TestPositionRequestBinding(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"path and position", `{"path":"a.go","position":{"line":1,"character":2}}`, http.StatusOK},
		{"position may be omitted", `{"path":"a.go"}`, http.StatusOK},
		{"path is required", `{"position":{"line":1}}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, bindStatus[request.Position](t, tt.body))
		})
	}
}
