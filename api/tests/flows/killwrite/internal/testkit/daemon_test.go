package testkit_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
)

func TestNewDaemon_ParsesTheBehaviourFlags(t *testing.T) {
	d := testkit.NewDaemon(t, serving.Torn)

	require.True(t, d.Behaviour.Torn)
	require.NotNil(t, d.Store)
}

func TestCallAndData_RoundTripAnEnvelope(t *testing.T) {
	written := make(chan error, 1)
	routes := http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, err := w.Write([]byte(`{"data":["a"]}`))
		written <- err
	})

	recorder := testkit.Call(t, routes, http.MethodGet, "/", "")

	require.NoError(t, <-written)
	require.Equal(t, []string{"a"}, testkit.Data[[]string](t, recorder))
}
