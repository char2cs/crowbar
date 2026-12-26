package fake_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

func TestPackages(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		wantID      string
		wantVersion string
	}{
		{name: "sample", path: fake.SamplePackage(t, "1.0.0"), wantID: "sample", wantVersion: "1.0.0"},
		{name: "with storage", path: fake.StoragePackage(t, "2.0.0", 2), wantID: "sample", wantVersion: "2.0.0"},
		{name: "under another id", path: fake.IdentifiedPackage(t, "git", "3.0.0", 0), wantID: "git", wantVersion: "3.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			subject, err := manifest.LoadSubject(tt.path)
			require.NoError(t, err)
			require.Equal(t, tt.wantID, subject.ID)
			require.Equal(t, tt.wantVersion, subject.Version)
		})
	}
}

func TestSubjectOpensASessionOnTheFake(t *testing.T) {
	ctx, sess, subject := fake.Subject(t, "")
	_, err := sess.Status(ctx, subject.ID)
	require.Error(t, err)
	require.FileExists(t, subject.Update)
	require.FileExists(t, subject.Migrate)
}

func TestMain(m *testing.M) {
	world.Main(m)
}
