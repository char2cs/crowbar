package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

func TestInSpaceGuardsEveryThreadRoute(t *testing.T) {
	tests := []struct {
		name       string
		record     model.ThreadView
		err        error
		wantStatus int
		wantDelete string
	}{
		{"thread of the space passes", model.ThreadView{ID: threadID, Space: spaceID}, nil, http.StatusOK, threadID},
		{"thread of another space is not found", model.ThreadView{ID: threadID, Space: "other"}, nil, http.StatusNotFound, ""},
		{"lookup failure is reported", model.ThreadView{}, errEngine, http.StatusInternalServerError, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.records[threadID] = tt.record
			fake.err = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodDelete, "/"+threadID, "")

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantDelete, fake.deleted)
		})
	}
}
