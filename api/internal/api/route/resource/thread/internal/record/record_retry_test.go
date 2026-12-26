package record_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadview"
)

func TestRetry(t *testing.T) {
	tests := []struct {
		name        string
		space       string
		err         error
		wantStatus  int
		wantRetried string
	}{
		{name: "accepts the retry", space: spaceID, wantStatus: http.StatusAccepted, wantRetried: threadID},
		{name: "a thread of another space is not found", space: "other", wantStatus: http.StatusNotFound},
		{name: "failure keeps its status", space: spaceID, err: errEngine, wantStatus: http.StatusInternalServerError, wantRetried: threadID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.records[threadID] = threadview.View{ID: threadID, Space: tt.space}
			fake.retryErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPost, "/"+threadID+"/retry", "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantRetried, fake.retried)
		})
	}
}
