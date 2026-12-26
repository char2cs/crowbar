package target

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"
)

type resolving struct {
	records     Records
	descriptors Descriptors
}

func NewResolver(
	records Records,
	descriptors Descriptors,
) Resolver {
	return &resolving{records: records, descriptors: descriptors}
}

func (r *resolving) Resolve(
	ctx context.Context,
	threadID string,
	providerID string,
) (
	submission.Target[*mapping.AliasDescriptor],
	error,
) {
	record, err := r.records.Get(ctx, threadID)
	if err != nil {
		return submission.Target[*mapping.AliasDescriptor]{}, fmt.Errorf("prompt: resolve target: thread %s: %w", threadID, err)
	}
	d, err := r.descriptors.Get(ctx, providerID)
	if err != nil {
		return submission.Target[*mapping.AliasDescriptor]{}, fmt.Errorf("prompt: resolve target: descriptor %s: %w", providerID, err)
	}
	return submission.Target[*mapping.AliasDescriptor]{Descriptor: d, Cwd: record.Cwd}, nil
}
