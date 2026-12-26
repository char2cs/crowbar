package double_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/double"
)

func TestMcpEngineAnswersTheThreadWithItsRunner(t *testing.T) {
	tests := []struct {
		action string
		want   string
	}{
		{"home.thread.get", `{"data":{"liveRunnerId":"seg-9"}}`},
		{"space.list", `{}`},
	}
	for _, tc := range tests {
		t.Run(tc.action, func(t *testing.T) {
			stub := double.McpEngine{Runner: "seg-9"}
			request, err := stub.Resolve(daemon.V1, tc.action, nil)
			require.NoError(t, err)
			require.Equal(t, "GET", request.Method)
			response, err := stub.Do(context.Background(), request)
			require.NoError(t, err)
			require.Equal(t, tc.want, string(response.Body))
		})
	}
}
