package refuse_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
)

func TestExtOffRefusesAnActionAddressedToTheOwner(t *testing.T) {
	r := double.NewRig()
	r.Replies["/extension.action"] = client.Response{Status: 503, Body: []byte(`{"success":false,"error":"workflow is off","code":"unavailable"}`)}
	addressed := double.Post("extension.action")
	addressed.Post.Args = map[string]any{"id": "workflow"}
	steps := []script.Step{double.Post("space.create"), addressed, double.Post("thread.create")}
	job := double.JobOf(condition.VariantExtOff, steps, []script.Check{{Stream: "x"}}, arrange.Fixture{Extension: "sample"})

	require.NoError(t, play.NewPlayer(engine.V1, r).Execute(context.Background(), job))
	require.Contains(t, r.Ops(), "do:/extension.action")
	require.NotContains(t, r.Ops(), "do:/thread.create")
}

func TestExtOffExpectsTheOwnersActionsToBeRefused(t *testing.T) {
	refusal := client.Response{Status: 503, Body: []byte(`{"success":false,"error":"git is off","code":"unavailable"}`)}
	tests := []struct {
		name    string
		reply   client.Response
		wantErr error
		wantOps []string
	}{
		{name: "a refusal ends the flow without then", reply: refusal, wantOps: []string{"do:/git.action"}},
		{name: "a call that went through", reply: client.Response{Status: 200, Body: []byte(`{"data":{}}`)}, wantErr: refuse.ErrNotRefused},
		{name: "another failure", reply: client.Response{Status: 503, Body: []byte(`{"success":false,"error":"busy","code":"unavailable"}`)}, wantErr: refuse.ErrNotRefused},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := double.NewRig()
			r.Replies["/git.action"] = tc.reply
			steps := []script.Step{double.Post("space.create"), double.Post("git.action"), double.Post("thread.create")}
			job := double.JobOf(condition.VariantExtOff, steps, []script.Check{{Stream: "x"}})
			require.ErrorIs(t, play.NewPlayer(engine.V1, r).Execute(context.Background(), job), tc.wantErr)
			require.Subset(t, r.Ops(), tc.wantOps)
			require.NotContains(t, r.Ops(), "do:/thread.create")
			require.NotContains(t, r.Ops(), "read:x")
		})
	}
}
