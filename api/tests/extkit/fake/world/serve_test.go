package world_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
)

func TestBundledSubject(t *testing.T) {
	bundled := fake.SamplePackage(t, "1.0.0")
	tests := []struct {
		name    string
		offered string
		wantErr []string
	}{
		{name: "same version and digest", offered: bundled},
		{name: "other version", offered: fake.SamplePackage(t, "1.1.0"), wantErr: []string{"installed version 1.0.0", "package version 1.1.0"}},
		{name: "other digest", offered: fake.StoragePackage(t, "1.0.0", 1), wantErr: []string{"installed version 1.0.0", "package version 1.0.0"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, model.BundledBug+bundled)
			subj.ID, subj.Package, subj.Version, subj.Actions = "git", tt.offered, world.PackageVersion(t, tt.offered), nil
			world.RequireBundledOutcome(t, extkit.Rerun(ctx, sess, subj), tt.wantErr)
		})
	}
}

func TestMain(m *testing.M) {
	world.Main(m)
}
