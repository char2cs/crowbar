package double

import (
	"net/http"
	"net/http/httptest"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Reporter interface {
	Helper()
	Cleanup(func())
	Fatalf(format string, args ...any)
}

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
	t Reporter,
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
	if err != nil {
		t.Fatalf("serve engine: %v", err)
	}
	return endpoint
}

func EngineStub(
	t Reporter,
	stats int,
) client.Endpoint {
	t.Helper()
	handler := WriteBody(`{"goroutines":120,"expiredLeases":1}`)
	if stats != http.StatusOK {
		handler = RefuseWith(stats, "down")
	}
	return ServeEngine(t, `{"data":{"status":"ok","pid":4242,"chatDeadLetters":3}}`, handler)
}
