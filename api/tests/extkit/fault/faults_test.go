package fault_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fault"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
)

func TestFaultSamplesDeclareTheirExtensions(t *testing.T) {
	tests := []struct {
		dir string
		id  string
	}{
		{"../testdata/faulty/actions", fault.FaultyExtension},
		{"../testdata/faulty/boot", fault.BootExtension},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			spec, err := manifest.ReadManifest(test.dir + "/crowbar.extension.yaml")
			require.NoError(t, err)
			require.Equal(t, test.id, spec.ID)
		})
	}
}

func TestFaultSamplesShipASchemaPerEmittedEvent(t *testing.T) {
	for _, dir := range []string{"../testdata/faulty/actions", "../testdata/faulty/boot"} {
		for _, event := range emittedEvents(t, dir) {
			_, name, _ := strings.Cut(event, ".")
			require.FileExists(t, filepath.Join(dir, "events", name+".schema.json"))
		}
	}
}

func emittedEvents(
	t *testing.T,
	dir string,
) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "crowbar.extension.yaml"))
	require.NoError(t, err)
	var spec struct {
		Events struct {
			Emit []string `yaml:"emit"`
		} `yaml:"events"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &spec))
	return spec.Events.Emit
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
