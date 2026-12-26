package double

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func WriteBody(
	body string,
) http.HandlerFunc {
	return func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		if _, err := w.Write([]byte(body)); err != nil {
			slog.Debug("soak double: write body: the client is gone", "error", err)
		}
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
	tb testing.TB,
	health string,
	stats http.HandlerFunc,
) client.Endpoint {
	tb.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/health", WriteBody(health))
	mux.HandleFunc("/testhooks/stats", stats)
	server := httptest.NewServer(mux)
	tb.Cleanup(server.Close)
	endpoint, err := client.NewEndpoint(server.URL)
	if err != nil {
		tb.Fatalf("serve engine: %v", err)
	}
	return endpoint
}

func EngineStub(
	tb testing.TB,
	stats int,
) client.Endpoint {
	tb.Helper()
	handler := WriteBody(`{"goroutines":120,"expiredLeases":1}`)
	if stats != http.StatusOK {
		handler = RefuseWith(stats, "down")
	}
	return ServeEngine(tb, `{"data":{"status":"ok","pid":4242,"chatDeadLetters":3}}`, handler)
}
