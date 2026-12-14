package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestRerunSameKeyMakesOneEffect(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		wantErr error
	}{
		{name: "the repeat returns the first result"},
		{name: "the repeat makes a second effect", bug: "nokey", wantErr: extkit.ErrChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			subject.Actions = []string{"sample.make"}
			require.ErrorIs(t, session.Rerun(ctx, subject), tt.wantErr)
		})
	}
}
