package lsp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/read"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type SourceLsp struct {
	diagnostics SourceLspDiagnostics
}

func NewSourceLsp(
	diagnostics SourceLspDiagnostics,
) *SourceLsp {
	return &SourceLsp{diagnostics: diagnostics}
}

func (s *SourceLsp) Read(
	_ context.Context,
	cwd string,
) (
	snap read.ReadSnapshot,
	err error,
) {
	held := s.diagnostics.DiagnosticsSnapshot(cwd)
	if len(held) == 0 {
		return read.ReadSnapshot{}, nil
	}
	data, err := json.Marshal(lsp.DiagnosticsEvent{WsID: cwd, Diagnostics: held})
	if err != nil {
		return read.ReadSnapshot{}, fmt.Errorf("stream: lsp snapshot: %w", err)
	}
	snap.Frames = []event.Frame{{T: event.FrameSignal, Kind: event.SignalDiagnostics, Data: data}}
	return snap, nil
}
