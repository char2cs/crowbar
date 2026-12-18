package resume

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/spawnport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var ErrChatProviderUnknown = fmt.Errorf("%w", model.NewProblem(
	model.ProblemNotFound,
	"lifecycle: this thread no longer records which provider it ran",
))

type Provider struct {
	Records spawnport.SpawnRecords
}

func NewProvider(
	records spawnport.SpawnRecords,
) *Provider {
	return &Provider{Records: records}
}

func (p *Provider) LastActive(
	ctx context.Context,
	threadID string,
) (
	providerID string,
	err error,
) {
	record, err := p.Records.Get(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("thread: %w", err)
	}
	if record.ProviderID == "" {
		return "", ErrChatProviderUnknown
	}
	return record.ProviderID, nil
}
