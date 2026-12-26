package request_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/capability/lsp/internal/request"
)

func TestPathRequestBinding(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"path", `{"path":"a.go"}`, http.StatusOK},
		{"path is required", `{}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, bindStatus[request.Path](t, tt.body))
		})
	}
}
