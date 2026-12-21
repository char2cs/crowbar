package serving_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/model"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

func TestDaemon_ServeMapsErrorsToStatuses(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		status int
	}{
		{name: "success", status: http.StatusOK},
		{name: "refused", err: serving.ErrRefused, status: http.StatusConflict},
		{name: "unknown space", err: model.ErrNoSpace, status: http.StatusNotFound},
		{name: "anything else", err: errors.New("boom"), status: http.StatusInternalServerError},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.status, serveStatus(t, tc.err))
		})
	}
}

func TestDaemon_LockedRunsTheHandler(t *testing.T) {
	recorder := httptest.NewRecorder()
	ran := false
	handler := (&serving.Daemon{}).Locked(func(
		http.ResponseWriter,
		*http.Request,
	) error {
		ran = true
		return nil
	})

	handler(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	require.True(t, ran)
}

func serveStatus(
	t *testing.T,
	failure error,
) int {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler := (&serving.Daemon{}).Serve(func(
		http.ResponseWriter,
		*http.Request,
	) error {
		return failure
	})
	handler(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
	return recorder.Code
}
