package suite_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/suite"
)

func TestPromptRoutesSettleOnceTheTurnEnds(t *testing.T) {
	for _, action := range []string{"home.thread.prompt", "thread.prompt"} {
		t.Run(action, func(t *testing.T) {
			stub := &answeringEngine{answers: map[string]string{"/home.thread.get": `{"data":{"working":false,"liveRunnerId":""}}`}}

			_, err := suite.Provisions()[action].Settle(context.Background(), link.Env{Caller: stub, Resolver: stub}, scene.World{})

			require.NoError(t, err)
			require.Contains(t, stub.called, "/home.thread.get")
		})
	}
}
