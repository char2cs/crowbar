package payload

import (
	"context"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	maxCaption    = 2 << 10
	payloadInput  = "input"
	payloadResult = "result"
)

type Payloads interface {
	Put(
		ctx context.Context,
		tool *model.ToolEvent,
	) Refs
}

type payloads struct {
	blobs port.Blobs
}

func NewPayloads(
	blobs port.Blobs,
) Payloads {
	return &payloads{blobs: blobs}
}

func (p *payloads) Put(
	ctx context.Context,
	tool *model.ToolEvent,
) Refs {
	if tool == nil {
		return Refs{}
	}
	return Refs{
		Input:  p.store(ctx, payloadInput, tool.Input),
		Result: p.store(ctx, payloadResult, resultPayload(tool)),
	}
}

func (p *payloads) store(
	ctx context.Context,
	payload string,
	data []byte,
) string {
	if len(data) == 0 {
		return ""
	}
	ref, err := p.blobs.Put(data)
	if err != nil {
		slog.WarnContext(ctx, "transcript: tool payload not stored", "payload", payload, "err", err)
		return ""
	}
	return ref
}

func resultPayload(
	tool *model.ToolEvent,
) []byte {
	if len(tool.Result) == 0 && len(tool.Error) > maxCaption {
		return []byte(tool.Error)
	}
	return tool.Result
}
