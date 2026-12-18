package process_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func TestRunProgramNotFound(t *testing.T) {
	fx := newFixture(t, testLimits())
	spec := fx.shell(ownerA, "")
	spec.Program = "crowbar-no-such-program"
	_, err := fx.runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, rejection.ErrProgramNotFound)
}

func TestRunOwnSession(t *testing.T) {
	fx := newFixture(t, testLimits())
	proc := fx.run(t, fx.shell(ownerA, `ps -o pgid= -p $$; ps -o sid= -p $$; echo $$`))
	fields := strings.Fields(collect(t, proc).stdout)
	require.Len(t, fields, 3)
	require.Equal(t, fields[2], fields[0])
	require.Equal(t, fields[2], fields[1])
}
