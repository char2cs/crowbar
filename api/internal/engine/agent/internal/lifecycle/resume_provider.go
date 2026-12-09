package lifecycle

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

var ErrChatProviderUnknown = fmt.Errorf("%w", model.NewProblem(
	model.ProblemNotFound,
	"lifecycle: this thread no longer records which provider it ran",
))

type ResumeProvider struct {
	records SpawnRecords
}

func NewResumeProvider(
	records SpawnRecords,
) *ResumeProvider {
	return &ResumeProvider{records: records}
}

func (p *ResumeProvider) LastActive(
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
