package submit_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainsubmit "github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
	"github.com/char2cs/crowbar/api/internal/domain/operation/consent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ newthread.RetryExtensions = submit.NewRetries(nil, nil)

func TestRetriesSubmit(t *testing.T) {
	tests := []struct {
		name    string
		consent consent.DeleteConsent
	}{
		{name: "keeping work at risk", consent: consent.KeepWorkAtRisk},
		{name: "discarding work at risk", consent: consent.DiscardWorkAtRisk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			host.value = `{"folder":"worktree-a"}`

			got, err := submit.NewRetries(host, host).Submit(t.Context(), call.RetryCall{
				Ext:        "demo",
				Submit:     "demo.new-thread",
				Values:     []byte(`{}`),
				Space:      "space-1",
				Folder:     "folder-1",
				Thread:     "thread-1",
				RetryOf:    "worktree-a",
				RetryState: []byte(`{"sha":"abc"}`),
				Key:        "attempt-2",
				Operation:  "op-1",
				Origin:     event.UserOrigin(),
				Consent:    tt.consent,
			})

			require.NoError(t, err)
			assert.Equal(t, domainsubmit.Result{Folder: "worktree-a"}, got)
			require.Len(t, host.actions, 1)
			ran := host.actions[0].call
			assert.EqualValues(t, "worktree-a", ran.RetryOf)
			assert.JSONEq(t, `{"sha":"abc"}`, string(ran.RetryState))
			assert.EqualValues(t, "attempt-2", ran.IdempotencyKey)
			assert.Equal(t, tt.consent, *ran.Consent)
			assert.EqualValues(t, "thread-1", ran.ThreadID)
			assert.Empty(t, ran.PendingThreadID)
		})
	}
}

func TestRetriesSubmit_Refuses(t *testing.T) {
	tests := []struct {
		name string
		edit func(host *fakeHost)
	}{
		{"a guest failure", func(host *fakeHost) { host.actionFail = errors.New("guest failed") }},
		{"an unreadable space", func(host *fakeHost) { host.scopeFail = errors.New("no space") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			tt.edit(host)

			_, err := submit.NewRetries(host, host).Submit(t.Context(), call.RetryCall{Ext: "demo", Submit: "demo.new-thread", Space: "space-1", Origin: event.UserOrigin()})

			require.Error(t, err)
		})
	}
}
