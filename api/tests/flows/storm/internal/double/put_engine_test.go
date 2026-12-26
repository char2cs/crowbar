package double_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
)

func TestPutEngineCountsProbesAndReportsTheValue(t *testing.T) {
	tests := []struct {
		name    string
		growing bool
		want    string
	}{
		{"flat value resets on each probe", false, `{"value":1}`},
		{"growing value accumulates", true, `{"value":2}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stub := &double.PutEngine{Growing: tc.growing}
			probeTwice(t, stub)
			request, err := stub.Resolve(daemon.V1, "probe.get", nil)
			require.NoError(t, err)
			response, err := stub.Do(context.Background(), request)
			require.NoError(t, err)
			require.Equal(t, tc.want, string(response.Body))
		})
	}
}

func TestPutEngineCreatesSeedSpaces(t *testing.T) {
	stub := &double.PutEngine{}
	request, err := stub.Resolve(daemon.V1, "space.create", nil)
	require.NoError(t, err)
	response, err := stub.Do(context.Background(), request)
	require.NoError(t, err)
	require.Equal(t, 201, response.Status)
}

func probeTwice(
	t *testing.T,
	stub *double.PutEngine,
) {
	t.Helper()
	for _, action := range []string{"probe", "probe"} {
		request, err := stub.Resolve(daemon.V1, action, nil)
		require.NoError(t, err)
		require.Equal(t, "PUT", request.Method)
		_, err = stub.Do(context.Background(), request)
		require.NoError(t, err)
	}
}
