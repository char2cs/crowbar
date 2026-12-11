package newthread_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain"
	domainoperation "github.com/char2cs/crowbar/api/internal/domain/operation"
)

func TestRetryAnswer_PullsAnswersThatNeverArrivedAndStoresThem(t *testing.T) {
	t.Parallel()
	pulled := newthread.CreateFooter{Ext: gitExt, Submit: submitID, Values: json.RawMessage(`{"where":"new"}`)}
	rig := newRetryRig(t, nil)
	rig.pulled[gitExt] = pulled

	_, err := rig.retry(gitExt, nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"begin", "revive", "pull:git", "store", "submit:git", "progress:git/git.new-thread", "place:git", "start"}, rig.log)
	assert.Contains(t, string(rig.stored[0].Action.Values), `"footer":[{"ext":"git"`)
	assert.Equal(t, domainoperation.DiscardWorkAtRisk, rig.stored[0].Consent)
	assert.Equal(t, domain.UserOrigin(), rig.stored[0].Origin)
}

func TestRetryAnswer_AnIntentThatCannotBeStoredFailsTheThread(t *testing.T) {
	t.Parallel()
	rig := newRetryRig(t, nil)
	rig.pulled[gitExt] = newthread.CreateFooter{Ext: gitExt, Submit: submitID}
	rig.storeErr = errStore

	_, err := rig.retry(gitExt, nil)

	require.ErrorIs(t, err, errStore)
	assert.Empty(t, rig.calls)
	assert.Len(t, rig.failed, 1)
}
