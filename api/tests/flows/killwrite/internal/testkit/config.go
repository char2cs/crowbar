package testkit

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	kitsubject "github.com/char2cs/crowbar/api/tests/extkit/subject"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func Config(
	t *testing.T,
	names ...string,
) world.Config {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	return world.Config{
		Binary:          daemon.Binary{Path: exe},
		BranchOutScript: strings.Join(append([]string{serving.ScriptName}, names...), serving.ScriptSplit),
		Subject:         kitsubject.Subject{ID: "ext", Version: "1", Package: "ext@1"},
		Update:          kitsubject.Subject{ID: "ext", Version: "2", Package: "ext@2"},
		Migrate:         kitsubject.Subject{ID: "ext", Version: "3", Package: "ext@3"},
	}
}
