package settinghost_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/folderhost/foldertest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/settinghost"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/settinghost/settingtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/storagehost/storagetest"
)

func TestSettingsGet(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		open  func() context.Context
		want  *string
		asked []string
	}{
		{name: "own key in the call's space", key: "git.mode", open: storagetest.CallContext, want: foldertest.Ptr("squash"), asked: []string{"git.mode@space-1"}},
		{name: "own key outside a call has no space", key: "git.mode", open: context.Background, want: foldertest.Ptr("squash"), asked: []string{"git.mode@"}},
		{name: "own key that is unset is none", key: "git.other", open: storagetest.CallContext, asked: []string{"git.other@space-1"}},
		{name: "another extension's key is none and never read", key: "other.mode", open: storagetest.CallContext},
		{name: "a core key is none and never read", key: "terminal.shell", open: storagetest.CallContext},
		{name: "a malformed key is none", key: "git", open: storagetest.CallContext},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &settingtest.FakeSettings{Values: map[setting.Key]string{"git.mode": "squash", "other.mode": "x", "terminal.shell": "zsh"}}

			got, err := settinghost.New(storagetest.Owner, reader).Get(tt.open(), tt.key)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.Equal(t, tt.asked, reader.Asked)
		})
	}
}

func TestSettingsGetSurfacesReadFailures(t *testing.T) {
	reader := &settingtest.FakeSettings{Failure: errors.New("disk")}

	_, err := settinghost.New(storagetest.Owner, reader).Get(storagetest.CallContext(), "git.mode")

	require.ErrorIs(t, err, reader.Failure)
}
