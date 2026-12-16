package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestOffOn(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		wantErr error
	}{
		{name: "nothing lost or duplicated"},
		{name: "a folder holding threads is deleted on uninstall", bug: "lose", wantErr: extkit.ErrLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, session, subject := fakeSubject(t, tt.bug)
			require.ErrorIs(t, session.OffOn(ctx, subject), tt.wantErr)
		})
	}
}

func TestOffOnBundledIsNotApplicable(t *testing.T) {
	bundled := samplePackage(t, "1.0.0")
	ctx, session, subject := fakeSubject(t, bundledBug+bundled)
	subject.ID, subject.Package = "git", bundled
	require.ErrorIs(t, session.OffOn(ctx, subject), extkit.ErrNotApplicable)
}
