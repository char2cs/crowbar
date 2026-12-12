package lsp

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
)

func TestRelease(t *testing.T) {
	tests := []struct {
		name       string
		releaseCwd string
		wantClosed int
		wantDiags  int
	}{
		{"held session is torn down and its snapshot evicted", cwd, 1, 0},
		{"unknown cwd leaves the session alone", otherCwd, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeServer(nullResult)
			e := newTestEngine(fake, &fakeEmitter{})
			openGoFile(t, e)
			fake.diagCallback()(domlsp.DiagnosticsEvent{WsID: cwd, Diagnostics: []domlsp.Diagnostic{{Message: "boom"}}})
			require.Equal(t, 0, fake.closeCount())

			e.Release(context.Background(), tt.releaseCwd)

			assert.Equal(t, tt.wantClosed, fake.closeCount())
			assert.Len(t, e.DiagnosticsSnapshot(cwd), tt.wantDiags)
		})
	}
}

func TestShutdown_ClosesEverySpawnedServer(t *testing.T) {
	fake := newFakeServer(nullResult)
	e := newTestEngine(fake, &fakeEmitter{})
	openGoFile(t, e)
	require.Equal(t, 0, fake.closeCount())

	e.Shutdown(context.Background())

	assert.Equal(t, 1, fake.closeCount())
}
