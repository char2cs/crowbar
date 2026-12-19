package slot_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
)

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

	got, err := r.flow.Pull(t.Context(), slot.Query{Space: spaceID, Folder: repoDir, Mode: "new"})

	require.NoError(t, err)
	require.Equal(t, []extension.ID{repoExt, flowExt, otherExt}, extensionsOf(got))
	for _, one := range got {
		require.Equal(t, slot.StatusReady, one.Status)
	}
}
