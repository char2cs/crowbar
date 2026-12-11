package mcp_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

func recorded(
	records map[string][]error,
) (
	m *mcp.CoreMetrics,
) {
	m = mcp.NewCoreMetrics()
	for tool, outcomes := range records {
		for _, outcome := range outcomes {
			m.Record(tool, outcome)
		}
	}
	return m
}

func TestMetrics_RecordAndSnapshot(t *testing.T) {
	failed := errors.New("failed")
	tests := []struct {
		name    string
		records map[string][]error
		want    map[string]mcp.CoreToolStat
	}{
		{name: "empty", want: map[string]mcp.CoreToolStat{}},
		{
			name:    "counts calls and failures per tool",
			records: map[string][]error{"a": {nil, failed, failed}, "b": {nil}},
			want:    map[string]mcp.CoreToolStat{"a": {Calls: 3, Failures: 2}, "b": {Calls: 1}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, recorded(tc.records).Snapshot())
		})
	}
}

func TestMetrics_SnapshotIsACopy(t *testing.T) {
	m := mcp.NewCoreMetrics()
	m.Record("a", nil)

	m.Snapshot()["a"] = mcp.CoreToolStat{Calls: 99}

	require.Equal(t, mcp.CoreToolStat{Calls: 1}, m.Snapshot()["a"])
}
