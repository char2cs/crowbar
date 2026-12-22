package payload

import (
	"context"
	"log/slog"

	modeltool "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical/tool"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ingest"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/blob"
)

const (
	maxCaption    = 2 << 10
	payloadInput  = "input"
	payloadResult = "result"
)

type blobStore struct {
	blobs blob.Store
}

func NewStore(
	blobs blob.Store,
) Store {
	return &blobStore{blobs: blobs}
}

func (p *blobStore) Put(
	ctx context.Context,
	tool *modeltool.Event,
) ingest.Refs {
	if tool == nil {
		return ingest.Refs{}
	}
	return ingest.Refs{
		Input:  p.store(ctx, payloadInput, tool.Input),
		Result: p.store(ctx, payloadResult, resultPayload(tool)),
	}
}

func (p *blobStore) store(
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
