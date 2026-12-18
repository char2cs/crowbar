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

type Provider interface {
	LastActive(
		ctx context.Context,
		threadID string,
	) (
		providerID string,
		err error,
	)
}

type provider struct {
	records spawnport.SpawnRecords
}

func NewProvider(
	records spawnport.SpawnRecords,
) Provider {
	return &provider{records: records}
}

func (p *provider) LastActive(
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
