package boot_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

func TestStartProcessReportsAMissingBinary(t *testing.T) {
	parent := t.TempDir()
	home, err := sandbox.NewHome(t.Context(), parent, testkit.PathsBinary(t))
	require.NoError(t, err)
	spec := engine.Spec{
		Binary:   daemon.Binary{Path: filepath.Join(parent, "absent")},
		Home:     home,
		Timeouts: engine.DefaultTimeouts(),
	}

	started, err := boot.StartProcess(context.Background(), spec)

	require.Error(t, err)
	require.Nil(t, started)
}
