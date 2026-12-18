package process_test

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func processGone(
	pid string,
) (
	gone bool,
) {
	out, err := exec.CommandContext(context.Background(), "ps", "-o", "stat=", "-p", pid).Output()
	state := strings.TrimSpace(string(out))
	return err != nil || state == "" || strings.HasPrefix(state, "Z")
}

func TestStopReachesTheWholeGroup(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `sleep 600 & echo $!; read line < "$1"`, newGate(t)))
	chunk, err := proc.Read(context.Background())
	require.NoError(t, err)
	pid := strings.TrimSpace(string(chunk.Data))
	_, err = strconv.Atoi(pid)
	require.NoError(t, err)

	proc.Drop()
	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, fault.ErrCancelled)
	require.Eventually(t, func() bool { return processGone(pid) }, waitDeadline, waitInterval)
}
