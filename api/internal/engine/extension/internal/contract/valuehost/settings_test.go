package valuehost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/valuehost"
)

type fakeSettings struct {
	values  map[setting.Key]string
	asked   []string
	failure error
}

func (f *fakeSettings) Get(
	_ context.Context,
	key setting.Key,
	spaceID string,
) (
	value setting.Value,
	found bool,
	err error,
) {
	f.asked = append(f.asked, string(key)+"@"+spaceID)
	raw, found := f.values[key]
	return setting.Value{Key: key, Space: spaceID, Raw: raw}, found, f.failure
}

func TestSettingsGet(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		open  func() context.Context
		want  *string
		asked []string
	}{
		{name: "own key in the call's space", key: "git.mode", open: callContext, want: ptr("squash"), asked: []string{"git.mode@space-1"}},
		{name: "own key outside a call has no space", key: "git.mode", open: context.Background, want: ptr("squash"), asked: []string{"git.mode@"}},
		{name: "own key that is unset is none", key: "git.other", open: callContext, asked: []string{"git.other@space-1"}},
		{name: "another extension's key is none and never read", key: "other.mode", open: callContext},
		{name: "a core key is none and never read", key: "terminal.shell", open: callContext},
		{name: "a malformed key is none", key: "git", open: callContext},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &fakeSettings{values: map[setting.Key]string{"git.mode": "squash", "other.mode": "x", "terminal.shell": "zsh"}}

			got, err := valuehost.NewSettings(owner, reader).Get(tt.open(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.asked, reader.asked)
		})
	}
}

func TestSettingsGetSurfacesReadFailures(t *testing.T) {
	reader := &fakeSettings{failure: errors.New("disk")}

	_, err := valuehost.NewSettings(owner, reader).Get(callContext(), "git.mode")

	require.ErrorIs(t, err, reader.failure)
}
