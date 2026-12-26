package offon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func TestOffOn(t *testing.T) {
	tests := []struct {
		name    string
		bug     string
		wantErr error
	}{
		{name: "nothing lost or duplicated"},
		{name: "a folder holding threads is deleted on uninstall", bug: "lose", wantErr: tree.ErrLost},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, tt.bug)
			require.ErrorIs(t, offon.OffOn(ctx, sess, subj), tt.wantErr)
		})
	}
}

func TestOffOnBundledIsNotApplicable(t *testing.T) {
	bundled := fake.SamplePackage(t, "1.0.0")
	ctx, sess, subj := fake.Subject(t, model.BundledBug+bundled)
	subj.ID, subj.Package = "git", bundled
	require.ErrorIs(t, offon.OffOn(ctx, sess, subj), install.ErrNotApplicable)
}

func TestMain(m *testing.M) {
	world.Main(m)
}
