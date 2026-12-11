package slot_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func holdingAnswers() (
	answers map[domain.ExtensionID]answer,
	release chan struct{},
) {
	release = make(chan struct{})
	return map[domain.ExtensionID]answer{
		flowExt:  {release: release},
		repoExt:  {release: release},
		otherExt: {release: release},
	}, release
}

func TestPullPublishesLateAnswersAsSignals(t *testing.T) {
	answers, release := holdingAnswers()
	r := newRig(t, answers, &fakeClock{expired: true})

	got, err := r.flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Equal(t, []domain.ExtensionID{repoExt, flowExt, otherExt}, extensionsOf(got))
	for _, one := range got {
		require.Equal(t, slot.StatusPending, one.Status)
	}
	close(release)
	r.flow.Drain()
	for revision := uint64(1); revision <= 3; revision++ {
		require.Equal(t, event.Signal{Name: event.SlotChanged, Target: spaceID, Revision: revision}, <-r.signals.sent)
	}
}

func TestPullStopsWaitingWhenRequestIsCancelled(t *testing.T) {
	answers, release := holdingAnswers()
	r := newRig(t, answers, &fakeClock{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := r.flow.Pull(ctx, slot.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, got)
	close(release)
	r.flow.Drain()
	require.Len(t, r.signals.sent, 3)
}
