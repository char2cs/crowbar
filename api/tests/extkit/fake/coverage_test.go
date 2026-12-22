package fake_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
)

func TestCoverageFixtures(t *testing.T) {
	sample := fake.WriteSample(t, fake.FullManifest, fake.FullGuest, fake.FullPage)
	wit := fake.FullWit(t)
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "the manifest", path: filepath.Join(sample, "crowbar.extension.yaml"), want: fake.FullManifest},
		{name: "the guest", path: filepath.Join(sample, "src", "lib.rs"), want: fake.FullGuest},
		{name: "the page", path: filepath.Join(sample, "ui", "page.js"), want: fake.FullPage},
		{name: "an interface", path: filepath.Join(wit, "storage.wit"), want: fake.FullInterfaces()["storage.wit"]},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := os.ReadFile(tt.path)
			require.NoError(t, err)
			require.Equal(t, tt.want, string(raw))
		})
	}
}
