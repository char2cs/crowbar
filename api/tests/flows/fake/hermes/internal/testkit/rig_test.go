package testkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/hermes/internal/testkit"
)

func TestRigDialOpensAnotherConnection(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "basic script", source: testkit.BasicScript},
		{name: "hanging script", source: "steps:\n  - do: hang\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := testkit.NewRig(t, tc.source)
			second := rig.Dial()
			require.NotNil(t, rig.Client)
			require.Equal(t, map[string]any{}, second.Call("client.capabilities", map[string]any{})["result"])
		})
	}
}

func TestRigSlept(t *testing.T) {
	rig := testkit.NewRig(t, "steps:\n  - do: sleep\n    ms: 7\n  - do: text\n    text: hi\n")
	session := rig.Client.Create()
	require.Nil(t, testkit.ErrorOf(rig.Client.Submit(session, "go")))
	rig.Client.Until("message.complete")
	require.NotEmpty(t, rig.Slept())
}
