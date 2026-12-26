package client

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestPostJSON_DecodesErrorEnvelope(t *testing.T) {
	socket := unixTestServer(t, func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_ = json.NewEncoder(w).Encode(Envelope[map[string]string]{Success: false, Error: "nope"})
	})
	if _, err := PostJSON[map[string]string](socket, "/x"); err == nil {
		t.Fatal("expected an error for a refused envelope")
	}
}

func unixTestServer(
	t *testing.T,
	handler http.HandlerFunc,
) string {
	t.Helper()
	return testutil.ServeUnix(t, handler)
}
