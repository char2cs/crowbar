package placement_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCancelMove(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantCall   [2]string
	}{
		{"cancels with a reason", `{"reason":"changed my mind"}`, nil, http.StatusOK, [2]string{threadID, "changed my mind"}},
		{"cancels without a body", "", nil, http.StatusOK, [2]string{threadID, ""}},
		{"malformed body is refused", `{`, nil, http.StatusBadRequest, [2]string{}},
		{"failure is reported", "", errEngine, http.StatusInternalServerError, [2]string{threadID, ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.mutateErr = tt.err

			rec := serve(t, newEngine(t, fake), http.MethodPost, "/"+threadID+"/move/cancel", tt.body)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantCall, fake.cancelled)
		})
	}
}
