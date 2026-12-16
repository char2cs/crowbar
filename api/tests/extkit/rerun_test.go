package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestRerun(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		wantErr error
	}{
		{name: "an extension that checks state before acting"},
		{name: "a duplicate effect after a partial failure", bug: dupBug, wantErr: extkit.ErrChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			require.ErrorIs(t, session.Rerun(ctx, subject), tt.wantErr)
		})
	}
}
