package fault_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

func TestStartProcessReportsAMissingBinary(t *testing.T) {
	parent := t.TempDir()
	home, err := sandbox.NewHome(parent)
	require.NoError(t, err)
	spec := engine.Spec{
		Binary:   daemon.Binary{Path: filepath.Join(parent, "absent")},
		Home:     home,
		Timeouts: engine.DefaultTimeouts(),
	}

	started, err := fault.StartProcess(context.Background(), spec)

	require.Error(t, err)
	require.Nil(t, started)
}
