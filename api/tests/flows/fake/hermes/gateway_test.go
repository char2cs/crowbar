package hermesfake_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	hermesfake "github.com/char2cs/crowbar/api/tests/flows/fake/hermes"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/ambient"
	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestGatewayAnswersCapabilitiesWithAnEmptyResult(t *testing.T) {
	r := testkit.NewRig(t, testkit.BasicScript)

	response := r.Client.Call("client.capabilities", map[string]any{"server_requests": true})

	require.Empty(t, response["result"])
	require.Nil(t, testkit.ErrorOf(response))
}

func TestGatewayListsAnAuthenticatedProviderAndItsModel(t *testing.T) {
	r := testkit.NewRig(t, testkit.BasicScript)

	response := r.Client.Call("model.options", map[string]any{})

	result := testkit.Object(response["result"])
	providers, _ := result["providers"].([]any)
	provider := testkit.Object(providers[0])
	require.Equal(t, true, provider["authenticated"])
	require.Equal(t, []any{"fake-model"}, provider["models"])
	require.Equal(t, "fake", result["provider"])
	require.Equal(t, "fake-model", result["model"])
}

func TestGatewayRefusesAMethodItDoesNotKnow(t *testing.T) {
	r := testkit.NewRig(t, testkit.BasicScript)

	response := r.Client.Call("nope", map[string]any{})

	require.EqualValues(t, -32601, testkit.ErrorOf(response)["code"])
}

func TestGatewayAnnouncesItsEndpointAsOneJSONLine(t *testing.T) {
	r := testkit.NewRig(t, testkit.BasicScript)
	var out bytes.Buffer

	require.NoError(t, r.Gateway.Announce(&out))

	var announced struct {
		URL       string   `json:"url"`
		Protocols []string `json:"protocols"`
	}
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(out.Bytes()), &announced))
	require.Equal(t, r.Gateway.URL(), announced.URL)
	require.True(t, strings.HasPrefix(announced.URL, "ws://"))
	require.Empty(t, announced.Protocols)
}

func TestGatewayRefusesAnEmptyScript(t *testing.T) {
	_, err := hermesfake.NewGateway(t.Context(), script.Script{}, ambient.Deps{})

	require.ErrorIs(t, err, script.ErrEmptyScript)
}

func TestGatewayCloseEndsOpenConnections(t *testing.T) {
	parsed, err := script.Parse([]byte(testkit.BasicScript))
	require.NoError(t, err)
	gateway, err := hermesfake.NewGateway(t.Context(), parsed, ambient.Deps{})
	require.NoError(t, err)
	ws, resp, err := websocket.DefaultDialer.DialContext(t.Context(), gateway.URL(), nil)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	require.NoError(t, gateway.Close())

	_, _, err = ws.ReadMessage()
	require.Error(t, err)
}
