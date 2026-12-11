package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestRow(t *testing.T) {
	tests := []struct {
		name       string
		seq        string
		err        error
		wantStatus int
		wantSeq    int64
	}{
		{"answers a whole row", "7", nil, http.StatusOK, 7},
		{"refuses a non numeric seq", "x", nil, http.StatusBadRequest, 0},
		{"unknown row is not found", "7", problem.ErrNotFound, http.StatusNotFound, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			feeds := &fakeFeeds{err: tt.err}
			engine := feedEngine(t, feeds, &fakeArtifacts{}, &fakeSlash{})

			rec := serve(t, engine, http.MethodGet, "/"+threadID+"/rows/"+tt.seq, "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantSeq, feeds.seq)
		})
	}
}
