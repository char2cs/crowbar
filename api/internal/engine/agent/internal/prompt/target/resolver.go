package target

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/store"
)

type Resolver struct {
	records     store.Records
	descriptors Descriptors
}

func NewResolver(
	records store.Records,
	descriptors Descriptors,
) *Resolver {
	return &Resolver{records: records, descriptors: descriptors}
}

func (r *Resolver) Resolve(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	Target,
	error,
) {
	record, err := r.records.Get(ctx, threadID)
	if err != nil {
		return Target{}, fmt.Errorf("prompt: resolve target: thread %s: %w", threadID, err)
	}
	d, err := r.descriptors.Get(ctx, providerID)
	if err != nil {
		return Target{}, fmt.Errorf("prompt: resolve target: descriptor %s: %w", providerID, err)
	}
	return Target{Descriptor: d, Cwd: record.Cwd}, nil
}
