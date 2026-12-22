package courier_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/domain/event"
)

func holdingAnswers() (
	answers map[extension.ID]answer,
	release chan struct{},
) {
	release = make(chan struct{})
	return map[extension.ID]answer{
		flowExt:  {release: release},
		repoExt:  {release: release},
		otherExt: {release: release},
	}, release
}

func TestPullPublishesLateAnswersAsSignals(t *testing.T) {
	answers, release := holdingAnswers()
	r := newRig(t, answers, &fakeClock{expired: true})

	got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Equal(t, []extension.ID{repoExt, flowExt, otherExt}, extensionsOf(got))
	for _, one := range got {
		require.Equal(t, collection.StatusPending, one.Status)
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

	got, err := r.flow.Pull(ctx, inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.ErrorIs(t, err, context.Canceled)
	require.Nil(t, got)
	close(release)
	r.flow.Drain()
	require.Len(t, r.signals.sent, 3)
}

func TestPullKeepsPlanOrderWhenAnswersFinishOutOfOrder(t *testing.T) {
	releaseOwner := make(chan struct{})
	answers := readyAnswers(t)
	answers[repoExt] = answer{items: answers[repoExt].items, release: releaseOwner}
	r := newRig(t, answers, &fakeClock{})
	go func() {
		for range 3 {
			<-r.caller.started
		}
		close(releaseOwner)
	}()

	got, err := r.flow.Pull(t.Context(), inquiry.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Equal(t, []extension.ID{repoExt, flowExt, otherExt}, extensionsOf(got))
	for _, one := range got {
		require.Equal(t, collection.StatusReady, one.Status)
	}
}
