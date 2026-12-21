package resume

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/problem"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"
)

var ErrChatProviderUnknown = fmt.Errorf("%w", problem.New(
	problem.NotFound,
	"lifecycle: this thread no longer records which providing it ran",
))

type providing struct {
	records supplier.Records
}

func NewProvider(
	records supplier.Records,
) Provider {
	return &providing{records: records}
}

func (p *providing) LastActive(
	ctx context.Context,
	threadID string,
) (
	providerID string,
	err error,
) {
	record, err := p.records.Get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("thread: %w", err)
	}
	if record.ProviderID == "" {
		return "", ErrChatProviderUnknown
	}
	return record.ProviderID, nil
}
