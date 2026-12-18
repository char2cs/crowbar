package daemontest_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/daemontest"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
)

func TestNew_ParsesTheBehaviourFlags(t *testing.T) {
	d := daemontest.New(t, flags.Torn)

	require.True(t, d.Behaviour.Torn)
	require.NotNil(t, d.Store)
}

func TestCallAndData_RoundTripAnEnvelope(t *testing.T) {
	routes := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, err := w.Write([]byte(`{"data":["a"]}`))
		require.NoError(t, err)
	})

	recorder := daemontest.Call(t, routes, http.MethodGet, "/", "")

	require.Equal(t, []string{"a"}, daemontest.Data[[]string](t, recorder))
}
