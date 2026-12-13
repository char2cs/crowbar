package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestFaultSamplesDeclareTheirExtensions(t *testing.T) {
	tests := []struct {
		dir string
		id  string
	}{
		{"testdata/faulty/actions", extkit.FaultyExtension},
		{"testdata/faulty/boot", extkit.BootExtension},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			manifest, err := extkit.ReadManifest(test.dir + "/crowbar.extension.yaml")
			require.NoError(t, err)
			require.Equal(t, test.id, manifest.ID)
		})
	}
}
