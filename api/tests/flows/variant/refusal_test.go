package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func TestExtOffRefusesAnActionAddressedToTheOwner(t *testing.T) {
	r := newRig()
	r.replies["/extension.action"] = client.Response{Status: 503, Body: []byte(`{"success":false,"error":"workflow is off","code":"unavailable"}`)}
	addressed := post("extension.action")
	addressed.Post.Args = map[string]any{"id": "workflow"}
	steps := []scenario.Step{post("space.create"), addressed, post("thread.create")}
	job := jobOf(scenario.VariantExtOff, steps, []scenario.Check{{Stream: "x"}}, scenario.Fixture{Extension: "sample"})

	require.NoError(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job))
	require.Contains(t, r.ops(), "do:/extension.action")
	require.NotContains(t, r.ops(), "do:/thread.create")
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
		{name: "a call that went through", reply: client.Response{Status: 200, Body: []byte(`{"data":{}}`)}, wantErr: variant.ErrNotRefused},
		{name: "another failure", reply: client.Response{Status: 503, Body: []byte(`{"success":false,"error":"busy","code":"unavailable"}`)}, wantErr: variant.ErrNotRefused},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig()
			r.replies["/git.action"] = tc.reply
			steps := []scenario.Step{post("space.create"), post("git.action"), post("thread.create")}
			job := jobOf(scenario.VariantExtOff, steps, []scenario.Check{{Stream: "x"}})
			require.ErrorIs(t, variant.NewPlayer(daemon.V1, r).Execute(context.Background(), job), tc.wantErr)
			require.Subset(t, r.ops(), tc.wantOps)
			require.NotContains(t, r.ops(), "do:/thread.create")
			require.NotContains(t, r.ops(), "read:x")
		})
	}
}
