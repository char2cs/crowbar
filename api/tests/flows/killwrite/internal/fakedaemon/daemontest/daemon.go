package daemontest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/persist"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

func New(
	t *testing.T,
	names ...string,
) *serving.Daemon {
	t.Helper()
	t.Chdir(t.TempDir())
	behaviour, err := flags.Parse(strings.Join(append([]string{flags.ScriptName}, names...), flags.ScriptSplit))
	require.NoError(t, err)
	store, err := persist.Load(behaviour)
	require.NoError(t, err)
	return &serving.Daemon{Behaviour: behaviour, Store: store}
}

func Call(
	t *testing.T,
	routes http.Handler,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	routes.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body)))
	return recorder
}

func Data[T any](
	t *testing.T,
	recorder *httptest.ResponseRecorder,
) (
	out T,
) {
	t.Helper()
	var envelope struct {
		Data T `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	return envelope.Data
}
