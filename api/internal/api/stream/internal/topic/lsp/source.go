package lsp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic"
	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/file"
	"github.com/char2cs/crowbar/api/internal/domain/event/wire"
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
)

type source struct {
	locator     file.Locator
	diagnostics Diagnostics
}

func New(
	locator file.Locator,
	diagnostics Diagnostics,
) topic.Source {
	return &source{locator: locator, diagnostics: diagnostics}
}

func (s *source) Read(
	ctx context.Context,
	id string,
) (
	snap topic.Snapshot,
	err error,
) {
	at, err := s.locator.Locate(ctx, id)
	if err != nil {
		return topic.Snapshot{}, fmt.Errorf("stream: lsp %s: %w", id, err)
	}
	held := s.diagnostics.DiagnosticsSnapshot(at.Root)
	if len(held) == 0 {
		return topic.Snapshot{}, nil
	}
	frame, err := diagnosticsFrame(id, held)
	if err != nil {
		return topic.Snapshot{}, err
	}
	snap.Frames = []wire.Frame{frame}
	return snap, nil
}

func diagnosticsFrame(
	id string,
	held []lsp.Diagnostic,
) (
	frame wire.Frame,
	err error,
) {
	data, err := json.Marshal(lsp.DiagnosticsEvent{WsID: id, Diagnostics: append([]lsp.Diagnostic{}, held...)})
	if err != nil {
		return wire.Frame{}, fmt.Errorf("stream: encode diagnostics of %s: %w", id, err)
	}
	return wire.Frame{T: wire.FrameSignal, Kind: wire.SignalDiagnostics, Data: data}, nil
}
