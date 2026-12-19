package extension_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var _ newthread.RetryExtensions = (*extension.Retries)(nil)

func TestRetriesSubmit(t *testing.T) {
	tests := []struct {
		name    string
		consent operation.DeleteConsent
		want    wittypes.DeleteConsent
	}{
		{name: "keeping work at risk", consent: operation.KeepWorkAtRisk, want: wittypes.DeleteConsentKeepWorkAtRisk},
		{name: "discarding work at risk", consent: operation.DiscardWorkAtRisk, want: wittypes.DeleteConsentDiscardWorkAtRisk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = `{"folder":"worktree-a"}`

			got, err := extension.NewRetries(r.ext).Submit(t.Context(), operation.RetryCall{
				Ext:        demoID,
				Submit:     "demo.new-thread",
				Values:     []byte(`{}`),
				Space:      spaceOne,
				Folder:     "folder-1",
				Thread:     "thread-1",
				RetryOf:    "worktree-a",
				RetryState: []byte(`{"sha":"abc"}`),
				Key:        "attempt-2",
				Operation:  "op-1",
				Origin:     domain.UserOrigin(),
				Consent:    tt.consent,
			})

			require.NoError(t, err)
			assert.Equal(t, domain.SubmitResult{Folder: "worktree-a"}, got)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			built, isContext := calls[0].args[1].(wittypes.Context)
			require.True(t, isContext)
			assert.Equal(t, "worktree-a", *built.RetryOf)
			assert.JSONEq(t, `{"sha":"abc"}`, *built.RetryState)
			assert.Equal(t, "attempt-2", *built.IdempotencyKey)
			assert.Equal(t, tt.want, *built.Consent)
			assert.Equal(t, "thread-1", *built.ThreadId)
			assert.Nil(t, built.PendingThreadId)
		})
	}
}

func TestRetriesSubmit_RefusesAGuestFailure(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.failure = errors.New("guest failed")

	_, err := extension.NewRetries(r.ext).Submit(t.Context(), operation.RetryCall{Ext: demoID, Submit: "demo.new-thread", Space: spaceOne, Origin: domain.UserOrigin()})

	require.Error(t, err)
}
