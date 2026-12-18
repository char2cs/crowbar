package double

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func WriteBody(
	body string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = w.Write([]byte(body))
	}
}

func RefuseWith(
	status int,
	message string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		http.Error(w, message, status)
	}
}

func ServeEngine(
	t *testing.T,
	health string,
	stats http.HandlerFunc,
) client.Endpoint {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", WriteBody(health))
	mux.HandleFunc("/testhooks/stats", stats)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	require.NoError(t, err)
	return endpoint
}

func EngineStub(
	t *testing.T,
	stats int,
) client.Endpoint {
	t.Helper()
	handler := WriteBody(`{"goroutines":120,"expiredLeases":1}`)
	if stats != http.StatusOK {
		handler = RefuseWith(stats, "down")
	}
	return ServeEngine(t, `{"data":{"status":"ok","pid":4242,"chatDeadLetters":3}}`, handler)
}
