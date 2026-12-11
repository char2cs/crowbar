package slot_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain"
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
	require.Equal(t, []domain.ExtensionID{repoExt, flowExt, otherExt}, extensionsOf(got))
	for _, one := range got {
		require.Equal(t, slot.StatusReady, one.Status)
	}
}
