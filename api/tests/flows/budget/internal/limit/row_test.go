package limit_test

import (
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"
)

func TestRowFormat(t *testing.T) {
	require.Equal(t, "1.5s", limit.FileSubtitle().Format(int64(1500*time.Millisecond)))
	require.Equal(t, "64.00 MiB", limit.GitActive().Format(64*mib))
}

func TestRowStatistic(t *testing.T) {
	require.Equal(t, "p95", limit.ChatShown().Statistic())
	require.Equal(t, "max", limit.ColdStart().Statistic())
}
