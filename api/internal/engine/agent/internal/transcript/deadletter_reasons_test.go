package transcript_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

func TestDeadletterReasons_OnlyRefusalsCountAsRefusals(
	t *testing.T,
) {
	f := newHookFixture()
	for _, reason := range []string{
		reasonUnknownRun, reasonUnknownChat, reasonUnmappable, reasonNoDescriptor, reasonWriteFailed,
		reasonForeign, reasonNotRecorded, reasonSenderGone, "unclaimed_scope",
	} {
		require.NoError(t, f.letters.DeadLetter(context.Background(), port.DeadLetter{Reason: reason}))
	}

	n, err := f.hook.Refusals(t.Context())

	require.NoError(t, err)
	assert.Equal(t, 5, n, "a hook acknowledged is not a hook refused")
}
