package host_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
)

func TestRelease(t *testing.T) {
	tests := []struct {
		name       string
		releaseCwd string
		wantClosed int
		wantDiags  int
	}{
		{"held session is torn down and its snapshot evicted", fixture.Cwd, 1, 0},
		{"unknown cwd leaves the session alone", fixture.OtherCwd, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fixture.NewServer(fixture.NullResult)
			e := newTestEngine(fake, &fixture.Emitter{})
			openGoFile(t, e)
			fake.DiagCallback()(domlsp.DiagnosticsEvent{WsID: fixture.Cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})
			require.Equal(t, 0, fake.CloseCount())

			e.Release(context.Background(), tt.releaseCwd)

			assert.Equal(t, tt.wantClosed, fake.CloseCount())
			assert.Len(t, e.DiagnosticsSnapshot(fixture.Cwd), tt.wantDiags)
		})
	}
}

func TestShutdown_ClosesEverySpawnedServer(t *testing.T) {
	fake := fixture.NewServer(fixture.NullResult)
	e := newTestEngine(fake, &fixture.Emitter{})
	openGoFile(t, e)
	require.Equal(t, 0, fake.CloseCount())

	e.Shutdown(context.Background())

	assert.Equal(t, 1, fake.CloseCount())
}
