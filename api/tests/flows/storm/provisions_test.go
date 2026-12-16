package storm_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

func TestPromptRoutesSettleOnceTheTurnEnds(t *testing.T) {
	for _, action := range []string{"home.thread.prompt", "thread.prompt"} {
		t.Run(action, func(t *testing.T) {
			stub := &answeringEngine{answers: map[string]string{"/home.thread.get": `{"data":{"working":false,"liveRunnerId":""}}`}}

			_, err := storm.Provisions()[action].Settle(context.Background(), storm.Env{Caller: stub, Resolver: stub}, storm.World{})

			require.NoError(t, err)
			require.Contains(t, stub.called, "/home.thread.get")
		})
	}
}
