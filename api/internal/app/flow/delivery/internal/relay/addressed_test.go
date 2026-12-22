package relay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestAddressedFacts(t *testing.T) {
	mine := []byte(`{"owner":"git"}`)
	theirs := []byte(`{"owner":"other"}`)
	tests := []struct {
		name string
		fact event.Fact
		want bool
	}{
		{name: "a created folder of its own", fact: event.Fact{ID: "e", Name: event.FolderCreated, Target: "repo", Payload: mine}, want: true},
		{name: "a changed folder of its own", fact: event.Fact{ID: "e", Name: event.FolderChanged, Target: "repo", Payload: mine}, want: true},
		{name: "a deleted folder of its own", fact: event.Fact{ID: "e", Name: event.FolderDeleted, Target: "repo", Payload: mine}, want: true},
		{name: "a created folder of another", fact: event.Fact{ID: "e", Name: event.FolderCreated, Target: "repo", Payload: theirs}},
		{name: "a changed folder of another", fact: event.Fact{ID: "e", Name: event.FolderChanged, Target: "repo", Payload: theirs}},
		{name: "a deleted folder of another", fact: event.Fact{ID: "e", Name: event.FolderDeleted, Target: "repo", Payload: theirs}},
		{name: "a folder fact naming no owner", fact: event.Fact{ID: "e", Name: event.FolderChanged, Target: "repo"}},
		{name: "a setting of its own", fact: event.Fact{ID: "e", Name: event.SettingChanged, Target: "git.key"}, want: true},
		{name: "a setting of another", fact: event.Fact{ID: "e", Name: event.SettingChanged, Target: "other.key"}},
		{name: "a global setting", fact: event.Fact{ID: "e", Name: event.SettingChanged, Target: "theme"}},
		{name: "a permission granted to it", fact: event.Fact{ID: "e", Name: event.PermissionGranted, Target: "git"}, want: true},
		{name: "a permission granted to another", fact: event.Fact{ID: "e", Name: event.PermissionGranted, Target: "other"}},
		{name: "a thread fact", fact: event.Fact{ID: "e", Name: event.ThreadMoved, Target: "t1"}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.roster.subs[gitID] = []event.Name{tc.fact.Name}
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact))

			assert.Equal(t, tc.want, len(rig.extensions.sent)+len(rig.extensions.announced) == 1)
		})
	}
}
