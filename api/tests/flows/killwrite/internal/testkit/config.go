package testkit

import (
	"os"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
	"github.com/stretchr/testify/require"
)

func Config(
	t *testing.T,
	flags ...string,
) world.Config {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	return world.Config{
		Binary:          daemon.Binary{Path: exe},
		BranchOutScript: strings.Join(append([]string{fakedaemon.ScriptName}, flags...), fakedaemon.ScriptSplit),
		Subject:         extkit.RerunSubject{ID: "ext", Version: "1", Package: "ext@1"},
		Update:          extkit.RerunSubject{ID: "ext", Version: "2", Package: "ext@2"},
		Migrate:         extkit.RerunSubject{ID: "ext", Version: "3", Package: "ext@3"},
	}
}
