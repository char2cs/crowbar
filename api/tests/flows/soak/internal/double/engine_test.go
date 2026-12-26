package double_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestHandlersAnswerWithTheirBodyOrStatus(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus int
		wantBody   string
	}{
		{"write body", double.WriteBody("hello"), http.StatusOK, "hello"},
		{"refuse with", double.RefuseWith(http.StatusForbidden, "no"), http.StatusForbidden, "no\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			tc.handler(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
			require.Equal(t, tc.wantStatus, recorder.Code)
			require.Equal(t, tc.wantBody, recorder.Body.String())
		})
	}
}

func statusOf(
	t *testing.T,
	endpoint client.Endpoint,
	path string,
) int {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endpoint.URL(path), nil)
	require.NoError(t, err)
	response, err := endpoint.HTTPClient().Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	return response.StatusCode
}

func TestEngineStubServesHealthAndStats(t *testing.T) {
	tests := []struct {
		name  string
		stats int
		want  int
	}{
		{"stats ok", http.StatusOK, http.StatusOK},
		{"stats refused", http.StatusServiceUnavailable, http.StatusServiceUnavailable},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			endpoint := double.EngineStub(t, tc.stats)
			require.Equal(t, http.StatusOK, statusOf(t, endpoint, "/v1/health"))
			require.Equal(t, tc.want, statusOf(t, endpoint, "/testhooks/stats"))
		})
	}
}
