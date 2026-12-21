package shape

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func RequireShape(
	t *testing.T,
	name string,
	ours any,
	fixture any,
) {
	t.Helper()
	switch shape := ours.(type) {
	case map[string]any:
		recorded, isMap := fixture.(map[string]any)
		if fixture == nil {
			return
		}
		require.True(t, isMap, "%s: the fixture has no object here", name)
		for key, value := range shape {
			recordedValue, present := recorded[key]
			require.True(t, present, "%s: key %q is not in the recorded wire", name, key)
			RequireShape(t, name+"."+key, value, recordedValue)
		}
	case []any:
		recorded, isList := fixture.([]any)
		empty := len(shape) == 0 || len(recorded) == 0
		if empty || !isList {
			return
		}
		RequireShape(t, name+"[0]", shape[0], recorded[0])
	}
}

func FixtureParams(
	t *testing.T,
	file string,
) map[string]any {
	t.Helper()
	handle, err := os.OpenInRoot(fixtureDir(), file)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, handle.Close()) })
	raw, err := io.ReadAll(handle)
	require.NoError(t, err)
	var recorded struct {
		Params map[string]any `json:"params"`
	}
	require.NoError(t, json.Unmarshal(raw, &recorded))
	return recorded.Params
}

const fixtureRelative = "../../../../../../../internal/engine/agent/internal/protocol/testdata/fixtures/codex"

func fixtureDir() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile), fixtureRelative)
}
