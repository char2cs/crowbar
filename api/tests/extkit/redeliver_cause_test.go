package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestRedeliverRefusesAnEventItCannotCause(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Events = []string{"setting.changed"}
	require.ErrorIs(t, session.Redeliver(ctx, subject), extkit.ErrNoCause)
}
