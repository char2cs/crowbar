package lsp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type source struct {
	diagnostics Diagnostics
}

func New(
	diagnostics Diagnostics,
) read.Reader {
	return &source{diagnostics: diagnostics}
}

func (s *source) Read(
	_ context.Context,
	cwd string,
) (
	snap read.Snapshot,
	err error,
) {
	held := s.diagnostics.DiagnosticsSnapshot(cwd)
	if len(held) == 0 {
		return read.Snapshot{}, nil
	}
	data, err := json.Marshal(lsp.DiagnosticsEvent{WsID: cwd, Diagnostics: held})
	if err != nil {
		return read.Snapshot{}, fmt.Errorf("stream: lsp snapshot: %w", err)
	}
	snap.Frames = []wire.Frame{{T: wire.FrameSignal, Kind: wire.SignalDiagnostics, Data: data}}
	return snap, nil
}
