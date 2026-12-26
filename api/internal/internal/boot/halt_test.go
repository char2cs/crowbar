package boot

import (
	"errors"
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	migratehalt "github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestWarnHalted_WarnsOnlyOfFailuresBesidesTheHalt(t *testing.T) {
	halt := &migratehalt.Halt{Reason: migratehalt.StepFailed, Message: "step 1 of 5 failed"}
	closeFailure := errors.New("injected close failure")
	warnings := testutil.CaptureLog(t, testutil.AtLeast(slog.LevelWarn))

	WarnHalted(errors.Join(fmt.Errorf("internal: app: %w", errors.Join(fmt.Errorf("app: migrate: %w", halt)))))
	require.Empty(t, warnings, "the halt alone")
	WarnHalted(errors.Join(fmt.Errorf("internal: app: %w", halt), closeFailure))

	require.Len(t, warnings, 1)
	logged, ok := testutil.Attrs(<-warnings)["err"].Any().(error)
	require.True(t, ok, "the warning carries the boot's error")
	require.ErrorIs(t, logged, closeFailure)
	require.ErrorIs(t, logged, halt)
}
