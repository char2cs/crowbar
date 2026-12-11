package thread_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHandoff(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"answers the assembled context under the handoff field", nil, http.StatusOK, `"handoff":"=== HANDED-OFF CONTEXT ==="`},
		{"reports a usecase failure", errors.New("ledger"), http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			artifacts := &fakeArtifacts{handoff: "=== HANDED-OFF CONTEXT ===", err: tt.err}
			engine := feedEngine(t, &fakeFeeds{}, artifacts, &fakeSlash{})

			rec := serve(t, engine, http.MethodGet, "/"+threadID+"/handoff", "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
