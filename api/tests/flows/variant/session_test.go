package variant_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

type labelledCommands struct{ label string }

func (labelledCommands) Run(
	context.Context,
	string,
	...string,
) (
	client.CLIResult,
	error,
) {
	return client.CLIResult{}, nil
}

type targetCase struct {
	name      string
	host      string
	wantLabel string
	wantErr   error
}

func checkTarget(
	t *testing.T,
	session variant.Session,
	tc targetCase,
) {
	t.Helper()
	got, err := session.Target(tc.host)
	require.ErrorIs(t, err, tc.wantErr)
	if tc.wantErr == nil {
		labelled, ok := got.Commands.(labelledCommands)
		require.True(t, ok)
		require.Equal(t, tc.wantLabel, labelled.label)
	}
}

func TestSession_Target(t *testing.T) {
	session := variant.Session{
		Commands: labelledCommands{label: "main"},
		Hosts:    map[string]variant.Host{"remote": {Commands: labelledCommands{label: "remote"}}},
	}
	tests := []targetCase{
		{name: "the main engine", wantLabel: "main"},
		{name: "a declared host", host: "remote", wantLabel: "remote"},
		{name: "an unknown host", host: "ghost", wantErr: variant.ErrUnknownHost},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkTarget(t, session, tc)
		})
	}
}
