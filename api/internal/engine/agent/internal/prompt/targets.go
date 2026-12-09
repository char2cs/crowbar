package prompt

import (
	"context"
	"fmt"
)

type Targets struct {
	records     Records
	descriptors Descriptors
}

func NewTargets(
	records Records,
	descriptors Descriptors,
) *Targets {
	return &Targets{records: records, descriptors: descriptors}
}

func (t *Targets) Resolve(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	Target,
	error,
) {
	record, err := t.records.Get(ctx, threadID)
	if err != nil {
		return Target{}, fmt.Errorf("prompt: resolve target: thread %s: %w", threadID, err)
	}
	d, err := t.descriptors.Get(ctx, providerID)
	if err != nil {
		return Target{}, fmt.Errorf("prompt: resolve target: descriptor %s: %w", providerID, err)
	}
	return Target{Descriptor: d, Cwd: record.Cwd}, nil
}
