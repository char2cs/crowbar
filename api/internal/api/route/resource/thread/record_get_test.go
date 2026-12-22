package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
)

func TestGet(t *testing.T) {
	tests := []struct {
		name       string
		snapshot   threadview.View
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			"serves the thread with its runtime facts",
			threadview.View{ID: threadID, Space: spaceID, Title: "Fix", Version: 7, Phase: "live"},
			nil, http.StatusOK, `"version":7`,
		},
		{
			"working thread is marked working",
			busySnapshot(),
			nil, http.StatusOK, `"working":true`,
		},
		{
			"thread of another space is not found",
			threadview.View{ID: threadID, Space: "other"},
			nil, http.StatusNotFound, "not_found",
		},
		{"failure is reported", threadview.View{}, errEngine, http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.snapshots[threadID] = tt.snapshot
			fake.err = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodGet, "/"+threadID, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func busySnapshot() (
	snapshot threadview.View,
) {
	snapshot = threadview.View{ID: threadID, Space: spaceID, Working: true}
	return snapshot
}
