package extension_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func (r *rig) stageWidened(
	t *testing.T,
	edit func(manifest string) string,
) {
	t.Helper()
	staged, err := r.installAt(t, nextVersion, func(manifest string) string {
		return edit(widened(manifest))
	})
	require.NoError(t, err)
	require.NotNil(t, staged.Staged)
}

func TestAccept_AppliesTheStagedUpdate(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)

	require.NoError(t, r.ext.Accept(context.Background(), demoID, decision()))

	held := r.held(t)
	require.Equal(t, nextVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.Equal(t, "off", string(held.State))
	granted, err := r.ext.Grants(context.Background(), demoID)
	require.NoError(t, err)
	require.Len(t, granted, 2)
	approved := 0
	for _, item := range granted {
		if string(item.State) == "approved" {
			approved++
		}
	}
	require.Equal(t, 1, approved)
}

func TestAccept_SwapsTheLiveContributionsOfAnEnabledExtension(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, renamed)

	require.NoError(t, r.ext.Accept(context.Background(), demoID, decision()))

	entries := r.reg.Contributions().Entries
	require.Len(t, entries, 1)
	require.Equal(t, "Demo Two", entries[0].Name)
	require.NoError(t, r.callTimes(t, 1))
}

func TestAccept_DrainsTheRunningInstancesFirst(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	require.NoError(t, r.callTimes(t, 1))
	r.stageWidened(t, identity)
	opened := r.guest.instances()

	require.NoError(t, r.ext.Accept(context.Background(), demoID, decision()))
	require.NoError(t, r.callTimes(t, 1))

	require.Equal(t, opened+1, r.guest.instances())
}

func TestAccept_NothingStaged(t *testing.T) {
	r := newRig(t)
	r.install(t)

	require.Error(t, r.ext.Accept(context.Background(), demoID, decision()))
	require.Error(t, r.ext.Accept(context.Background(), "ghost", decision()))
}
