package touch_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/fakerig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
	"github.com/char2cs/crowbar/api/tests/flows/variant/stage"
	"github.com/char2cs/crowbar/api/tests/flows/variant/touch"
)

func TestKeysWithoutAShellReportErrNoShell(t *testing.T) {
	tests := []struct {
		name string
		step script.Step
	}{
		{name: "key", step: script.Step{Key: "mod+n"}},
		{name: "type", step: script.Step{Type: "hello"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, fakerig.RunWithoutShell(tc.step), desk.ErrNoShell)
		})
	}
}

func TestTypedTextNamesWhatTheFixturesMade(t *testing.T) {
	session := stage.Session{Scope: ledger.NewScope(""), Shell: desk.Shell{}}
	rig := fakerig.New()
	session.Shell.Keys = rig
	session.Scope.Set("host.old.url", "https://127.0.0.1:4000")
	require.NoError(t, touch.TypeText(context.Background(), session, "${host.old.url}"))
	require.Equal(t, []string{"type:https://127.0.0.1:4000"}, rig.Ops())
	require.ErrorIs(t, touch.TypeText(context.Background(), session, "${unknown}"), ledger.ErrUnresolved)
}
