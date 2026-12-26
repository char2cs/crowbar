package thread_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

var errEngine = errors.New("engine failed")

func TestReadRoutes(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantBody string
	}{
		{"list", "", `"title":"Fix"`},
		{"get", "/" + threadID, `"id":"` + threadID + `"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, newFake()), http.MethodGet, tt.path, "")

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
