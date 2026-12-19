package request_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/playbook"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
)

func TestRunnerMCPStepTakesTheSpaceFromItsArgument(t *testing.T) {
	r := fakerig.New()
	r.Sequence = []string{`{"token":"tok-2"}`, `{"data":{}}`}
	step := runnerStep(mcpAction, map[string]any{"chat": "c1", "space": "sp-9", "method": "tools/list"})
	job := playbook.Job(condition.VariantSteady, []script.Step{step}, []script.Check{{Stream: "x"}})

	require.NoError(t, play.NewActor(daemon.V1, r).Execute(context.Background(), job))

	require.Len(t, r.Requests, 2)
	require.Equal(t, "/v1/spaces/sp-9/threads/c1", r.Requests[0].Query.Get("chat"))
	require.Equal(t, "/"+mcpAction, r.Requests[1].Path)
	require.Equal(t, "tok-2", r.Requests[1].Header.Get("X-Crowbar-Runner-Token"))
	require.Equal(t, map[string]any{"method": "tools/list"}, r.Args[mcpAction])
}
