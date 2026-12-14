package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestKillWrite(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		wantErr error
	}{
		{name: "nothing lost or duplicated at any write"},
		{name: "a folder holding threads is lost", bug: "lose", wantErr: extkit.ErrLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			require.ErrorIs(t, session.KillWrite(ctx, subject), tt.wantErr)
		})
	}
}
