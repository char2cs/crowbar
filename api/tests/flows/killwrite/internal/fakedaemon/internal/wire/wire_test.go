package wire

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReply_WrapsDataInAnEnvelope(t *testing.T) {
	recorder := httptest.NewRecorder()

	require.NoError(t, Reply(recorder, []string{"a"}))

	require.JSONEq(t, `{"data":["a"]}`, recorder.Body.String())
}

func TestAck_ReportsOK(t *testing.T) {
	recorder := httptest.NewRecorder()

	require.NoError(t, Ack(recorder))

	require.JSONEq(t, `{"data":{"ok":true}}`, recorder.Body.String())
}

func TestDecode_ReadsTheRequestBody(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{"id":"x"}`))

	body, err := Decode[struct {
		ID string `json:"id"`
	}](request)

	require.NoError(t, err)
	require.Equal(t, "x", body.ID)
}

func TestDecode_RejectsMalformedBodies(t *testing.T) {
	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(`{`))

	_, err := Decode[map[string]any](request)

	require.Error(t, err)
}
