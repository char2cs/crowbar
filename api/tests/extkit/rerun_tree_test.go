package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestTreeFaultsAreReported(t *testing.T) {
	ctx, session, subject := fakeSubject(t, dupBug)
	subject.Events = []string{"space.opened"}
	err := session.Redeliver(ctx, subject)
	require.ErrorIs(t, err, extkit.ErrDuplicate)
}
