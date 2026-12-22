package space_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/rerun"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func TestRerunSameKeyMakesOneEffect(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		wantErr error
	}{
		{name: "the repeat returns the first result"},
		{name: "the repeat makes a second effect", bug: "nokey", wantErr: tree.ErrChanged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fixture.Subject(t, tt.bug)
			subj.Actions = []string{"sample.make"}
			require.ErrorIs(t, rerun.Rerun(ctx, sess, subj), tt.wantErr)
		})
	}
}
