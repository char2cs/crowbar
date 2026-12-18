package transcript

import (
	"context"
	"log/slog"

	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const (
	maxCaption    = 2 << 10
	payloadInput  = "input"
	payloadResult = "result"
)

type Payloads struct {
	blobs port.Blobs
}

func NewPayloads(
	blobs port.Blobs,
) *Payloads {
	return &Payloads{blobs: blobs}
}

func (p *Payloads) Put(
	ctx context.Context,
	tool *modeltool.Event,
) PayloadRefs {
	if tool == nil {
		return PayloadRefs{}
	}
	return PayloadRefs{
		Input:  p.store(ctx, payloadInput, tool.Input),
		Result: p.store(ctx, payloadResult, resultPayload(tool)),
	}
}

func (p *Payloads) store(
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
	tool *modeltool.Event,
) []byte {
	if len(tool.Result) == 0 && len(tool.Error) > maxCaption {
		return []byte(tool.Error)
	}
	return tool.Result
}
