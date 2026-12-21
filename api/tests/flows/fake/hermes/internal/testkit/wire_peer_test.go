package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestWirePeerCreateAndSubmit(t *testing.T) {
	tests := []struct {
		name    string
		servers []string
	}{
		{name: "no servers"},
		{name: "one server", servers: []string{"crw"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := testkit.NewRig(t, testkit.BasicScript)
			session := rig.Client.Create(tc.servers...)
			require.NotEmpty(t, session)
			require.Nil(t, testkit.ErrorOf(rig.Client.Submit(session, "go")))
			require.Equal(t, "message.complete", rig.Client.Until("message.complete")[3]["type"])
		})
	}
}

func TestWirePeerAnswersServerRequests(t *testing.T) {
	rig := testkit.NewRig(t, "steps:\n  - do: ask\n    message: ok?\n")
	session := rig.Client.Create()
	require.Nil(t, testkit.ErrorOf(rig.Client.Submit(session, "go")))
	request := rig.Client.NextRequest()
	rig.Client.Answer(request, map[string]any{"answer": "yes"})
	require.NotEmpty(t, rig.Client.Until("message.complete"))
}

func TestWirePeerNextEventReportsAClosedStream(t *testing.T) {
	rig := testkit.NewRig(t, testkit.BasicScript)
	require.NoError(t, rig.Client.WS.Close())
	_, open := rig.Client.NextEvent()
	require.False(t, open)
}
