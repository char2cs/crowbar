package stream

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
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
	snap ReadSnapshot,
	err error,
) {
	held := s.diagnostics.DiagnosticsSnapshot(cwd)
	if len(held) == 0 {
		return ReadSnapshot{}, nil
	}
	data, err := json.Marshal(lsp.DiagnosticsEvent{WsID: cwd, Diagnostics: held})
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("stream: lsp snapshot: %w", err)
	}
	snap.Frames = []wire.Frame{{T: wire.FrameSignal, Kind: wire.SignalDiagnostics, Data: data}}
	return snap, nil
}
