package event_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestName_SignalsAreExactlyTheCoalescedOnes(t *testing.T) {
	cases := []struct {
		name   event.Name
		spelt  string
		signal bool
	}{
		{event.SpaceOpened, "space.opened", false},
		{event.SpaceClosed, "space.closed", false},
		{event.SpaceChanged, "space.changed", false},
		{event.SpaceDeleted, "space.deleted", false},
		{event.FolderCreated, "folder.created", false},
		{event.FolderChanged, "folder.changed", false},
		{event.FolderDeleted, "folder.deleted", false},
		{event.ThreadCreated, "thread.created", false},
		{event.ThreadChanged, "thread.changed", false},
		{event.ThreadMoved, "thread.moved", false},
		{event.ThreadPlaced, "thread.placed", false},
		{event.ThreadOpened, "thread.opened", false},
		{event.ThreadClosed, "thread.closed", false},
		{event.ThreadDeleted, "thread.deleted", false},
		{event.ThreadMoveDue, "thread.move-due", false},
		{event.SettingChanged, "setting.changed", false},
		{event.ExtensionChanged, "extension.changed", false},
		{event.ExtensionActivated, "extension.activated", false},
		{event.PermissionGranted, "permission.granted", false},
		{event.OperationChanged, "operation.changed", false},
		{event.OperationLapsed, "operation.lapsed", false},
		{event.FsChanged, "fs.changed", true},
		{event.DecorationsChanged, "decorations.changed", true},
		{event.SlotChanged, "slot.changed", true},
		{event.Timer, "timer", true},
		{event.Diagnostics, "diagnostics", true},
		{event.Resync, "resync", false},
	}
	for _, tc := range cases {
		t.Run(tc.spelt, func(t *testing.T) {
			assert.Equal(t, tc.spelt, tc.name.String())
			assert.Equal(t, tc.signal, tc.name.IsSignal())
			assert.True(t, tc.name.IsEngine())
		})
	}
}

func TestName_AnExtensionsOwnNameIsNotTheEngines(t *testing.T) {
	cases := []struct {
		name string
		in   event.Name
	}{
		{name: "an extension prefix", in: "git.pushed"},
		{name: "an interface event", in: "crowbar:folder/row.changed"},
		{name: "empty", in: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.False(t, tc.in.IsEngine())
		})
	}
}

func TestName_OnlyTheEnginesOwnPlacementFactIsInternal(t *testing.T) {
	cases := []struct {
		name event.Name
		want bool
	}{
		{event.ThreadPlaced, true},
		{event.ThreadMoved, false},
		{event.SpaceChanged, false},
		{"git.pushed", false},
	}
	for _, tc := range cases {
		t.Run(tc.name.String(), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.name.IsInternal())
		})
	}
}

func TestTimerNameTellsTheEntriesApart(t *testing.T) {
	assert.Equal(t, event.Name("timer:poll"), event.TimerName("poll"))
	assert.False(t, event.TimerName("poll").IsEngine())
}
