package process_test

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/stretchr/testify/require"
)

func TestRunProgramNotFound(t *testing.T) {
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, "")
	spec.Program = "crowbar-no-such-program"
	_, err := fx.runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, model.ErrProgramNotFound)
}

func TestRunOwnSession(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `ps -o pgid= -p $$; ps -o sid= -p $$; echo $$`))
	fields := strings.Fields(collect(t, proc).stdout)
	require.Len(t, fields, 3)
	require.Equal(t, fields[2], fields[0])
	require.Equal(t, fields[2], fields[1])
}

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
	require.ErrorIs(t, err, model.ErrCancelled)
	require.Eventually(t, func() bool { return processGone(pid) }, waitDeadline, waitInterval)
}

func TestDrainLetsProcessesFinish(t *testing.T) {
	limits := testLimits()
	limits.DrainWait = waitDeadline
	fx := newFixture(t, limits)
	gate := newGate(t)
	proc := fx.run(t, fx.shell(ownerA, `read line < "$1"; exit 4`, gate))

	drained := make(chan struct{})
	go func() {
		fx.runner.Drain(context.Background(), brokermodel.StopScope{Owner: ownerA})
		close(drained)
	}()
	openGate(t, gate)
	<-drained
	code, err := proc.Wait(context.Background())
	require.NoError(t, err)
	require.Equal(t, 4, code)
}

func TestDrainStopsStragglers(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, readyHold, newGate(t)))
	_, err := proc.Read(context.Background())
	require.NoError(t, err)

	fx.runner.Drain(context.Background(), brokermodel.StopScope{})
	_, err = proc.Wait(context.Background())
	require.ErrorIs(t, err, model.ErrCancelled)
}

func TestDrainStopsWhenItsContextEnds(t *testing.T) {
	limits := testLimits()
	limits.DrainWait = waitDeadline
	fx := newFixture(t, limits)
	proc := fx.run(t, fx.shell(ownerA, holdScript, newGate(t)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	fx.runner.Drain(ctx, brokermodel.StopScope{})
	_, err := proc.Wait(context.Background())
	require.ErrorIs(t, err, model.ErrCancelled)
}
