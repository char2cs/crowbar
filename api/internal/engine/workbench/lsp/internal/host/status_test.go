package host_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	domlsp "github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/host"
)

func TestStatus_ReflectsTheServer(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		prepare  func(t *testing.T, e *host.Host[*fixture.Server])
		want     domlsp.ServerState
	}{
		{"unsupported file", fixture.UnknownFile, leaveClosed, domlsp.ServerUnsupported},
		{"installed but not started", fixture.GoFile, leaveClosed, domlsp.ServerStopped},
		{"running", fixture.GoFile, openGoFile, domlsp.ServerRunning},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newTestEngine(fixture.NewServer(fixture.NullResult), &fixture.Emitter{})
			tt.prepare(t, e)

			assert.Equal(t, tt.want, e.Status(fixture.Cwd, tt.filePath).State)
		})
	}
}

func TestRestart(t *testing.T) {
	tests := []struct {
		name       string
		filePath   string
		prepare    func(t *testing.T, e *host.Host[*fixture.Server])
		replayErr  error
		wantReplay int
		wantErr    bool
	}{
		{"no server for the file", fixture.UnknownFile, leaveClosed, nil, 0, false},
		{"server not running", fixture.GoFile, leaveClosed, nil, 0, false},
		{"running server replays", fixture.GoFile, openGoFile, nil, 1, false},
		{"replay failure surfaces", fixture.GoFile, openGoFile, errors.New("replay failed"), 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := fixture.NewServer(fixture.NullResult)
			fake.ReplayErr = tt.replayErr
			e := newTestEngine(fake, &fixture.Emitter{})
			tt.prepare(t, e)

			_, err := e.Restart(context.Background(), fixture.Cwd, tt.filePath)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.wantReplay, fake.ReplayCount())
		})
	}
}
