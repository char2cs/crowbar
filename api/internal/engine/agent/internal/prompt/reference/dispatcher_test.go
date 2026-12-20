package reference_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/reference"
)

func newDispatcher(
	home string,
	homeErr error,
) *reference.Dispatcher {
	return reference.NewDispatcher(
		func() (
			string,
			error,
		) {
			return home, homeErr
		},
		func(
			root,
			_ string,
		) string {
			return filepath.Join(root, "attachments")
		},
	)
}

func TestDispatcherDispatchResolvesReferencesUnderTheHome(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(home, "attachments"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, "attachments", "a.png"), []byte("x"), 0o600))
	stored := filepath.ToSlash(filepath.Join(home, "attachments", "a.png"))
	tests := []struct {
		name    string
		text    string
		want    string
		homeErr error
	}{
		{name: "a stored file", text: "[a](chats/" + threadID + "/attachments/a.png)", want: "[a](" + stored + ")"},
		{name: "plain text", text: "plain", want: "plain"},
		{name: "no home", text: "plain", homeErr: errors.New("no home")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := newDispatcher(home, tc.homeErr).Dispatch(threadID, tc.text)

			require.ErrorIs(t, err, tc.homeErr)
			assert.Equal(t, tc.want, got)
		})
	}
}
