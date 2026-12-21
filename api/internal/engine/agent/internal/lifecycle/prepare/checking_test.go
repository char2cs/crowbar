package prepare_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/selection"

	modelrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/prepare"
)

func TestSpawnChecksRun(t *testing.T) {
	record := modelrecord.Record{
		ID: "t1", ProviderID: "claude", Model: "m", Effort: "e", PermissionLevel: "ask",
	}
	tests := []struct {
		name      string
		Providers preparefix.FakeProviders
		contexts  preparefix.FakeThreadContexts
		staged    *selection.Selection
		wantErr   bool
		wantModel string
		wantMCP   bool
	}{
		{name: "records selection", Providers: preparefix.FakeProviders{Mcp: true}, wantModel: "m", wantMCP: true},
		{name: "staged pick wins", staged: &selection.Selection{Model: "x", Effort: "y"}, wantModel: "x"},
		{name: "disabled provider", Providers: preparefix.FakeProviders{RequireErr: errors.New("off")}, wantErr: true},
		{name: "mcp lookup fails", Providers: preparefix.FakeProviders{McpErr: errors.New("x")}, wantErr: true},
		{name: "context fails", contexts: preparefix.FakeThreadContexts{Err: errors.New("x")}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			records := &preparefix.FakeRecords{Records: map[string]modelrecord.Record{"t1": record}}
			checks := prepare.NewSpawnChecks(tc.Providers, tc.contexts, records, preparefix.NewFakeLedger())
			pre, err := checks.Run(context.Background(), "t1", "claude", tc.staged)
			require.Equal(t, tc.wantErr, err != nil)
			require.Equal(t, tc.wantModel, pre.Selection.Model)
			require.Equal(t, tc.wantMCP, pre.MCPOn)
		})
	}
}

func TestSpawnChecksRunUnknownThread(t *testing.T) {
	records := &preparefix.FakeRecords{Records: map[string]modelrecord.Record{}}
	checks := prepare.NewSpawnChecks(preparefix.FakeProviders{}, preparefix.FakeThreadContexts{}, records, preparefix.NewFakeLedger())
	_, err := checks.Run(context.Background(), "gone", "claude", nil)
	require.Error(t, err)
}
