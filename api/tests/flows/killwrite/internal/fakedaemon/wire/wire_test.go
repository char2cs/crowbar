package wire_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/wire"
)

func TestReply_WrapsDataInAnEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()

	require.NoError(t, wire.Reply(recorder, []string{"a"}))

	require.JSONEq(t, `{"data":["a"]}`, recorder.Body.String())
}

func TestAck_ReportsOK(t *testing.T) {
	recorder := httptest.NewRecorder()

	require.NoError(t, wire.Ack(recorder))

	require.JSONEq(t, `{"data":{"ok":true}}`, recorder.Body.String())
}

func TestDecode_ReadsTheRequestBody(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"id":"x"}`))

	body, err := wire.Decode[struct {
		ID string `json:"id"`
	}](request)

	require.NoError(t, err)
	require.Equal(t, "x", body.ID)
}

func TestDecode_RejectsMalformedBodies(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{`))

	_, err := wire.Decode[map[string]any](request)

	require.Error(t, err)
}
