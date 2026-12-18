package presence_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/presence"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func TestPresenceMember_JoiningTwiceCountsOnce(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewPresenceMember(rig.presence)

	require.NoError(t, member.Join(t.Context(), threadScope("th1")))
	require.NoError(t, member.Join(t.Context(), threadScope("th1")))

	assert.JSONEq(t, `{"viewers":1}`, string(rig.presence.Rows()[0].Data))
}

func TestPresenceMember_CloseReleasesEveryCountAfterAnAbnormalDisconnect(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewPresenceMember(rig.presence)
	other := presence.NewPresenceMember(rig.presence)
	require.NoError(t, member.Join(t.Context(), spaceOne()))
	require.NoError(t, member.Join(t.Context(), threadScope("th1")))
	require.NoError(t, member.Join(t.Context(), threadScope("th2")))
	require.NoError(t, other.Join(t.Context(), threadScope("th2")))

	member.Close(t.Context())

	assert.Equal(t, []event.Name{event.SpaceOpened, event.ThreadOpened, event.ThreadOpened, event.SpaceClosed}, rig.emitter.names())
	assert.ElementsMatch(t, []string{"viewed:th1", "viewed:th2", "unviewed:th1"}, rig.runs.calls)
	rows := rig.presence.Rows()
	require.Len(t, rows, 1)
	assert.Equal(t, "th2", rows[0].ID)
}

func TestPresenceMember_LeaveIsOwnPerMember(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewPresenceMember(rig.presence)
	stranger := presence.NewPresenceMember(rig.presence)
	require.NoError(t, member.Join(t.Context(), spaceOne()))

	stranger.Leave(t.Context(), spaceOne())
	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
	member.Leave(t.Context(), spaceOne())

	assert.Equal(t, []event.Name{event.SpaceOpened, event.SpaceClosed}, rig.emitter.names())
}

func TestPresenceMember_ClosedMemberRefusesToJoin(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewPresenceMember(rig.presence)
	member.Close(t.Context())

	err := member.Join(t.Context(), spaceOne())

	require.ErrorIs(t, err, presence.ErrMemberClosed)
	assert.Empty(t, rig.emitter.names())
}

func TestPresenceMember_FailedJoinIsNotRemembered(t *testing.T) {
	rig := newPresenceRig()
	member := presence.NewPresenceMember(rig.presence)
	rig.emitter.err = assert.AnError
	require.Error(t, member.Join(t.Context(), spaceOne()))
	rig.emitter.err = nil

	require.NoError(t, member.Join(t.Context(), spaceOne()))

	assert.Equal(t, []event.Name{event.SpaceOpened}, rig.emitter.names())
}
