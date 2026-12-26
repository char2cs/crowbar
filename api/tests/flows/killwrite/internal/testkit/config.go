package testkit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

const scriptMode = 0o600

func Config(
	t *testing.T,
	names ...string,
) world.Config {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	script := filepath.Join(t.TempDir(), "behaviour")
	flags := strings.Join(append([]string{serving.ScriptName}, names...), serving.ScriptSplit)
	require.NoError(t, os.WriteFile(script, []byte(flags), scriptMode))
	return world.Config{
		Binary:          daemon.Binary{Path: exe},
		BranchOutScript: script,
		Subject:         manifest.Subject{ID: "ext", Version: "1", Package: "ext@1"},
		Update:          manifest.Subject{ID: "ext", Version: "2", Package: "ext@2"},
		Migrate:         manifest.Subject{ID: "ext", Version: "3", Package: "ext@3"},
	}
}
